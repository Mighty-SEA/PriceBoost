package api

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"priceboost-backend/internal/db"
	"priceboost-backend/internal/logger"
	"priceboost-backend/internal/scraper"
)

type SessionInput struct {
	Cookies []interface{} `json:"cookies" binding:"required"`
}

type ScrapeInput struct {
	Keyword string `json:"keyword" binding:"required"`
	Pages   int    `json:"pages"`
}

// UploadSessionHandler saves cookies json string into the database
func UploadSessionHandler(c *gin.Context) {
	// We read raw body to allow flexibility (both array of cookies or EditThisCookie structure)
	var rawBody []interface{}
	if err := c.ShouldBindJSON(&rawBody); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format. Expected an array of cookies."})
		return
	}

	cookiesJSON, err := json.Marshal(rawBody)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to serialize cookies"})
		return
	}

	session := db.Session{
		Key:       "tokopedia",
		Cookies:   string(cookiesJSON),
		UpdatedAt: time.Now(),
	}

	// Save or Update GORM
	err = db.DB.Save(&session).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save session to database: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"message":    "Tokopedia session cookies saved successfully to database.",
		"updated_at": session.UpdatedAt,
	})
}

// CheckSessionHandler checks if cookies are present in DB
func CheckSessionHandler(c *gin.Context) {
	var session db.Session
	err := db.DB.Where("key = ?", "tokopedia").First(&session).Error
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"has_session": false,
			"message":     "No session cookies found. Please upload cookies.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"has_session": true,
		"updated_at":  session.UpdatedAt,
		"cookies":     session.Cookies,
		"message":     "Session cookies are active.",
	})
}

type DetailScrapeInput struct {
	ProductIDs []string `json:"product_ids" binding:"required"`
}

// TriggerSearchScrapeHandler runs search GQL scrape synchronously and returns results
func TriggerSearchScrapeHandler(c *gin.Context) {
	var input ScrapeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Pages <= 0 {
		input.Pages = 1
	}

	// Verify session exists
	var session db.Session
	err := db.DB.Where("key = ?", "tokopedia").First(&session).Error
	if err != nil {
		c.JSON(http.StatusPreconditionFailed, gin.H{
			"error": "No session cookies found. Please set session cookies via /api/session first.",
		})
		return
	}

	// Run Search Scraper synchronously (GQL search is fast)
	products, err := scraper.ScrapeSearchResults(db.DB, input.Keyword, input.Pages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Scraping search failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"count":  len(products),
		"data":   products,
	})
}

// TriggerDetailScrapeHandler triggers product detail HTML scrape asynchronously in a goroutine
func TriggerDetailScrapeHandler(c *gin.Context) {
	var input DetailScrapeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(input.ProductIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Product IDs slice cannot be empty"})
		return
	}

	// Verify session exists
	var session db.Session
	err := db.DB.Where("key = ?", "tokopedia").First(&session).Error
	if err != nil {
		c.JSON(http.StatusPreconditionFailed, gin.H{
			"error": "No session cookies found. Please set session cookies via /api/session first.",
		})
		return
	}

	// Run Detail Scraper asynchronously
	go func() {
		err := scraper.ScrapeProductDetails(db.DB, input.ProductIDs)
		if err != nil {
			logger.Error("Background Detail Scraper Error", map[string]interface{}{"error": err.Error()})
		}
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Detail scraping started in background for %d products.", len(input.ProductIDs)),
	})
}

