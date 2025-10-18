package routes

import (
	"encoding/json"
	"net/http"

	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

type GetCandlesBetweenParams struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

func GetCandleRange(r chi.Router) {
	r.Get("/", GetCandlesBetweenIndexesHandler)
}

func GetCandlesBetweenIndexesHandler(w http.ResponseWriter, r *http.Request) {
	var request GetCandlesBetweenParams
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body"))
		return
	}

	candles, err := services.GetCandleRange(request.Start, request.End)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error getting candles: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(candles)
}
