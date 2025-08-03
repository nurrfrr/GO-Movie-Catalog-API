package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"katalog-film/database"
	"katalog-film/models"

	"github.com/gorilla/mux"
)

func GetAllFilms(w http.ResponseWriter, r *http.Request) {
	var films []models.Film
	database.DB.Find(&films)
	json.NewEncoder(w).Encode(films)
}

func CreateFilm(w http.ResponseWriter, r *http.Request) {
	var film models.Film
	json.NewDecoder(r.Body).Decode(&film)
	database.DB.Create(&film)
	json.NewEncoder(w).Encode(film)
}

func UpdateFilm(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var film models.Film
	database.DB.First(&film, id)
	json.NewDecoder(r.Body).Decode(&film)
	database.DB.Save(&film)
	json.NewEncoder(w).Encode(film)
}

func DeleteFilm(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(mux.Vars(r)["id"])
	var film models.Film
	database.DB.Delete(&film, id)
	w.Write([]byte("Film berhasil dihapus"))
}