// GetProductsHandler returns a list of products with their latest snapshots
func GetProductsHandler(c *gin.Context) {
	type ProductResult struct {
		db.Product
		ShopName        string    `json:"shop_name"`
		ShopCity        string    `json:"shop_city"`
		PriceShown      float64   `json:"price_shown"`
		PriceOriginal   float64   `json:"price_original"`
		DiscountLabel   string    `json:"discount_label"`
		PromoLabel      string    `json:"promo_label"`
		TotalStock      int       `json:"total_stock"`
		WishlistCount   int       `json:"wishlist_count"`
		RatingVal       float64   `json:"rating"`
		RatingStar5     int       `gorm:"column:rating_star_5" json:"rating_star_5"`
		RatingStar4     int       `gorm:"column:rating_star_4" json:"rating_star_4"`
		RatingStar3     int       `gorm:"column:rating_star_3" json:"rating_star_3"`
		RatingStar2     int       `gorm:"column:rating_star_2" json:"rating_star_2"`
		RatingStar1     int       `gorm:"column:rating_star_1" json:"rating_star_1"`
		TotalVariants   int       `json:"total_variants"`
		MinVariantPrice float64   `json:"min_variant_price"`
		MaxVariantPrice float64   `json:"max_variant_price"`
		VariantsList    string    `json:"variants_list"`
		ScrapedAt       time.Time `json:"scraped_at"`
		KeywordName     string    `json:"keyword_name"`
		ShopRating      float64   `json:"shop_rating"`
		QualityFlags    []string  `gorm:"-" json:"quality_flags"`
	}

	keywordID := c.Query("keyword_id")
	var results []ProductResult
	var err error

	if keywordID != "" {
		query := `
			SELECT p.id, p.shop_id, p.name, p.url, p.description, p.condition, p.min_order, 
			       p.category, p.etalase, p.image_url, p.has_detail, p.failure_reason, p.created_at, p.updated_at,
			       sh.name as shop_name, sh.city as shop_city, sh.rating as shop_rating,
			       COALESCE(s.price_shown, p.price_shown) as price_shown, 
			       COALESCE(s.price_original, p.price_original) as price_original, 
			       COALESCE(s.discount_label, p.discount_label) as discount_label, 
			       COALESCE(s.promo_label, p.promo_label) as promo_label, 
			       s.total_stock, s.wishlist_count, 
			       COALESCE(s.rating, p.rating) as rating_val, 
			       s.rating_star_5, s.rating_star_4, s.rating_star_3, s.rating_star_2, s.rating_star_1,
			       s.total_variants, s.min_variant_price, s.max_variant_price, s.variants_list, s.scraped_at,
			       COALESCE(sk.keyword, 'Tanpa Kategori') as keyword_name
			FROM products p
			LEFT JOIN shops sh ON p.shop_id = sh.id
			INNER JOIN product_keywords pk ON p.id = pk.product_id
			LEFT JOIN search_keywords sk ON pk.keyword_id = sk.id
			LEFT JOIN (
				SELECT DISTINCT ON (product_id) *
				FROM product_snapshots
				ORDER BY product_id, scraped_at DESC
			) s ON p.id = s.product_id
			WHERE pk.keyword_id = ?
			ORDER BY p.updated_at DESC
		`
		err = db.DB.Raw(query, keywordID).Scan(&results).Error
	} else {
		query := `
			SELECT p.id, p.shop_id, p.name, p.url, p.description, p.condition, p.min_order, 
			       p.category, p.etalase, p.image_url, p.has_detail, p.failure_reason, p.created_at, p.updated_at,
			       sh.name as shop_name, sh.city as shop_city, sh.rating as shop_rating,
			       COALESCE(s.price_shown, p.price_shown) as price_shown, 
			       COALESCE(s.price_original, p.price_original) as price_original, 
			       COALESCE(s.discount_label, p.discount_label) as discount_label, 
			       COALESCE(s.promo_label, p.promo_label) as promo_label, 
			       s.total_stock, s.wishlist_count, 
			       COALESCE(s.rating, p.rating) as rating_val, 
			       s.rating_star_5, s.rating_star_4, s.rating_star_3, s.rating_star_2, s.rating_star_1,
			       s.total_variants, s.min_variant_price, s.max_variant_price, s.variants_list, s.scraped_at,
			       COALESCE(sk.keyword, 'Tanpa Kategori') as keyword_name
			FROM products p
			LEFT JOIN shops sh ON p.shop_id = sh.id
			LEFT JOIN product_keywords pk ON p.id = pk.product_id
			LEFT JOIN search_keywords sk ON pk.keyword_id = sk.id
			LEFT JOIN (
				SELECT DISTINCT ON (product_id) *
				FROM product_snapshots
				ORDER BY product_id, scraped_at DESC
			) s ON p.id = s.product_id
			ORDER BY p.updated_at DESC
		`
		err = db.DB.Raw(query).Scan(&results).Error
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products: " + err.Error()})
		return
	}

	// 1. Hitung jumlah URL untuk mendeteksi duplikat
	urlCounts := make(map[string]int)
	for _, p := range results {
		if p.URL != "" {
			urlCounts[p.URL]++
		}
	}

	// 2. Kumpulkan harga untuk hitung IQR per Kategori Keyword
	keywordPrices := make(map[string][]float64)
	for _, p := range results {
		if p.HasDetail && p.PriceShown > 0 {
			keywordPrices[p.KeywordName] = append(keywordPrices[p.KeywordName], p.PriceShown)
		}
	}

	type IQRBounds struct {
		Lower float64
		Upper float64
	}
	iqrBoundsMap := make(map[string]IQRBounds)
	for kw, prices := range keywordPrices {
		n := len(prices)
		if n >= 4 {
			sort.Float64s(prices)
			percentile := func(pct float64) float64 {
				idx := pct * float64(n-1)
				lowIdx := math.Floor(idx)
				highIdx := math.Ceil(idx)
				if lowIdx == highIdx {
					return prices[int(lowIdx)]
				}
				return prices[int(lowIdx)] + (prices[int(highIdx)]-prices[int(lowIdx)])*(idx-lowIdx)
			}
			q1 := percentile(0.25)
			q3 := percentile(0.75)
			p5 := percentile(0.05) // 5th percentile (cheapest 5% to exclude accessories)
			iqr := q3 - q1
			
			lowerBound := q1 - 1.5*iqr
			if lowerBound < p5 {
				lowerBound = p5
			}
			
			iqrBoundsMap[kw] = IQRBounds{
				Lower: lowerBound,
				Upper: q3 + 1.5*iqr,
			}
		}
	}

	// 3. Tentukan Lencana Kualitas (Quality Flags) per produk
	for i := range results {
		var flags []string
		p := &results[i]

		if !p.HasDetail {
			flags = append(flags, "pending")
		} else {
			// Deteksi ulasan kosong
			totalReviews := p.RatingStar5 + p.RatingStar4 + p.RatingStar3 + p.RatingStar2 + p.RatingStar1
			if totalReviews == 0 {
				flags = append(flags, "no_reviews")
			}
			// Deteksi stok habis
			if p.TotalStock == 0 {
				flags = append(flags, "out_of_stock")
			}
			// Deteksi stok berlebih / anomali dropshipper (> 100.000 Pcs)
			if p.TotalStock > 100000 {
				flags = append(flags, "outlier")
			}
			// Deteksi outlier harga
			if bounds, exists := iqrBoundsMap[p.KeywordName]; exists {
				if p.PriceShown < bounds.Lower || p.PriceShown > bounds.Upper {
					flags = append(flags, "outlier")
				}
			}
		}

		// Deteksi duplikat tautan
		if urlCounts[p.URL] > 1 {
			flags = append(flags, "duplicate")
		}

		p.QualityFlags = flags
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"count":  len(results),
		"data":   results,
	})
}

