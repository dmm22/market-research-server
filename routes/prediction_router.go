package routes

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

func CreatePrediction(r chi.Router) {
	r.Post("/", CreatePredictionHandler)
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
