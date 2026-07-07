package api

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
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
