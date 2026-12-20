package controllers

import (
	"net/http"

	"github.com/NursiNursi/bike-showcase-api/config"
	"github.com/NursiNursi/bike-showcase-api/models"
	"github.com/gin-gonic/gin"
)

// func initImageKit() *imagekit.Client {
// 	client := imagekit.NewClient(
// 		option.WithPrivateKey(os.Getenv("IMAGE_KIT_PRIVATE_KEY")),
// 	)

// 	return &client
// }

// Function Handlers
func CreateBike(c *gin.Context) {
	userId, _ := c.Get("userId")

	var bike models.Bike
	err := c.ShouldBindJSON(&bike)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse request data",
			"error": err.Error(),
		})

		return
	}

	bike.UserId = userId.(int)

	config.DB.Create(&bike)
	c.JSON(http.StatusCreated,
		gin.H{
			"message": "Bike Created",
			"bike": bike,
		})
}

func GetBikes(c *gin.Context) {
	var bikes []models.Bike
	
	config.DB.Find(&bikes)
	c.JSON(http.StatusOK, gin.H{
		"message": "Bikes Retrieved",
		"bikes": bikes,
	})
}

func GetBikeById(c *gin.Context) {
	var bike models.Bike
	paramsId := c.Param("id")

	var bikeData = config.DB.First(&bike, paramsId).Error;
	if bikeData != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Bike not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Bike Retrieved",
		"bike": bike,
	})
}

func UpdateBike(c *gin.Context) {
	userId, _ := c.Get("userId")

	var bike models.Bike
	paramsId := c.Param("id")

	var bikeData = config.DB.First(&bike, paramsId).Error;
	if bikeData != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Bike not found",
		})
		return
	}

	if bike.UserId != userId.(int) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to update this bike",
		})
		return
	}

	var input models.Bike
	err := c.ShouldBindJSON(&input)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Could not parse request data",
			"error": err.Error(),
		})

		return
	}

	config.DB.Model(&bike).Updates(input)
	c.JSON(http.StatusOK, gin.H{
		"message": "Bike Updated",
		"bike": bike,
	})
}

func DeleteBike(c *gin.Context) {
	userId, _ := c.Get("userId")

	var bike models.Bike
	paramsId := c.Param("id")

	var bikeData = config.DB.First(&bike, paramsId).Error;
	if bikeData != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Bike not found",
		})
		return
	}

	if bike.UserId != userId.(int) {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not authorized to delete this bike",
		})
		return
	}

	config.DB.Unscoped().Delete(&bike)
	c.JSON(http.StatusOK, gin.H{
		"message": "Bike Deleted",
	})
}