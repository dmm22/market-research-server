package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func CreateOrUpdateNotepad(r chi.Router) {
	r.Post("/", CreateOrUpdateNotepadHandler)
}

func SearchNotepads(r chi.Router) {
	r.Get("/", SearchNotepadsHandler)
}

func CreateOrUpdateNotepadHandler(w http.ResponseWriter, r *http.Request) {}

func SearchNotepadsHandler(w http.ResponseWriter, r *http.Request) {}