// GetProductHistoryHandler returns the history of snapshots for a single product
func GetProductHistoryHandler(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Product ID is required"})
		return
	}

	var history []db.ProductSnapshot
	err := db.DB.Where("product_id = ?", id).Order("scraped_at ASC").Find(&history).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch history: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"count":  len(history),
		"data":   history,
	})
}

// GetStatsHandler returns aggregate statistics of products, shops, snapshots, and keywords
func GetStatsHandler(c *gin.Context) {
	var totalProducts int64
	var totalShops int64
	var totalSnapshots int64
	var totalKeywords int64

	db.DB.Model(&db.Product{}).Count(&totalProducts)
	db.DB.Model(&db.Shop{}).Count(&totalShops)
	db.DB.Model(&db.ProductSnapshot{}).Count(&totalSnapshots)
	db.DB.Model(&db.SearchKeyword{}).Count(&totalKeywords)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"total_products":  totalProducts,
			"total_shops":     totalShops,
			"total_snapshots": totalSnapshots,
			"total_keywords":  totalKeywords,
		},
	})
}

// GetScrapeStatusHandler returns the current background scraper job status and logs
func GetScrapeStatusHandler(c *gin.Context) {
	status := scraper.GetStatus()
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   status,
	})
}

// GetKeywordsHandler returns unique search keywords and their progress statistics
func GetKeywordsHandler(c *gin.Context) {
	type KeywordResult struct {
		ID               uint      `json:"id"`
		Keyword          string    `json:"keyword"`
		CreatedAt        time.Time `json:"created_at"`
		TotalProducts    int64     `json:"total_products"`
		DetailedProducts int64     `json:"detailed_products"`
		ValidProducts    int64     `json:"valid_products"`
		OutlierProducts  int64     `json:"outlier_products"`
		PendingProducts  int64     `json:"pending_products"`
		FailedProducts   int64     `json:"failed_products"`
	}

	var results []KeywordResult
	query := `
		WITH latest_snapshots AS (
			SELECT DISTINCT ON (product_id) product_id, price_shown, total_stock
			FROM product_snapshots
			ORDER BY product_id, scraped_at DESC
		),
		kw_bounds AS (
			SELECT 
				pk.keyword_id,
				percentile_cont(0.25) WITHIN GROUP (ORDER BY ls.price_shown) as q1,
				percentile_cont(0.75) WITHIN GROUP (ORDER BY ls.price_shown) as q3,
				percentile_cont(0.05) WITHIN GROUP (ORDER BY ls.price_shown) as p5
			FROM product_keywords pk
			JOIN products p ON pk.product_id = p.id
			JOIN latest_snapshots ls ON p.id = ls.product_id
			WHERE ls.price_shown > 0 AND p.has_detail = true
			GROUP BY pk.keyword_id
		),
		kw_bounds_processed AS (
			SELECT
				keyword_id,
				q1,
				q3,
				p5,
				(q3 - q1) as iqr,
				CASE 
					WHEN (q1 - 1.5 * (q3 - q1)) < p5 THEN p5 
					ELSE (q1 - 1.5 * (q3 - q1)) 
				END as lower_bound,
				(q3 + 1.5 * (q3 - q1)) as upper_bound
			FROM kw_bounds
		),
		product_status AS (
			SELECT 
				pk.keyword_id,
				p.id as product_id,
				p.has_detail,
				p.failure_reason,
				ls.price_shown,
				ls.total_stock,
				bp.lower_bound,
				bp.upper_bound,
				CASE 
					WHEN p.has_detail = true AND (
						ls.price_shown <= 0 OR 
						ls.total_stock > 100000 OR 
						(bp.lower_bound IS NOT NULL AND (ls.price_shown < bp.lower_bound OR ls.price_shown > bp.upper_bound))
					) THEN 1 
					ELSE 0 
				END as is_outlier,
				CASE 
					WHEN p.has_detail = false AND (p.failure_reason IS NULL OR p.failure_reason = '') THEN 1 
					ELSE 0 
				END as is_pending,
				CASE 
					WHEN p.has_detail = false AND p.failure_reason IS NOT NULL AND p.failure_reason != '' THEN 1 
					ELSE 0 
				END as is_failed
			FROM product_keywords pk
			JOIN products p ON pk.product_id = p.id
			LEFT JOIN latest_snapshots ls ON p.id = ls.product_id
			LEFT JOIN kw_bounds_processed bp ON pk.keyword_id = bp.keyword_id
		)
		SELECT 
			sk.id, 
			sk.keyword, 
			sk.created_at,
			COUNT(ps.product_id) as total_products,
			COALESCE(SUM(CASE WHEN ps.has_detail = true THEN 1 ELSE 0 END), 0) as detailed_products,
			COALESCE(SUM(CASE WHEN ps.has_detail = true AND ps.is_outlier = 0 THEN 1 ELSE 0 END), 0) as valid_products,
			COALESCE(SUM(ps.is_outlier), 0) as outlier_products,
			COALESCE(SUM(ps.is_pending), 0) as pending_products,
			COALESCE(SUM(ps.is_failed), 0) as failed_products
		FROM search_keywords sk
		LEFT JOIN product_status ps ON sk.id = ps.keyword_id
		GROUP BY sk.id, sk.keyword, sk.created_at
		ORDER BY sk.created_at DESC
	`

	err := db.DB.Raw(query).Scan(&results).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch search keywords: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   results,
	})
}

