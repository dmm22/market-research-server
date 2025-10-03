package routes

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

func CreateNote(r chi.Router) {
	r.Post("/", CreateNoteHandler)
}

func QueryNotes(r chi.Router) {
	r.Get("/", QueryNotesHandler)
}

func CreateNoteHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Creating note")
	var note data.Notes
	err := json.NewDecoder(r.Body).Decode(&note)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid JSON"))
		return
	}

	err = services.CreateNote(note)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error creating note: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(note)
}

func QueryNotesHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	if query == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Missing query parameter"))
		return
	}

	embedding, err := services.CreateEmbedding(query)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error creating embedding: " + err.Error()))
		return
	}

	notes, err := services.QueryNotes(embedding, 10)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error querying notes: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}
