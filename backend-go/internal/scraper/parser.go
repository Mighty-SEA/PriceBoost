package scraper

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// PDPDetails holds parsed rich data from a product page
type PDPDetails struct {
	Condition        string
	MinOrder         string
	Category         string
	Etalase          string
	Description      string
	RatingStar5      int
	RatingStar4      int
	RatingStar3      int
	RatingStar2      int
	RatingStar1      int
	TotalVariants    int
	MinVariantPrice  float64
	MaxVariantPrice  float64
	VariantsList     string
	ShopID           string
	ShopName         string
	ShopDomain       string
	IsCOD            bool
	TotalStock       int
	WishlistCount    int
}

// ShopDetails holds parsed details from a shop page
type ShopDetails struct {
	CreatedDate  string
	ShopAvatar   string
	RatingScore  float64
	TotalReviews int
}

// ExtractCacheJSON extracts the window.__cache JSON string from HTML
func ExtractCacheJSON(html string) (map[string]interface{}, error) {
	// Try pattern 1: window.__cache = { ... };
	re1 := regexp.MustCompile(`(?s)window\.__cache\s*=\s*(\{.*?\});`)
	match := re1.FindStringSubmatch(html)
	var jsonStr string

	if len(match) > 1 {
		jsonStr = match[1]
	} else {
		// Try pattern 2: window.__cache = { ... } window.__ or </script>
		re2 := regexp.MustCompile(`(?s)window\.__cache\s*=\s*(\{.*?\})\s*(?:window\.__|$|</script>)`)
		match2 := re2.FindStringSubmatch(html)
		if len(match2) > 1 {
			jsonStr = match2[1]
		}
	}

	if jsonStr == "" {
		return nil, errors.New("window.__cache not found in HTML")
	}

	var cache map[string]interface{}
	err := json.Unmarshal([]byte(jsonStr), &cache)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal cache JSON: %w", err)
	}

	return cache, nil
}

