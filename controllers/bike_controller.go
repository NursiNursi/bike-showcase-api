package controllers

import (
	"net/http"

	"github.com/NursiNursi/bike-showcase-api/config"
	"github.com/NursiNursi/bike-showcase-api/models"
	"github.com/gin-gonic/gin"
)

// Function Handlers
func CreateBike(context *gin.Context) {
	var bike models.Bike
	err := context.ShouldBindJSON(&bike)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse request data",
			"error": err.Error(),
		})

		return
	}

	bike.UserId = 1

	config.DB.Create(&bike)
	context.JSON(http.StatusCreated,
		gin.H{
			"message": "Bike Created",
			"bike": bike,
		})
}

func GetBikes(context *gin.Context) {
	var bikes []models.Bike
	
	config.DB.Find(&bikes)
	context.JSON(http.StatusOK, gin.H{
		"message": "Bikes Retrieved",
		"bikes": bikes,
	})
}