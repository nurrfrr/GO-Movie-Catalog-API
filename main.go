package main

import (
	"fmt"
	"net/http"

	"katalog-film/config"
	"katalog-film/database"
	"katalog-film/router"
)

func main() {
	config.LoadEnv()
	database.ConnectDB()
	database.MigrateDB()

	r := router.NewRouter()

	fmt.Println("Server berjalan di http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
