package main

import (
	"log"

	"github.com/NursiNursi/bike-showcase-api/config"
	"github.com/NursiNursi/bike-showcase-api/controllers"
	"github.com/NursiNursi/bike-showcase-api/middlewares"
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
		api.POST("/auth/register", controllers.RegisterUser)
		api.POST("/auth/login", controllers.LoginUser)
		
		protected := api.Group("/")
		protected.Use(middlewares.RequireAuth())
		{
			protected.GET("/auth/me", controllers.GetCurrentUser)
			protected.POST("/bike", controllers.CreateBike)
			protected.GET("/bikes", controllers.GetBikes)
			protected.GET("/bike/:id", controllers.GetBikeById)
			protected.PUT("/bike/:id", controllers.UpdateBike)
			protected.DELETE("/bike/:id", controllers.DeleteBike)
		}
	}

	server.Run(":8080")
}