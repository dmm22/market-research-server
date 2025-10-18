package routes

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

func CreateOrUpdateNotepad(r chi.Router) {
	r.Post("/", CreateOrUpdateNotepadHandler)
}

func SearchNotepads(r chi.Router) {
	r.Get("/", SearchNotepadsHandler)
}

func GetLabels(r chi.Router) {
	r.Get("/", GetLabelsHandler)
}

func CreateOrUpdateNotepadHandler(w http.ResponseWriter, r *http.Request) {
	var notepad data.Notepads
	err := json.NewDecoder(r.Body).Decode(&notepad)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body"))
		return
	}

	err = services.CreateOrUpdateNotepad(notepad)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error creating/updating notepad: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Notepad created/updated successfully"))
}

func SearchNotepadsHandler(w http.ResponseWriter, r *http.Request) {
	label := r.URL.Query().Get("label")
	query := r.URL.Query().Get("query")
	limitStr := r.URL.Query().Get("limit")

	limit := 10
	if limitStr != "" {
		parsedLimit, err := strconv.Atoi(limitStr)
		if err == nil {
			limit = parsedLimit
		}
	}

	queryEmbedding, err := services.CreateEmbedding(query)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error creating embedding: " + err.Error()))
		return
	}

	notepads, err := services.SearchNotepads(label, queryEmbedding, limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error searching notepads: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notepads)
}

func GetLabelsHandler(w http.ResponseWriter, r *http.Request) {
	labels, err := services.GetAllLabels()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error getting labels: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(labels)
}
