package handlers

import (
	"html/template"
	"lab-library/services"
	"net/http"
)

type WorkHandler struct {
	service   *services.WorkService
	templates *template.Template
}

func NewWorkHandler(service *services.WorkService, templates *template.Template) *WorkHandler {
	return &WorkHandler{
		service: service, templates: templates,
	}
}

func (h *WorkHandler) Index(w http.ResponseWriter, r *http.Request) {
	works, err := h.service.GetAll()
	if err != nil {
		http.Error(w, "Ошибка получения работ", http.StatusInternalServerError)
		return
	}
	err = h.templates.ExecuteTemplate(w, "works.html", works)
	if err != nil {
		http.Error(w, "Ошибка отображения страницы", http.StatusInternalServerError)
		return
	}
}
