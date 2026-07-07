package scraper

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"priceboost-backend/internal/db"
	"priceboost-backend/internal/logger"
)

const GQL_URL = "https://gql.tokopedia.com/graphql/SearchProductV5Query"

const FULL_GQL_QUERY = `query SearchProductV5Query($params: String!) {
  searchProductV5(params: $params) {
    header {
      totalData
      responseCode
      __typename
    }
    data {
      products {
        oldID: id
        id: id_str_auto_
        name
        url
        rating
        mediaURL {
          image
          image300
          __typename
        }
        price {
          text
          number
          original
          __typename
        }
        shop {
          name
          city
          __typename
        }
        labelGroups {
          position
          title
          __typename
        }
        __typename
      }
      __typename
    }
    __typename
  }
}`

type CookieItem struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type SearchResponse struct {
	Data struct {
		SearchProductV5 struct {
			Data struct {
				Products []struct {
					OldID       interface{} `json:"oldID"`
					ID          string      `json:"id"`
					Name        string `json:"name"`
					URL         string `json:"url"`
					Rating      string `json:"rating"`
					MediaURL    struct {
						Image    string `json:"image"`
						Image300 string `json:"image300"`
					} `json:"mediaURL"`
					Price struct {
						Text     string `json:"text"`
						Number   int    `json:"number"`
						Original string `json:"original"`
					} `json:"price"`
					Shop struct {
						Name string `json:"name"`
						City string `json:"city"`
					} `json:"shop"`
					LabelGroups []struct {
						Position string `json:"position"`
						Title    string `json:"title"`
					} `json:"labelGroups"`
				} `json:"products"`
			} `json:"data"`
		} `json:"searchProductV5"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// CleanTokopediaURL decodes TopAds redirects to direct product URLs
func CleanTokopediaURL(targetURL string) string {
	if targetURL == "" {
		return ""
	}
	if strings.Contains(targetURL, "ta.tokopedia.com") || strings.Contains(targetURL, "redirect=") {
		u, err := url.Parse(targetURL)
		if err == nil {
			q := u.Query()
			if redirect := q.Get("redirect"); redirect != "" {
				return redirect
			}
		}
	}
	return targetURL
}

// FetchHTML gets raw HTML from a URL with cookie session
func FetchHTML(client *http.Client, targetURL string, cookies []CookieItem) (string, error) {
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return "", err
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,image/apng,*/*;q=0.8")
	req.Header.Set("Accept-Language", "id,en-US;q=0.9,en;q=0.8")
	req.Header.Set("Referer", "https://www.tokopedia.com/")

	for _, c := range cookies {
		req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 403 {
		return "BLOCKED_403", nil
	} else if resp.StatusCode == 429 {
		return "BLOCKED_429", nil
	} else if resp.StatusCode != 200 {
		return "", fmt.Errorf("status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func logScrape(msg string, fields map[string]interface{}) {
	logger.Info(msg, fields)
	
	logLine := time.Now().Format("15:04:05") + " - " + msg
	if len(fields) > 0 {
		var parts []string
		for k, v := range fields {
			parts = append(parts, fmt.Sprintf("%s: %v", k, v))
		}
		logLine += " (" + strings.Join(parts, ", ") + ")"
	}
	AddLog(logLine)
}

// GetIPv4OnlyClient creates an http.Client that forces TCP connections to use IPv4 only,
// which prevents timeouts on cloud servers with broken/slow IPv6 configurations.
// It also optionally routes traffic through a proxy if PROXY_URL is set in .env.
func GetIPv4OnlyClient() *http.Client {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, "tcp4", addr)
		},
	}

	// Support routing requests through an outbound proxy (e.g. proxy residential/rotating)
	proxyURLStr := os.Getenv("PROXY_URL")
	if proxyURLStr != "" {
		proxyURL, err := url.Parse(proxyURLStr)
		if err == nil {
			transport.Proxy = http.ProxyURL(proxyURL)
		}
	}

	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
	}
}

// ScrapeSearchResults searches Tokopedia via GQL and saves/updates basic product info to PostgreSQL
func ScrapeSearchResults(gConn *gorm.DB, keyword string, totalPages int) ([]db.Product, error) {
	ResetStatus("running", keyword, totalPages*60)
	logScrape("Memulai scraping pencarian produk (Tahap 1)", map[string]interface{}{"keyword": keyword, "pages": totalPages})

	// 1. Get cookies from database
	var session db.Session
	err := gConn.Where("key = ?", "tokopedia").First(&session).Error
	if err != nil {
		return nil, fmt.Errorf("session 'tokopedia' tidak ditemukan di database. Silakan upload cookie terlebih dahulu: %w", err)
	}

	var cookies []CookieItem
	err = json.Unmarshal([]byte(session.Cookies), &cookies)
	if err != nil {
		return nil, fmt.Errorf("gagal unmarshal cookies session: %w", err)
	}

	cookieMap := make(map[string]string)
	for _, c := range cookies {
		cookieMap[c.Name] = c.Value
	}

	userID := cookieMap["tuid"]
	if userID == "" {
		userID = "72753277"
	}

	client := GetIPv4OnlyClient()

	var scrapedProducts []db.Product
	seenIDs := make(map[string]bool)

	kwEncoded := url.QueryEscape(keyword)

	for page := 1; page <= totalPages; page++ {
		startOffset := (page - 1) * 60
		logScrape("Scraping pencarian halaman GQL", map[string]interface{}{"page": page, "offset": startOffset})

		paramsStr := fmt.Sprintf("device=desktop&ob=5&page=%d&q=%s&related=true&rows=60&source=search&st=product&start=%d&user_id=%s",
			page, kwEncoded, startOffset, userID)

		payload := []map[string]interface{}{
			{
				"operationName": "SearchProductV5Query",
				"variables":     map[string]string{"params": paramsStr},
				"query":         FULL_GQL_QUERY,
			},
		}

		jsonPayload, err := json.Marshal(payload)
		if err != nil {
			return nil, err
		}

		req, err := http.NewRequest("POST", GQL_URL, bytes.NewBuffer(jsonPayload))
		if err != nil {
			return nil, err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36")
		req.Header.Set("Origin", "https://www.tokopedia.com")
		req.Header.Set("Referer", "https://www.tokopedia.com/")
		req.Header.Set("x-source", "tokopedia-lite")
		req.Header.Set("x-device", "desktop-0.0")
		req.Header.Set("x-tkpd-lite-service", "zeus")

		for _, c := range cookies {
			req.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
		}

		resp, err := client.Do(req)
		if err != nil {
			logger.Warn("Request GQL pencarian gagal", map[string]interface{}{"error": err.Error()})
			break
		}

		var searchRes []SearchResponse
		bodyBytes, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		err = json.Unmarshal(bodyBytes, &searchRes)
		if err != nil {
			logger.Warn("Gagal parse JSON pencarian GQL", map[string]interface{}{"error": err.Error()})
			break
		}

		if len(searchRes) == 0 {
			logger.Warn("Respon pencarian kosong")
			break
		}

		res := searchRes[0]
		if len(res.Errors) > 0 {
			logger.Error("GQL error dari Tokopedia", map[string]interface{}{"error": res.Errors[0].Message})
			break
		}

		products := res.Data.SearchProductV5.Data.Products
		if len(products) == 0 {
			logger.Info("Tidak ada produk lagi di halaman pencarian ini")
			break
		}

		// Save products in transaction
		err = gConn.Transaction(func(tx *gorm.DB) error {
			var kwRecord db.SearchKeyword
			cleanKeyword := strings.TrimSpace(strings.ToLower(keyword))
			err := tx.Where("LOWER(keyword) = ?", cleanKeyword).First(&kwRecord).Error
			if err == gorm.ErrRecordNotFound {
				kwRecord = db.SearchKeyword{
					Keyword:   keyword,
					CreatedAt: time.Now(),
				}
				if err := tx.Create(&kwRecord).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			}

			for _, p := range products {
				pID := p.ID
				if pID == "" && p.OldID != nil {
					pID = fmt.Sprintf("%v", p.OldID)
				}

				if pID == "" || seenIDs[pID] {
					continue
				}
				seenIDs[pID] = true

				cleanURL := CleanTokopediaURL(p.URL)

				// Create/Update Shop minimal (anonymized for research ethics compliance)
				nameCheck := fmt.Sprintf("%x", crc32.ChecksumIEEE([]byte(p.Shop.Name)))
				shopID := "shop_" + nameCheck
				maskedName := "Merchant_" + nameCheck

				shopdb := db.Shop{
					ID:        shopID,
					Name:      maskedName,
					Domain:    "",
					City:      p.Shop.City,
					UpdatedAt: time.Now(),
				}
				if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&shopdb).Error; err != nil {
					return err
				}

				// Create/Update Product minimal (keep HasDetail if it exists!)
				var existingProduct db.Product
				err := tx.Where("id = ?", pID).First(&existingProduct).Error
				
				// Calculate initial GQL prices & labels
				priceShown := float64(p.Price.Number)
				if priceShown == 0 {
					priceShown = CleanPrice(p.Price.Text)
				}
				priceOriginal := CleanPrice(p.Price.Original)
				if priceOriginal == 0 {
					priceOriginal = priceShown
				}

				discountLabel := ""
				promoLabel := ""
				for _, lbl := range p.LabelGroups {
					if lbl.Position == "ri_ribbon" {
						discountLabel = lbl.Title
					} else if lbl.Position == "promotion_label" {
						promoLabel = lbl.Title
					}
				}

				proddb := db.Product{
					ID:            pID,
					ShopID:        shopdb.ID,
					Name:          p.Name,
					URL:           cleanURL,
					ImageURL:      p.MediaURL.Image,
					PriceShown:    priceShown,
					PriceOriginal: priceOriginal,
					DiscountLabel: discountLabel,
					PromoLabel:    promoLabel,
					Rating:        CleanRating(p.Rating),
					HasDetail:     false,
					UpdatedAt:     time.Now(),
				}

				if err == gorm.ErrRecordNotFound {
					if err := tx.Create(&proddb).Error; err != nil {
						return err
					}
				} else {
					// Update basic info without overwriting HasDetail to false if it's already true
					existingProduct.Name = p.Name
					existingProduct.URL = cleanURL
					existingProduct.ImageURL = p.MediaURL.Image
					existingProduct.PriceShown = priceShown
					existingProduct.PriceOriginal = priceOriginal
					existingProduct.DiscountLabel = discountLabel
					existingProduct.PromoLabel = promoLabel
					existingProduct.Rating = CleanRating(p.Rating)
					existingProduct.UpdatedAt = time.Now()
					if err := tx.Save(&existingProduct).Error; err != nil {
						return err
					}
				}

				// Associate product with keyword in junction table
				prodKw := db.ProductKeyword{
					ProductID: pID,
					KeywordID: kwRecord.ID,
				}
				if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&prodKw).Error; err != nil {
					return err
				}

				scrapedProducts = append(scrapedProducts, proddb)
			}
			return nil
		})

		if err != nil {
			logScrape("Gagal menyimpan hasil pencarian ke DB", map[string]interface{}{"error": err.Error()})
			SetFailed(err.Error())
			return nil, err
		}

		logScrape("Pencarian GQL selesai untuk halaman ini", map[string]interface{}{"page": page, "new_count": len(products)})

		if page < totalPages {
			logScrape("Jeda dinonaktifkan untuk pengujian cepat (1ms)...", nil)
			time.Sleep(1 * time.Millisecond)
		}
	}

	logScrape("Tahap 1 (Pencarian GQL) selesai", map[string]interface{}{"total_scraped": len(scrapedProducts)})
	SetCompleted()
	return scrapedProducts, nil
}

// ScrapeProductDetails processes deep HTML PDP and Shop scrapes for selected product IDs
func ScrapeProductDetails(gConn *gorm.DB, productIDs []string) error {
	totalProducts := len(productIDs)
	ResetStatus("running", "", totalProducts)
	logScrape("Memulai scraping detail mendalam (Tahap 2)", map[string]interface{}{"total_products": totalProducts})

	// Query keyword name for this batch
	var keywordName string
	if totalProducts > 0 {
		gConn.Table("search_keywords").
			Select("search_keywords.keyword").
			Joins("JOIN product_keywords pk ON pk.keyword_id = search_keywords.id").
			Where("pk.product_id = ?", productIDs[0]).
			Limit(1).Scan(&keywordName)
	}

	// Create ScrapeBatch
	batch := db.ScrapeBatch{
		BatchType:     "detail",
		TargetKeyword: keywordName,
		StartAt:       time.Now(),
		TotalItems:    totalProducts,
		Status:        "running",
	}
	if err := gConn.Create(&batch).Error; err != nil {
		logger.Error("Gagal membuat record scrape batch", map[string]interface{}{"error": err.Error()})
	}

	// 1. Get cookies
	var session db.Session
	err := gConn.Where("key = ?", "tokopedia").First(&session).Error
	if err != nil {
		errMsg := "session 'tokopedia' tidak ditemukan: " + err.Error()
		SetFailed(errMsg)
		if batch.ID != 0 {
			now := time.Now()
			gConn.Model(&batch).Updates(db.ScrapeBatch{
				Status:       "failed",
				EndAt:        &now,
				ErrorMessage: errMsg,
			})
		}
		return fmt.Errorf("session 'tokopedia' tidak ditemukan: %w", err)
	}

	var cookies []CookieItem
	err = json.Unmarshal([]byte(session.Cookies), &cookies)
	if err != nil {
		errMsg := "gagal unmarshal cookies: " + err.Error()
		SetFailed(errMsg)
		if batch.ID != 0 {
			now := time.Now()
			gConn.Model(&batch).Updates(db.ScrapeBatch{
				Status:       "failed",
				EndAt:        &now,
				ErrorMessage: errMsg,
			})
		}
		return fmt.Errorf("gagal unmarshal cookies: %w", err)
	}

	client := GetIPv4OnlyClient()

	shopCache := make(map[string]ShopDetails)
	consecutiveBlocks := 0

	for idx, pID := range productIDs {
		// Get product record from DB
		var product db.Product
		err = gConn.Preload("Shop").Where("id = ?", pID).First(&product).Error
		if err != nil {
			logScrape("Produk tidak ditemukan di database. Dilewati.", map[string]interface{}{"product_id": pID})
			if batch.ID != 0 {
				gConn.Model(&batch).UpdateColumn("processed_items", idx+1)
			}
			continue
		}

		UpdateProgress(idx+1, product.Name)
		logScrape("Memproses detail produk", map[string]interface{}{"index": idx+1, "total": totalProducts, "product_id": pID, "name": product.Name})

		// Capture product scraping start time (excluding cooldown)
		scrapedStartAt := time.Now()

		// Fetch HTML PDP
		htmlContent, err := FetchHTML(client, product.URL, cookies)
		if err != nil {
			logScrape("Gagal fetch detail HTML", map[string]interface{}{"product_id": pID, "error": err.Error()})
			product.FailureReason = "Gagal Fetch: " + err.Error()
			gConn.Save(&product)
			if batch.ID != 0 {
				gConn.Model(&batch).UpdateColumn("processed_items", idx+1)
			}
			consecutiveBlocks = 0 // network error, not block
			continue
		}

		if htmlContent == "BLOCKED_403" || htmlContent == "BLOCKED_429" {
			logScrape("Terblokir anti-bot. Cooldown dipercepat (100ms)...", nil)
			time.Sleep(100 * time.Millisecond)
			
			// RESET THE CLOCK AFTER COOLDOWN SLEEP!
			scrapedStartAt = time.Now()

			htmlContent, err = FetchHTML(client, product.URL, cookies)
			if err != nil || htmlContent == "BLOCKED_403" || htmlContent == "BLOCKED_429" {
				logScrape("Tetap terblokir. Lewati produk ini", map[string]interface{}{"product_id": pID})
				product.FailureReason = "Terblokir Anti-Bot (403/429)"
				gConn.Save(&product)
				if batch.ID != 0 {
					gConn.Model(&batch).UpdateColumn("processed_items", idx+1)
				}
				
				consecutiveBlocks++
				if consecutiveBlocks >= 3 {
					errMsg := "Scraping dihentikan otomatis karena terblokir anti-bot Tokopedia 3 kali berturut-turut. Silakan perbarui session cookie atau ganti IP/VPN."
					logScrape(errMsg, nil)
					SetFailed(errMsg)
					if batch.ID != 0 {
						now := time.Now()
						gConn.Model(&batch).Updates(db.ScrapeBatch{
							Status:       "failed",
							EndAt:        &now,
							ErrorMessage: errMsg,
						})
					}
					return fmt.Errorf(errMsg)
				}
				continue
			}
		}

		consecutiveBlocks = 0 // Reset on successful fetch

		// Extract cache JSON
		pdpCache, err := ExtractCacheJSON(htmlContent)
		if err != nil {
			logScrape("Gagal ekstrak cache JSON. Lewati detail mendalam.", map[string]interface{}{"product_id": pID, "error": err.Error()})
			product.FailureReason = "Gagal Ekstrak Cache JSON"
			gConn.Save(&product)
			continue
		}

		pdp := ParsePDPDetails(pdpCache, htmlContent)

		// Shop profiling
		var shopdb db.Shop
		if pdp.ShopDomain != "" {
			var sDetails ShopDetails
			var cached bool

			if cachedDetails, found := shopCache[pdp.ShopDomain]; found {
				sDetails = cachedDetails
				cached = true
			} else {
				logger.Info("Menarik profil toko", map[string]interface{}{"shop_domain": pdp.ShopDomain})
				shopURL := fmt.Sprintf("https://www.tokopedia.com/%s", pdp.ShopDomain)
				shopHTML, err := FetchHTML(client, shopURL, cookies)
				if err == nil && shopHTML != "BLOCKED_403" && shopHTML != "BLOCKED_429" {
					sCache, err := ExtractCacheJSON(shopHTML)
					if err == nil {
						sDetails = ParseShopDetails(sCache)
						shopCache[pdp.ShopDomain] = sDetails
						time.Sleep(time.Duration(rand.Intn(2)+1) * time.Second)
					}
				}
			}

			if cached {
				logger.Info("Profil toko sudah tersimpan di cache lokal", map[string]interface{}{"shop_domain": pdp.ShopDomain})
			}

			shopdb = db.Shop{
				ID:           pdp.ShopID,
				Name:         pdp.ShopName,
				Domain:       pdp.ShopDomain,
				City:         product.Shop.City,
				OpenedSince:  ParseShopDate(sDetails.CreatedDate),
				AvatarURL:    sDetails.ShopAvatar,
				Rating:       sDetails.RatingScore,
				TotalReviews: sDetails.TotalReviews,
				UpdatedAt:    time.Now(),
			}
			if shopdb.ID == "" {
				shopdb.ID = product.ShopID
			}
		} else {
			shopdb = product.Shop
		}

		// Load prices and basic metadata directly from Product table fallback (populated during GQL search)
		priceShown := pdp.MinVariantPrice
		if priceShown == 0 {
			priceShown = product.PriceShown
		}
		priceOriginal := product.PriceOriginal
		if priceOriginal == 0 {
			priceOriginal = priceShown
		}
		discountLabel := product.DiscountLabel
		promoLabel := product.PromoLabel
		rating := product.Rating

		variantsListJSON := pdp.VariantsList
		if pdp.TotalVariants == 0 {
			discPercent := 0
			if discountLabel != "" {
				discPercent = CleanWishlist(discountLabel)
			}
			singleVariant := []VariantItem{
				{
					Option:          "Utama",
					Price:           priceShown,
					Stock:           pdp.TotalStock,
					DiscountPercent: discPercent,
				},
			}
			jsonBytes, err := json.Marshal(singleVariant)
			if err == nil {
				variantsListJSON = string(jsonBytes)
			} else {
				variantsListJSON = "[]"
			}
		}

		// Update database in single transaction
		err = gConn.Transaction(func(tx *gorm.DB) error {
			// 1. Save Shop Profile
			if shopdb.ID != "" {
				if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&shopdb).Error; err != nil {
					return err
				}
				product.ShopID = shopdb.ID
			}

			// 2. Update Product details
			product.Description = pdp.Description
			product.Condition = pdp.Condition
			product.MinOrder = CleanWishlist(pdp.MinOrder)
			product.Category = pdp.Category
			product.Etalase = pdp.Etalase
			product.HasDetail = true
			product.FailureReason = ""
			product.UpdatedAt = time.Now()

			if err := tx.Save(&product).Error; err != nil {
				return err
			}

			scrapedEndAt := time.Now()
			var bID *uint
			if batch.ID != 0 {
				bID = &batch.ID
			}

			// 3. Create Rich Snapshot
			snapdb := db.ProductSnapshot{
				ProductID:       product.ID,
				PriceShown:      priceShown,
				PriceOriginal:   priceOriginal,
				DiscountLabel:   discountLabel,
				PromoLabel:      promoLabel,
				TotalStock:      pdp.TotalStock,
				WishlistCount:   pdp.WishlistCount,
				Rating:          rating,
				RatingStar5:     pdp.RatingStar5,
				RatingStar4:     pdp.RatingStar4,
				RatingStar3:     pdp.RatingStar3,
				RatingStar2:     pdp.RatingStar2,
				RatingStar1:     pdp.RatingStar1,
				TotalVariants:   pdp.TotalVariants,
				MinVariantPrice: pdp.MinVariantPrice,
				MaxVariantPrice: pdp.MaxVariantPrice,
				VariantsList:    variantsListJSON,
				BatchID:         bID,
				ScrapedStartAt:  scrapedStartAt,
				ScrapedEndAt:    scrapedEndAt,
				ScrapedAt:       scrapedEndAt,
			}

			logScrape("Memproses snapshot produk mendalam", map[string]interface{}{
				"price": priceShown, "stock": pdp.TotalStock, "wishlist": pdp.WishlistCount,
			})

			if err := tx.Create(&snapdb).Error; err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			logScrape("Gagal menyimpan detail produk ke DB", map[string]interface{}{"product_id": pID, "error": err.Error()})
			if batch.ID != 0 {
				gConn.Model(&batch).UpdateColumn("processed_items", idx+1)
			}
		} else {
			logScrape("Detail produk berhasil diperbarui", map[string]interface{}{"product_id": pID})
			if batch.ID != 0 {
				gConn.Model(&batch).UpdateColumn("processed_items", idx+1)
			}
		}

		// Cooldown between product detail page requests
		if idx+1 < totalProducts {
			logScrape("Jeda dinonaktifkan untuk pengujian cepat (1ms)...", nil)
			time.Sleep(1 * time.Millisecond)
		}
	}

	// Close batch as completed
	if batch.ID != 0 {
		now := time.Now()
		gConn.Model(&batch).Updates(db.ScrapeBatch{
			Status: "completed",
			EndAt:  &now,
		})
	}

	logScrape("Tahap 2 (Detail Scraping) selesai penuh", map[string]interface{}{"total_products": totalProducts})
	SetCompleted()
	return nil
}
