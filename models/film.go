package models

import "gorm.io/gorm"

type Film struct {
	gorm.Model
	Judul     string `json:"judul"`
	Sutradara string `json:"sutradara"`
	Tahun     int    `json:"tahun"`
}