type DetailScrapeByKeywordInput struct {
	KeywordID uint `json:"keyword_id" binding:"required"`
	Limit     int  `json:"limit"`
	Force     bool `json:"force"`
}

// TriggerDetailScrapeByKeywordHandler starts async detail scraping for pending products under a keyword
func TriggerDetailScrapeByKeywordHandler(c *gin.Context) {
	var input DetailScrapeByKeywordInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Fetch product IDs under this keyword
	var pendingIDs []string
	var err error
	
	baseQuery := `
		SELECT pk.product_id 
		FROM product_keywords pk
		INNER JOIN products p ON pk.product_id = p.id
		WHERE pk.keyword_id = ?
	`
	if !input.Force {
		baseQuery += " AND p.has_detail = false"
	}

	if input.Limit > 0 {
		baseQuery += " LIMIT ?"
		err = db.DB.Raw(baseQuery, input.KeywordID, input.Limit).Scan(&pendingIDs).Error
	} else {
		err = db.DB.Raw(baseQuery, input.KeywordID).Scan(&pendingIDs).Error
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products: " + err.Error()})
		return
	}

	if len(pendingIDs) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"status":  "success",
			"message": "Semua produk untuk kategori ini sudah memiliki detail lengkap.",
		})
		return
	}

	// 2. Trigger asynchronous detail scraping in background
	go func() {
		err := scraper.ScrapeProductDetails(db.DB, pendingIDs)
		if err != nil {
			logger.Error("Background Detail Scraper by Keyword Error", map[string]interface{}{
				"keyword_id": input.KeywordID,
				"error":      err.Error(),
			})
		}
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Detail scraping di background dimulai untuk %d produk dari kategori ini.", len(pendingIDs)),
	})
}

