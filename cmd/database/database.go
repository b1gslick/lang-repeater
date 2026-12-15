package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
	"net"
	"net/url"

	"repeater/cmd/config"
	"repeater/cmd/models"
)

func Init() *gorm.DB {
	get := config.Config
	dsn := url.URL{Scheme: "postgres", Host: net.JoinHostPort(get("POSTGRES_HOST"), get("POSTGRES_PORT")), Path: get("POSTGRES_DATABASE_NAME"), User: url.UserPassword(get("POSTGRES_USER"), get("POSTGRES_PASSWORD"))}
	db, err := gorm.Open(postgres.Open(dsn.String()), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err = db.AutoMigrate(&models.Message{}, &models.Languages{}, &models.Profile{}, &models.Lesson{}); err != nil {
		log.Fatal(err)
	}
	return db
}
