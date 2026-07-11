package api

import (
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"priceboost-backend/internal/db"
	"priceboost-backend/internal/logger"
)

type OptimizeInput struct {
	KeywordID uint `json:"keyword_id" binding:"required"`
}

// TriggerMLOptimizeHandler runs the python recommender script in a background goroutine
func TriggerMLOptimizeHandler(c *gin.Context) {
	var input OptimizeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Payload tidak valid: " + err.Error()})
		return
	}

	// Verify keyword exists in database
	var kw db.SearchKeyword
	if err := db.DB.First(&kw, input.KeywordID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Keyword ID tidak ditemukan"})
		return
	}

	// Run python optimization task in background
	go func(keywordID uint, keywordName string) {
		logger.Info(fmt.Sprintf("Memulai optimasi ML XGBoost untuk keyword: %s (ID: %d)", keywordName, keywordID), nil)
		
		// Determine the python command dynamically based on OS
		pythonCmd := os.Getenv("PYTHON_CMD")
		if pythonCmd == "" {
			if runtime.GOOS == "windows" {
				pythonCmd = "python"
			} else {
				pythonCmd = "python3"
			}
		}
		
		// Attempt to execute recommend.py script
		cmd := exec.Command(pythonCmd, "ml/recommend.py", "--keyword_id", strconv.Itoa(int(keywordID)))
		output, err := cmd.CombinedOutput()
		
		var rec db.PriceRecommendation
		db.DB.Where("keyword_id = ?", keywordID).First(&rec)
		
		rec.KeywordID = keywordID
		rec.KeywordName = keywordName
		rec.LogOutput = string(output)
		rec.UpdatedAt = time.Now()
		
		if err != nil {
			logger.Error(fmt.Sprintf("Gagal menjalankan script Python ML: %v. Output: %s", err, string(output)), nil)
			rec.LowPrice = 0
			rec.OptimalPrice = 0
			rec.HighPrice = 0
			rec.ConfidenceScore = 0
			db.DB.Save(&rec)
			return
		}
		
		logger.Info(fmt.Sprintf("Sukses menjalankan script Python ML. Output: %s", string(output)), nil)
		db.DB.Model(&db.PriceRecommendation{}).
			Where("keyword_id = ?", keywordID).
			Updates(map[string]interface{}{
				"log_output": rec.LogOutput,
				"updated_at": rec.UpdatedAt,
			})
	}(input.KeywordID, kw.Keyword)

	c.JSON(http.StatusAccepted, gin.H{
		"status":  "success",
		"message": fmt.Sprintf("Optimasi harga AI untuk '%s' telah dimulai di latar belakang.", kw.Keyword),
	})
}

// GetPriceRecommendationsHandler returns all calculated recommendations from DB
func GetPriceRecommendationsHandler(c *gin.Context) {
	var recs []db.PriceRecommendation
	if err := db.DB.Order("updated_at DESC").Find(&recs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data rekomendasi: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   recs,
	})
}

