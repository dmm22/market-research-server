package routes

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

func GetAllCandles(r chi.Router) {
	r.Get("/", GetAllCandlesHandler)
}

func GetCandleRange(r chi.Router) {
	r.Get("/range", GetCandlesBetweenIndexesHandler)
}

func GetAllCandlesHandler(w http.ResponseWriter, r *http.Request) {
	candles, err := services.GetAllCandles()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error getting candles: " + err.Error()))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(candles)
}

func GetCandlesBetweenIndexesHandler(w http.ResponseWriter, r *http.Request) {
	startStr := r.URL.Query().Get("start")
	endStr := r.URL.Query().Get("end")

	if startStr == "" || endStr == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Missing start or end parameter"))
		return
	}

	start, err := strconv.Atoi(startStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid start parameter"))
		return
	}

	end, err := strconv.Atoi(endStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid end parameter"))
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
