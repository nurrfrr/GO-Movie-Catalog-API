package database

import (
	"katalog-film/models"
)

func MigrateDB() {
	DB.AutoMigrate(&models.Film{})
}