// GetCorrelationMatrixHandler calculates Pearson correlation matrix across selected keywords
func GetCorrelationMatrixHandler(c *gin.Context) {
	keywordIDsParam := c.Query("keyword_ids")
	if keywordIDsParam == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter keyword_ids diperlukan"})
		return
	}

	// Parse keyword IDs
	var keywordIDs []int
	for _, idStr := range strings.Split(keywordIDsParam, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(idStr))
		if err == nil {
			keywordIDs = append(keywordIDs, id)
		}
	}

	if len(keywordIDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Keyword IDs tidak valid"})
		return
	}

	// Struct to read from database query
	type ProductCorrData struct {
		KeywordID       uint    `gorm:"column:keyword_id"`
		KeywordName     string  `gorm:"column:keyword_name"`
		PriceShown      float64 `gorm:"column:price_shown"`
		MinOrder        int     `gorm:"column:min_order"`
		TotalStock      int     `gorm:"column:total_stock"`
		RatingVal       float64 `gorm:"column:rating_val"`
		RatingStar5     int     `gorm:"column:rating_star_5"`
		RatingStar4     int     `gorm:"column:rating_star_4"`
		RatingStar3     int     `gorm:"column:rating_star_3"`
		RatingStar2     int     `gorm:"column:rating_star_2"`
		RatingStar1     int     `gorm:"column:rating_star_1"`
		TotalVariants   int     `gorm:"column:total_variants"`
		ShopReviews     int     `gorm:"column:shop_reviews"`
		HasDetail       bool    `gorm:"column:has_detail"`
	}

	var rawProducts []ProductCorrData
	query := `
		SELECT pk.keyword_id, sk.keyword as keyword_name, 
		       COALESCE(s.price_shown, p.price_shown) as price_shown,
		       p.min_order,
		       s.total_stock,
		       COALESCE(s.rating, p.rating) as rating_val,
		       s.rating_star_5, s.rating_star_4, s.rating_star_3, s.rating_star_2, s.rating_star_1,
		       s.total_variants,
		       COALESCE(sh.total_reviews, 0) as shop_reviews,
		       p.has_detail
		FROM products p
		INNER JOIN product_keywords pk ON p.id = pk.product_id
		LEFT JOIN search_keywords sk ON pk.keyword_id = sk.id
		LEFT JOIN shops sh ON p.shop_id = sh.id
		LEFT JOIN (
			SELECT DISTINCT ON (product_id) *
			FROM product_snapshots
			ORDER BY product_id, scraped_at DESC
		) s ON p.id = s.product_id
		WHERE pk.keyword_id IN (?) AND p.has_detail = true AND COALESCE(s.price_shown, p.price_shown) > 0
	`

	if err := db.DB.Raw(query, keywordIDs).Scan(&rawProducts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data produk: " + err.Error()})
		return
	}

	// 1. Group by KeywordID to compute IQR limits individually (avoid category scale bias)
	keywordPrices := make(map[uint][]float64)
	for _, p := range rawProducts {
		keywordPrices[p.KeywordID] = append(keywordPrices[p.KeywordID], p.PriceShown)
	}

	type IQRBounds struct {
		Lower float64
		Upper float64
	}
	iqrBoundsMap := make(map[uint]IQRBounds)
	for kwID, prices := range keywordPrices {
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
			p5 := percentile(0.05)
			iqr := q3 - q1

			lowerBound := q1 - 1.5*iqr
			if lowerBound < p5 {
				lowerBound = p5
			}
			iqrBoundsMap[kwID] = IQRBounds{
				Lower: lowerBound,
				Upper: q3 + 1.5*iqr,
			}
		}
	}

	// 2. Filter products: Keep clean samples (exclude outliers and stok > 100k)
	var cleanProducts []ProductCorrData
	for _, p := range rawProducts {
		// Outlier check
		isOutlier := false
		if p.TotalStock > 100000 {
			isOutlier = true
		}
		if bounds, exists := iqrBoundsMap[p.KeywordID]; exists {
			if p.PriceShown < bounds.Lower || p.PriceShown > bounds.Upper {
				isOutlier = true
			}
		}
		if !isOutlier {
			cleanProducts = append(cleanProducts, p)
		}
	}

	nClean := len(cleanProducts)
	if nClean < 2 {
		c.JSON(http.StatusOK, gin.H{
			"status":        "success",
			"total_samples": nClean,
			"variables":     []string{"Harga Jual", "Min Order", "Stok", "Rating Produk", "Jml Ulasan", "Jml Varian", "Ulasan Toko"},
			"matrix":        [][]float64{},
			"message":       "Data bersih terlalu sedikit untuk menghitung korelasi (minimal 2 sampel bersih)",
		})
		return
	}

	// 3. Define 6 variables for correlation matrix (excluding ShopReviews due to constant zero value)
	// V0 = PriceShown
	// V1 = MinOrder
	// V2 = TotalStock
	// V3 = RatingVal
	// V4 = TotalRatingCount (Star 1-5 sum)
	// V5 = TotalVariants
	numVars := 6
	varNames := []string{
		"Harga Jual",
		"Min Order",
		"Stok",
		"Rating Produk",
		"Jml Ulasan",
		"Jml Varian",
	}

	// Build rows matrix
	rows := make([][]float64, nClean)
	for i, p := range cleanProducts {
		totalRatingCount := p.RatingStar5 + p.RatingStar4 + p.RatingStar3 + p.RatingStar2 + p.RatingStar1
		rows[i] = []float64{
			p.PriceShown,
			float64(p.MinOrder),
			float64(p.TotalStock),
			p.RatingVal,
			float64(totalRatingCount),
			float64(p.TotalVariants),
		}
	}

	// 4. Calculate Mean for each variable
	means := make([]float64, numVars)
	for j := 0; j < numVars; j++ {
		sum := 0.0
		for i := 0; i < nClean; i++ {
			sum += rows[i][j]
		}
		means[j] = sum / float64(nClean)
	}

	// 5. Calculate Variances (sum of squared deviations from mean)
	variances := make([]float64, numVars)
	for j := 0; j < numVars; j++ {
		sumSqDiff := 0.0
		for i := 0; i < nClean; i++ {
			sumSqDiff += math.Pow(rows[i][j]-means[j], 2)
		}
		variances[j] = sumSqDiff
	}

	// 6. Calculate Pearson Correlation Matrix (numVars x numVars)
	matrix := make([][]float64, numVars)
	for i := 0; i < numVars; i++ {
		matrix[i] = make([]float64, numVars)
	}

	for i := 0; i < numVars; i++ {
		for j := 0; j < numVars; j++ {
			if i == j {
				matrix[i][j] = 1.0
				continue
			}

			// Covariance sum
			sumCov := 0.0
			for k := 0; k < nClean; k++ {
				sumCov += (rows[k][i] - means[i]) * (rows[k][j] - means[j])
			}

			// If variance of any is 0, correlation is 0 (division by zero guard)
			if variances[i] == 0.0 || variances[j] == 0.0 {
				matrix[i][j] = 0.0
			} else {
				r := sumCov / math.Sqrt(variances[i]*variances[j])
				// Guard float precision issues resulting in values slightly out of bounds [-1.0, 1.0]
				if r > 1.0 {
					r = 1.0
				} else if r < -1.0 {
					r = -1.0
				}
				matrix[i][j] = r
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":        "success",
		"total_samples": nClean,
		"variables":     varNames,
		"matrix":        matrix,
	})
}
