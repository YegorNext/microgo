package controllers

import (
	"net/http"
	"time"

	"project/config"
	"project/models"

	"github.com/gin-gonic/gin"
)

func GetActionResourceMetrics(c *gin.Context) {
	start := time.Now()

	var metrics []models.ActionResourceMetric

	result := config.DB.Find(&metrics)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	time.Sleep(3 * time.Millisecond)  // Штучна затримка на 50 мс


	elapsedMs := time.Since(start).Milliseconds()

	c.JSON(http.StatusOK, gin.H{
		"execution_time_ms": elapsedMs,
	})
}
