package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Get("/", index)
	router.Get("/about", about)
	log.Println("Сервер запущен на порту 8080")
	http.ListenAndServe(":8080", router)
}
func index(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode("Hello World")
}
func about(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode("about")
}
