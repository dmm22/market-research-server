package routes

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

func GetCandleRange(r chi.Router) {
	r.Get("/", GetCandlesBetweenIndexesHandler)
}

func GetCandlesBetweenIndexesHandler(w http.ResponseWriter, r *http.Request) {
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")

	start, err := strconv.Atoi(startStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body"))
		return
	}

	end, err := strconv.Atoi(endStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body"))
		return
	}

	candles, err := services.GetCandleRange(start, end)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error getting candles: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(candles)
}
