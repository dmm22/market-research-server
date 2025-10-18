package routes

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

func CreatePrediction(r chi.Router) {
	r.Post("/", CreatePredictionHandler)
}

func SearchPredictions(r chi.Router) {
	r.Get("/", SearchPredictionsHandler)
}

func CreatePredictionHandler(w http.ResponseWriter, r *http.Request) {
	var prediction data.Predictions
	err := json.NewDecoder(r.Body).Decode(&prediction)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body"))
		return
	}

	err = services.CreatePrediction(prediction)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error creating prediction: " + err.Error()))
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Prediction created successfully"))
}

func SearchPredictionsHandler(w http.ResponseWriter, r *http.Request) {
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

	predictions, err := services.QueryPredictions(queryEmbedding, limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error searching predictions: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(predictions)
}
