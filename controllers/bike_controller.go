package controllers

import (
	"context"
	"net/http"
	"os"
	"strconv"

	"github.com/NursiNursi/bike-showcase-api/config"
	"github.com/NursiNursi/bike-showcase-api/models"
	"github.com/gin-gonic/gin"
	"github.com/imagekit-developer/imagekit-go/v2"
	"github.com/imagekit-developer/imagekit-go/v2/option"
)

func initImageKit() *imagekit.Client {
	client := imagekit.NewClient(
		option.WithPrivateKey(os.Getenv("IMAGE_KIT_PRIVATE_KEY")),
	)

	return &client
}

// Function Handlers
func CreateBike(c *gin.Context) {
	userId, _ := c.Get("userId")

	// Accept form data file
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Could not read image file",
		})
		return
	}
	defer file.Close()

	// 1. Upload image to ImageKit
	fileName := header.Filename
	ik := initImageKit()
	uploadRes, errUpload := ik.Files.Upload(context.Background(), imagekit.FileUploadParams{
		File: 	 file,
		FileName: fileName,
	})

	if errUpload != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not upload image to ImageKit",
			"error": errUpload.Error(),
		})
		return
	}

	keyless, err := strconv.ParseBool(c.PostForm("keyless"))
	if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
					"message": "Invalid keyless value",
			})
			return
	}

	price, err := strconv.ParseInt(c.PostForm("price"), 10, 64)
	if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
					"message": "Invalid price value",
			})
			return
	}

	// 2. Save bike data to database
	bike := models.Bike{
		ModelName:            c.PostForm("modelName"),
		Type:             c.PostFormArray("type"),
		Spec:             models.BikeSpec{
			EngineType:    c.PostForm("engineType"),
			Displacement:  c.PostForm("displacement"),
			MaxPower:      c.PostForm("maxPower"),
			MaxTorque:     c.PostForm("maxTorque"),
			BrakingSystem: c.PostForm("brakingSystem"),
		},
		TransmissionType: c.PostForm("transmissionType"),
		Keyless:          keyless,
		Price:            price,
		Image:            uploadRes.URL,
		ImageId:          uploadRes.FileID,
		ColorVariant:     c.PostFormArray("colorVariant"),
		UserId: userId.(int),
	}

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

	file, header, err := c.Request.FormFile("image")
	if err == nil {
		defer file.Close()

		ik := initImageKit()

		// Upload new image to ImageKit
		fileName := header.Filename

		uploadRes, errUpload := ik.Files.Upload(context.Background(), imagekit.FileUploadParams{
		File: 	 file,
		FileName: fileName,
	})

	if errUpload == nil {
		// Delete old image from ImageKit
		if bike.ImageId != "" {
			ik.Files.Delete(context.Background(), bike.ImageId)
		}

		// Upload new image and update bike
		bike.Image = uploadRes.URL
		bike.ImageId = uploadRes.FileID
	}
	}

	if modelName := c.PostForm("modelName"); modelName != "" {
			bike.ModelName = modelName
	}

	if bikeType := c.PostFormArray("type"); len(bikeType) > 0 {
			bike.Type = bikeType
	}

	if transmissionType := c.PostForm("transmissionType"); transmissionType != "" {
			bike.TransmissionType = transmissionType
	}

	if keyless := c.PostForm("keyless"); keyless != "" {
			value, err := strconv.ParseBool(keyless)
			if err == nil {
					bike.Keyless = value
			}
	}

	if price := c.PostForm("price"); price != "" {
			value, err := strconv.ParseInt(price, 10, 64)
			if err == nil {
					bike.Price = value
			}
	}

	if engineType := c.PostForm("engineType"); engineType != "" {
			bike.Spec.EngineType = engineType
	}

	if displacement := c.PostForm("displacement"); displacement != "" {
			bike.Spec.Displacement = displacement
	}

	if maxPower := c.PostForm("maxPower"); maxPower != "" {
			bike.Spec.MaxPower = maxPower
	}

	if maxTorque := c.PostForm("maxTorque"); maxTorque != "" {
			bike.Spec.MaxTorque = maxTorque
	}

	if brakingSystem := c.PostForm("brakingSystem"); brakingSystem != "" {
			bike.Spec.BrakingSystem = brakingSystem
	}

	if colorVariant := c.PostFormArray("colorVariant"); len(colorVariant) > 0 {
			bike.ColorVariant = colorVariant
	}

	config.DB.Save(&bike)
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

	if bike.ImageId != "" {
		ik := initImageKit()
		ik.Files.Delete(context.Background(), bike.ImageId)
	}

	config.DB.Unscoped().Delete(&bike)
	c.JSON(http.StatusOK, gin.H{
		"message": "Bike Deleted",
	})
}