// ParsePDPDetails parses the PDP GQL Cache map into PDPDetails struct
func ParsePDPDetails(cache map[string]interface{}, html string) PDPDetails {
	details := PDPDetails{
		Condition: "Baru",
		MinOrder:  "1 Buah",
		IsCOD:     false,
	}

	// 1. Fallback specs & description from HTML using regex (if cache doesn't contain them)
	specs := make(map[string]string)
	specReg := regexp.MustCompile(`\{"title"\s*:\s*"([^"]+)"\s*,\s*"subtitle"\s*:\s*"([^"]+)"`)
	matches := specReg.FindAllStringSubmatch(html, -1)
	for _, m := range matches {
		if len(m) > 2 {
			specs[m[1]] = m[2]
		}
	}

	if cond, ok := specs["Kondisi"]; ok {
		details.Condition = cond
	}
	if mo, ok := specs["Pemesanan Minimum"]; ok {
		details.MinOrder = mo
	}
	if cat, ok := specs["Kategori"]; ok {
		details.Category = cat
	}
	if et, ok := specs["Etalase"]; ok {
		details.Etalase = et
	}

	// Try extracting description using regex from HTML
	descReg := regexp.MustCompile(`(?s)data-testid="lblPDPDescriptionProduk"[^>]*>(.*?)</div>`)
	descMatch := descReg.FindStringSubmatch(html)
	if len(descMatch) > 1 {
		desc := descMatch[1]
		desc = strings.ReplaceAll(desc, "<br>", "\n")
		desc = strings.ReplaceAll(desc, "<br/>", "\n")
		desc = strings.ReplaceAll(desc, "<br />", "\n")
		// Strip HTML tags
		tagReg := regexp.MustCompile(`<[^<]+?>`)
		desc = tagReg.ReplaceAllString(desc, "")
		desc = strings.ReplaceAll(desc, "&quot;", "\"")
		desc = strings.ReplaceAll(desc, "&amp;", "&")
		desc = strings.ReplaceAll(desc, "&lt;", "<")
		desc = strings.ReplaceAll(desc, "&gt;", ">")
		details.Description = strings.TrimSpace(desc)
	}

	// 2. Extract fields from GQL Cache
	// A. Kategori Breadcrumbs
	for k, v := range cache {
		if strings.HasPrefix(k, "pdpCategory") && !strings.HasPrefix(k, "pdpCategoryDetail") {
			if catObj, ok := v.(map[string]interface{}); ok {
				if detailArr, ok := catObj["detail"].([]interface{}); ok {
					var catNames []string
					for _, item := range detailArr {
						if ref, ok := item.(map[string]interface{}); ok {
							refID, _ := ref["id"].(string)
							if refID != "" {
								if node, ok := cache[refID].(map[string]interface{}); ok {
									if name, ok := node["name"].(string); ok && name != "" {
										catNames = append(catNames, name)
									}
								}
							}
						}
					}
					if len(catNames) > 0 {
						details.Category = strings.Join(catNames, " > ")
					}
				}
			}
			break
		}
	}

	// B. Description Alternative from Cache
	for k, v := range cache {
		if strings.Contains(k, "productDetailDescription") {
			if descObj, ok := v.(map[string]interface{}); ok {
				if contentVal, ok := descObj["content"].(string); ok && contentVal != "" {
					details.Description = strings.TrimSpace(contentVal)
				}
			}
			break
		}
	}

	// C. Rating Breakdown (Stars 1-5)
	for k, v := range cache {
		if strings.Contains(k, "productrevGetProductRatingAndTopics") && strings.Contains(k, "rating.detail") {
			if val, ok := v.(map[string]interface{}); ok {
				rateVal := fmt.Sprintf("%v", val["rate"])
				totalRev := 0
				if tr, ok := val["totalReviews"].(float64); ok {
					totalRev = int(tr)
				} else if trStr, ok := val["totalReviews"].(string); ok {
					totalRev = CleanWishlist(trStr) // Reuses helper to parse strings like "1.2rb"
				}

				switch rateVal {
				case "5":
					details.RatingStar5 = totalRev
				case "4":
					details.RatingStar4 = totalRev
				case "3":
					details.RatingStar3 = totalRev
				case "2":
					details.RatingStar2 = totalRev
				case "1":
					details.RatingStar1 = totalRev
				}
			}
		}
	}

	// D. Wishlist Count
	for _, v := range cache {
		if valMap, ok := v.(map[string]interface{}); ok {
			if wc, ok := valMap["wishlistCount"]; ok {
				wcStr := fmt.Sprintf("%v", wc)
				details.WishlistCount = CleanWishlist(wcStr)
				break
			}
		}
	}

	// E. COD Status
	for _, v := range cache {
		if valMap, ok := v.(map[string]interface{}); ok {
			if isCod, ok := valMap["isCOD"]; ok {
				if isCodBool, ok := isCod.(bool); ok {
					details.IsCOD = isCodBool
					break
				}
			}
		}
	}

	// F. Shop Basic Info from pdpBasicInfo
	for k, v := range cache {
		if strings.HasPrefix(k, "pdpBasicInfo") {
			if basicObj, ok := v.(map[string]interface{}); ok {
				details.ShopID = fmt.Sprintf("%v", basicObj["shopID"])
				// Mask shop Name and Domain for research ethics compliance
				details.ShopName = "Merchant_" + details.ShopID
				details.ShopDomain = "merchant-" + details.ShopID
			}
			break
		}
	}

	// G. Variants and stock
	var variantComp map[string]interface{}
	for k, v := range cache {
		if strings.Contains(k, "components") && strings.HasSuffix(k, ".data.0") {
			if valMap, ok := v.(map[string]interface{}); ok {
				if _, hasVariants := valMap["variants"]; hasVariants {
					if _, hasChildren := valMap["children"]; hasChildren {
						variantComp = valMap
						break
					}
				}
			}
		}
	}

	if variantComp != nil {
		if childrenRefs, ok := variantComp["children"].([]interface{}); ok {
			var prices []float64
			var structuredVariants []VariantItem

			for _, item := range childrenRefs {
				if ref, ok := item.(map[string]interface{}); ok {
					refID, _ := ref["id"].(string)
					if refID != "" {
						if child, ok := cache[refID].(map[string]interface{}); ok {
							// Price
							var priceVal float64
							if p, ok := child["price"].(float64); ok {
								priceVal = p
							} else if p, ok := child["price"].(string); ok {
								priceVal = CleanPrice(p)
							}

							// Discount
							discPercentVal := 0
							if dp := child["discPercentage"]; dp != nil {
								discPercentVal = CleanWishlist(fmt.Sprintf("%v", dp))
							}

							// Options list
							var optNames []string
							if optJSON, ok := child["optionName"].(map[string]interface{}); ok {
								if optJSON["type"] == "json" {
									if jsonArr, ok := optJSON["json"].([]interface{}); ok {
										for _, o := range jsonArr {
											optNames = append(optNames, fmt.Sprintf("%v", o))
										}
									}
								}
							}
							optStr := strings.Join(optNames, ", ")

							// Stock
							stockVal := 0
							if stockRef, ok := child["stock"].(map[string]interface{}); ok {
								stockID, _ := stockRef["id"].(string)
								if stockID != "" {
									if stockNode, ok := cache[stockID].(map[string]interface{}); ok {
										if sVal, ok := stockNode["stock"].(float64); ok {
											stockVal = int(sVal)
										} else if sVal, ok := stockNode["stock"].(string); ok {
											stockVal = CleanWishlist(sVal)
										}
									}
								}
							}

							prices = append(prices, priceVal)
							structuredVariants = append(structuredVariants, VariantItem{
								Option:          optStr,
								Price:           priceVal,
								Stock:           stockVal,
								DiscountPercent: discPercentVal,
							})
							details.TotalStock += stockVal
						}
					}
				}
			}

			if len(prices) > 0 {
				details.TotalVariants = len(structuredVariants)
				maxPrice := maxFloat(prices)
				details.MaxVariantPrice = maxPrice
				
				// Apply 40% threshold to filter out cheap accessory bait variants (like socks, stickers, laces)
				threshold := maxPrice * 0.40
				var validPrices []float64
				for _, p := range prices {
					if p >= threshold {
						validPrices = append(validPrices, p)
					}
				}
				
				if len(validPrices) > 0 {
					details.MinVariantPrice = minFloat(validPrices)
				} else {
					details.MinVariantPrice = minFloat(prices)
				}
				
				// Serialize to structured JSON string
				jsonBytes, err := json.Marshal(structuredVariants)
				if err == nil {
					details.VariantsList = string(jsonBytes)
				} else {
					details.VariantsList = "[]"
				}
			}
		}
	} else {
		// Single stock fallback
		for k, v := range cache {
			if strings.Contains(k, "pdpContentSnapshotStock") || strings.Contains(strings.ToLower(k), "stock") {
				if valMap, ok := v.(map[string]interface{}); ok {
					if val, ok := valMap["value"]; ok {
						valStr := fmt.Sprintf("%v", val)
						parsedStock := CleanWishlist(valStr)
						// Safe check: exclude internal IDs (like 143999980) or timestamps being parsed as stock
						if parsedStock < 100000 {
							details.TotalStock = parsedStock
							break
						}
					}
				}
			}
		}
	}

	return details
}

