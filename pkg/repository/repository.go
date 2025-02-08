package repository

import (
	"repeater/cmd/database"

	"gorm.io/gorm"
)

var DB *gorm.DB = database.Init()
