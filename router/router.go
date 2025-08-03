package router

import (
	"katalog-film/controllers"

	"github.com/gorilla/mux"
)

func NewRouter() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/film", controllers.GetAllFilms).Methods("GET")
	r.HandleFunc("/film", controllers.CreateFilm).Methods("POST")
	r.HandleFunc("/film/{id}", controllers.UpdateFilm).Methods("PUT")
	r.HandleFunc("/film/{id}", controllers.DeleteFilm).Methods("DELETE")

	return r
}