// GetScrapeBatchesHandler returns a list of all scraping batches
func GetScrapeBatchesHandler(c *gin.Context) {
	var batches []db.ScrapeBatch
	err := db.DB.Order("start_at DESC").Find(&batches).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Gagal mengambil data batch scraping: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   batches,
	})
}

// ProxyImageHandler proxies image requests to bypass browser CORS / ORB hotlinking blocks
func ProxyImageHandler(c *gin.Context) {
	imageURL := c.Query("url")
	if imageURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter url wajib diisi"})
		return
	}

	// Create request
	req, err := http.NewRequest("GET", imageURL, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL tidak valid"})
		return
	}

	// Add realistic headers to bypass CDN blocking
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://www.tokopedia.com/")

	client := &http.Client{
		Timeout: 15 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Gagal mengambil gambar dari CDN: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("CDN merespon dengan status %d", resp.StatusCode)})
		return
	}

	// Copy content type header
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/jpeg"
	}

	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "public, max-age=604800") // Cache for 7 days
	c.Header("Access-Control-Allow-Origin", "*")

	// Stream response body to client
	_, _ = io.Copy(c.Writer, resp.Body)
}

// ReFetchProductDetailsHandler scrapes details for a single product to refresh its data (including image URL)
func ReFetchProductDetailsHandler(c *gin.Context) {
	productID := c.Param("id")
	if productID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter id wajib diisi"})
		return
	}

	// Verify product exists in database
	var prod db.Product
	if err := db.DB.First(&prod, "id = ?", productID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Produk tidak ditemukan"})
		return
	}

	logger.Info(fmt.Sprintf("Memicu penarikan ulang detail produk secara sinkron untuk ID: %s", productID), nil)

	// Run ScrapeProductDetails synchronously for this single product
	err := scraper.ScrapeProductDetails(db.DB, []string{productID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menarik data detail produk: " + err.Error()})
		return
	}

	// Fetch updated product to get new image URL
	var updatedProd db.Product
	if err := db.DB.First(&updatedProd, "id = ?", productID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data produk terupdate"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Gambar produk berhasil diperbarui",
		"data": gin.H{
			"id":        updatedProd.ID,
			"image_url": updatedProd.ImageURL,
		},
	})
}