// ParseShopDetails parses the Shop GQL Cache map into ShopDetails struct
func ParseShopDetails(cache map[string]interface{}) ShopDetails {
	details := ShopDetails{}

	// 1. Dibuat Pada (openSince)
	for _, v := range cache {
		if valMap, ok := v.(map[string]interface{}); ok {
			if valMap["__typename"] == "createData" {
				if openSince, ok := valMap["openSince"].(string); ok {
					details.CreatedDate = openSince
					break
				}
			}
		}
	}

	// 2. Avatar Toko (avatar)
	for _, v := range cache {
		if valMap, ok := v.(map[string]interface{}); ok {
			if valMap["__typename"] == "imageData" {
				if _, ok := valMap["avatar"].(string); ok {
					details.ShopAvatar = "" // Cleared for research ethics compliance
					break
				}
			}
		}
	}

	// 3. Rating Toko (ratingScore & totalRating)
	for _, v := range cache {
		if valMap, ok := v.(map[string]interface{}); ok {
			if valMap["__typename"] == "productrevShopRating" {
				if scoreStr, ok := valMap["ratingScore"].(string); ok {
					details.RatingScore = CleanRating(scoreStr)
				} else if scoreNum, ok := valMap["ratingScore"].(float64); ok {
					details.RatingScore = scoreNum
				}

				if total, ok := valMap["totalRating"].(string); ok {
					details.TotalReviews = CleanWishlist(total)
				} else if totalNum, ok := valMap["totalRating"].(float64); ok {
					details.TotalReviews = int(totalNum)
				}
				break
			}
		}
	}

	return details
}

// Helper formatting and math functions
func formatPrice(val float64) string {
	s := fmt.Sprintf("%.0f", val)
	var result []string
	length := len(s)
	for i := length; i > 0; i -= 3 {
		start := i - 3
		if start < 0 {
			start = 0
		}
		result = append([]string{s[start:i]}, result...)
	}
	return strings.Join(result, ".")
}

func minFloat(arr []float64) float64 {
	if len(arr) == 0 {
		return 0
	}
	min := arr[0]
	for _, v := range arr {
		if v < min {
			min = v
		}
	}
	return min
}

func maxFloat(arr []float64) float64 {
	if len(arr) == 0 {
		return 0
	}
	max := arr[0]
	for _, v := range arr {
		if v > max {
			max = v
		}
	}
	return max
}

// VariantItem represents structured variant details for JSON output
type VariantItem struct {
	Option          string  `json:"option"`
	Price           float64 `json:"price"`
	Stock           int     `json:"stock"`
	DiscountPercent int     `json:"discount_percent"`
}
