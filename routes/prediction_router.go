package routes

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

type MakePredictionRequest struct {
	Notepad string         `json:"notepad"`
	Candles []data.Candles `json:"candles"`
}

func CreatePrediction(r chi.Router) {
	r.Post("/", CreatePredictionHandler)
}

func QueryPredictions(r chi.Router) {
	r.Get("/", QueryPredictionsHandler)
}

func CreatePredictionHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Creating prediction")
	var prediction data.Predictions
	err := json.NewDecoder(r.Body).Decode(&prediction)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid JSON"))
		return
	}

	err = services.CreatePrediction(prediction)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error creating prediction: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(prediction)
}

func QueryPredictionsHandler(w http.ResponseWriter, r *http.Request) {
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

	predictions, err := services.QueryPredictions(embedding, 10)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error querying predictions: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(predictions)
}
