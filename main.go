package main

import (
	"log"

	"github.com/NursiNursi/bike-showcase-api/config"
	"github.com/NursiNursi/bike-showcase-api/controllers"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
  if err != nil {
    log.Fatal("Error loading .env file")
  }
	
	config.ConnectDB()

	server := gin.Default()

	// Route
	api := server.Group("/api")
	{
		api.POST("/bike", controllers.CreateBike)
		api.GET("/bikes", controllers.GetBikes)
		api.GET("/bike/:id", controllers.GetBikeById)
		api.PUT("/bike/:id", controllers.UpdateBike)
		api.DELETE("/bike/:id", controllers.DeleteBike)
	}

	server.Run(":8080")
}