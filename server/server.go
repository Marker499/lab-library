package server

import (
	"html/template"
	"lab-library/handlers"
	"net/http"
)

func NewServer(
	workHandler *handlers.WorkHandler,
	templates *template.Template,
) *http.ServeMux {

	mux := http.NewServeMux()

	mux.HandleFunc("GET /works", workHandler.Index)

	return mux
}
