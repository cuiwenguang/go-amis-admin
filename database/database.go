package database

import (
	"fmt"
	"log"

	"github.com/cuiwenguang/go-amis-admin/config"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() error {
	var err error
	
	if config.AppConfig.Database.Type == "sqlite" {
		DB, err = gorm.Open(sqlite.Open(config.AppConfig.Database.Path), &gorm.Config{})
		if err != nil {
			return fmt.Errorf("failed to connect database: %v", err)
		}
		log.Println("Connected to SQLite database successfully")
	} else {
		return fmt.Errorf("unsupported database type: %s", config.AppConfig.Database.Type)
	}

	return nil
}

func AutoMigrate(models ...interface{}) error {
	if DB == nil {
		return fmt.Errorf("database not initialized")
	}
	
	err := DB.AutoMigrate(models...)
	if err != nil {
		return fmt.Errorf("failed to migrate database: %v", err)
	}
	
	log.Println("Database migration completed")
	return nil
}
