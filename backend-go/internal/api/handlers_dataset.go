package api

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"

	"github.com/gin-gonic/gin"
	"priceboost-backend/internal/db"
)

type DatasetRow struct {
	ProductID     string  `gorm:"column:product_id"`
	ProductName   string  `gorm:"column:product_name"`
	Condition     string  `gorm:"column:condition"`
	MinOrder      int     `gorm:"column:min_order"`
	PriceShown    float64 `gorm:"column:price_shown"`
	PriceOriginal float64 `gorm:"column:price_original"`
	TotalStock    int     `gorm:"column:total_stock"`
	Rating        float64 `gorm:"column:rating"`
	RatingStar5   int     `gorm:"column:rating_star_5"`
	RatingStar4   int     `gorm:"column:rating_star_4"`
	RatingStar3   int     `gorm:"column:rating_star_3"`
	RatingStar2   int     `gorm:"column:rating_star_2"`
	RatingStar1   int     `gorm:"column:rating_star_1"`
	TotalVariants int     `gorm:"column:total_variants"`
	ShopName      string  `gorm:"column:shop_name"`
	ShopReviews   int     `gorm:"column:shop_reviews"`
	ShopCity      string  `gorm:"column:shop_city"`
}

// DownloadDatasetHandler queries all products under a keyword and streams them as a CSV attachment
func DownloadDatasetHandler(c *gin.Context) {
	keywordIDStr := c.Query("keyword_id")
	if keywordIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter keyword_id diperlukan"})
		return
	}

	keywordID, err := strconv.ParseUint(keywordIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter keyword_id tidak valid"})
		return
	}

	// 1. Fetch Keyword details for the filename
	var kw db.SearchKeyword
	if err := db.DB.First(&kw, keywordID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Keyword ID tidak ditemukan"})
		return
	}

	// 2. Query dataset rows
	query := `
		SELECT 
			p.id as product_id, 
			p.name as product_name,
			p.condition, 
			p.min_order,
			s.price_shown, 
			s.price_original, 
			s.total_stock, 
			s.rating, 
			s.rating_star_5,
			s.rating_star_4,
			s.rating_star_3,
			s.rating_star_2,
			s.rating_star_1,
			s.total_variants,
			sh.name as shop_name,
			COALESCE(sh.total_reviews, 0) as shop_reviews,
			sh.city as shop_city
		FROM products p
		JOIN product_keywords pk ON pk.product_id = p.id
		JOIN (
			SELECT DISTINCT ON (product_id) *
			FROM product_snapshots
			ORDER BY product_id, scraped_at DESC
		) s ON s.product_id = p.id
		LEFT JOIN shops sh ON sh.id = p.shop_id
		WHERE pk.keyword_id = ? AND s.price_shown > 0
		ORDER BY p.updated_at DESC
	`

	var rows []DatasetRow
	if err := db.DB.Raw(query, keywordID).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil dataset dari database: " + err.Error()})
		return
	}

	cleanQuery := c.Query("clean")
	isClean := cleanQuery == "true"

	var filteredRows []DatasetRow

	if isClean {
		// Hitung IQR & Saring Data Outlier (Pembersihan Data)
		var prices []float64
		for _, row := range rows {
			if row.PriceShown > 0 {
				prices = append(prices, row.PriceShown)
			}
		}

		n := len(prices)
		if n >= 4 {
			// Buat salinan prices untuk diurutkan
			sortedPrices := make([]float64, len(prices))
			copy(sortedPrices, prices)
			sort.Float64s(sortedPrices)

			percentile := func(pct float64) float64 {
				idx := pct * float64(n-1)
				lowIdx := math.Floor(idx)
				highIdx := math.Ceil(idx)
				if lowIdx == highIdx {
					return sortedPrices[int(lowIdx)]
				}
				return sortedPrices[int(lowIdx)] + (sortedPrices[int(highIdx)]-sortedPrices[int(lowIdx)])*(idx-lowIdx)
			}

			q1 := percentile(0.25)
			q3 := percentile(0.75)
			p5 := percentile(0.05) // Batasi 5% termurah untuk menyingkirkan aksesoris/pernak-pernik
			iqr := q3 - q1

			lowerBound := q1 - 1.5*iqr
			if lowerBound < p5 {
				lowerBound = p5
			}
			upperBound := q3 + 1.5*iqr

			// Saring hanya data yang berada di dalam rentang wajar (IQR clean data)
			for _, row := range rows {
				if row.PriceShown >= lowerBound && row.PriceShown <= upperBound {
					filteredRows = append(filteredRows, row)
				}
			}
		} else {
			// Jika data di bawah 4 produk, lewati filter IQR
			filteredRows = rows
		}
	} else {
		// Tanpa pembersihan (Raw Data dari Scraper Control)
		filteredRows = rows
	}

	// 3. Generate CSV
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Write CSV Header
	header := []string{
		"product_id",
		"product_name",
		"condition",
		"min_order",
		"price_shown",
		"price_original",
		"total_stock",
		"rating_avg",
		"rating_star_5",
		"rating_star_4",
		"rating_star_3",
		"rating_star_2",
		"rating_star_1",
		"total_rating_count",
		"total_variants",
		"shop_name",
		"shop_reviews",
		"shop_city",
	}
	if err := writer.Write(header); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyusun header CSV: " + err.Error()})
		return
	}

	// Write CSV Records
	for _, row := range filteredRows {
		totalRating := row.RatingStar5 + row.RatingStar4 + row.RatingStar3 + row.RatingStar2 + row.RatingStar1
		record := []string{
			row.ProductID,
			row.ProductName,
			row.Condition,
			strconv.Itoa(row.MinOrder),
			fmt.Sprintf("%.2f", row.PriceShown),
			fmt.Sprintf("%.2f", row.PriceOriginal),
			strconv.Itoa(row.TotalStock),
			fmt.Sprintf("%.2f", row.Rating),
			strconv.Itoa(row.RatingStar5),
			strconv.Itoa(row.RatingStar4),
			strconv.Itoa(row.RatingStar3),
			strconv.Itoa(row.RatingStar2),
			strconv.Itoa(row.RatingStar1),
			strconv.Itoa(totalRating),
			strconv.Itoa(row.TotalVariants),
			row.ShopName,
			strconv.Itoa(row.ShopReviews),
			row.ShopCity,
		}
		if err := writer.Write(record); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyusun data record CSV: " + err.Error()})
			return
		}
	}
	writer.Flush()

	// 4. Set Headers and stream response
	suffix := "raw"
	if isClean {
		suffix = "clean"
	}
	fileName := fmt.Sprintf("dataset_%s_%s.csv", kw.Keyword, suffix)
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	c.Header("Content-Type", "text/csv")
	c.Data(http.StatusOK, "text/csv", buf.Bytes())
}
