package main

import (
	"html/template"
	"lab-library/config"
	"lab-library/db"
	"lab-library/handlers"
	"lab-library/repos"
	"lab-library/server"
	"lab-library/services"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	templates := template.Must(
		template.ParseGlob("templates/*.html"),
	)

	database, err := db.NewMySQL(cfg.DBDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()
	work_repo := repos.NewWorkRepo(database)
	work_service := services.NewWorkService(work_repo)
	work_handler := handlers.NewWorkHandler(work_service, templates)
	mux := server.NewServer(work_handler, templates)
	log.Fatal(http.ListenAndServe(":8080", mux))
}
