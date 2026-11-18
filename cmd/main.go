package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"html/template"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Note struct {
	Title string `json:"title"`
	Color string `json:"color"`
	Body  string `json:"body"`
}

func main() {
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Get("/", index)
	router.Get("/about", about)
	router.Get("/new", addnote)
	router.Post("/new", addNoteSubmit)
	log.Println("Сервер запущен на порту 8080")
	http.ListenAndServe(":8080", router)
}
func index(w http.ResponseWriter, r *http.Request) {
	// json.NewEncoder(w).Encode("Hello World")
	// http.ServeFile(w, r, "../templates/index.html")
	tmpl, err := template.ParseFiles("../templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data := []string{"Яблоко", "Груша", "Мандарин", "Апельсин"}
	tmpl.Execute(w, data)
}
func about(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode("about")
}
func addnote(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("../templates/addnote.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, nil)
}
func addNoteSubmit(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	color := r.FormValue("color")
	body := r.FormValue("body")
	// note := fmt.Sprintf("%s::%s::%s", title, color, body)
	note := Note{
		Title: title,
		Color: color,
		Body:  body,
	}
	data, err := json.MarshalIndent(note, "", "    ")
	err = os.WriteFile("../note.json", []byte(data), 0644)
	if err != nil {
		panic(err)
	}
	fmt.Fprintf(w, "Новая заметка, %s!", title)
}
