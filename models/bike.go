package models

import "gorm.io/gorm"

type Bike struct {
	gorm.Model
	ModelName            string   `json:"modelName" gorm:"type:varchar(100);not null"`
	Type             []string `json:"type" gorm:"serializer:json"`
	Spec             BikeSpec `json:"spec" gorm:"embedded"`
	TransmissionType string   `json:"transmissionType" gorm:"type:varchar(50);not null"`
	Keyless          bool     `json:"keyless" gorm:"not null"`
	Price            int64    `json:"price" gorm:"not null"`
	Image            string   `json:"image" gorm:"type:varchar(255)"`
	ImageId		 string    `json:"imageId"`
	ColorVariant     []string `json:"colorVariant" gorm:"serializer:json"`
	UserId	int	`json:"userId"`
	User        User      `json:"-" gorm:"foreignKey:UserId"`
}

type BikeSpec struct {
	EngineType    string `json:"engineType" gorm:"type:text"`
	Displacement  string `json:"displacement" gorm:"type:varchar(50)"`
	MaxPower      string `json:"maxPower" gorm:"type:varchar(100)"`
	MaxTorque     string `json:"maxTorque" gorm:"type:varchar(100)"`
	BrakingSystem string `json:"brakingSystem" gorm:"type:varchar(150)"`
}