// DeleteKeywordHandler deletes a search keyword and all its associated data cleanly
func DeleteKeywordHandler(c *gin.Context) {
	keywordIDStr := c.Param("id")
	if keywordIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter id wajib diisi"})
		return
	}

	keywordID, err := strconv.ParseUint(keywordIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID kata kunci tidak valid"})
		return
	}

	// Begin transaction
	tx := db.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 1. Fetch search keyword info to get target_keyword string
	var kw db.SearchKeyword
	if err := tx.First(&kw, keywordID).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusNotFound, gin.H{"error": "Kata kunci tidak ditemukan"})
		return
	}

	logger.Info(fmt.Sprintf("Memulai penghapusan bersih data untuk kata kunci: %s (ID: %d)", kw.Keyword, kw.ID), nil)

	// 2. Delete price recommendations
	if err := tx.Where("keyword_id = ?", kw.ID).Delete(&db.PriceRecommendation{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus rekomendasi AI: " + err.Error()})
		return
	}

	// 3. Delete scrape batches related to this keyword name
	if err := tx.Where("target_keyword = ?", kw.Keyword).Delete(&db.ScrapeBatch{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus batch scraping: " + err.Error()})
		return
	}

	// 4. Get all product IDs associated with this keyword
	var productIDs []string
	err = tx.Table("product_keywords").
		Where("keyword_id = ?", kw.ID).
		Pluck("product_id", &productIDs).Error
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar produk terkait: " + err.Error()})
		return
	}

	// 5. Delete product keyword relations
	if err := tx.Where("keyword_id = ?", kw.ID).Delete(&db.ProductKeyword{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus relasi produk-kata kunci: " + err.Error()})
		return
	}

	// 6. Clean orphaned products and their snapshots
	for _, pID := range productIDs {
		// Check if this product is still linked to other keywords
		var count int64
		tx.Table("product_keywords").Where("product_id = ?", pID).Count(&count)
		if count == 0 {
			// Product is orphan! Clean it up
			// Delete product snapshots first (foreign key dependency)
			if err := tx.Where("product_id = ?", pID).Delete(&db.ProductSnapshot{}).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus snapshots produk: " + err.Error()})
				return
			}
			// Delete product itself
			if err := tx.Where("id = ?", pID).Delete(&db.Product{}).Error; err != nil {
				tx.Rollback()
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus produk: " + err.Error()})
				return
			}
		}
	}

	// 7. Clean orphaned shops (shops that have no products left in database)
	err = tx.Exec(`
		DELETE FROM shops 
		WHERE id NOT IN (SELECT DISTINCT shop_id FROM products WHERE shop_id IS NOT NULL AND shop_id != '')
	`).Error
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal merapikan tabel toko: " + err.Error()})
		return
	}

	// 8. Delete the search keyword itself
	if err := tx.Delete(&kw).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus kata kunci: " + err.Error()})
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi database: " + err.Error()})
		return
	}

	logger.Info(fmt.Sprintf("Sukses menghapus bersih seluruh data kata kunci: %s", kw.Keyword), nil)

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Seluruh data untuk kata kunci '%s' berhasil dihapus secara bersih dari database.", kw.Keyword),
	})
}


