package routes

import (
	"log"

	"project/config"
	"project/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	if err := config.InitDB(); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.GET("/metrics", controllers.GetActionResourceMetrics)

	return r
}
