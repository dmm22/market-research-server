package main

import (
	"log"
	"net/http"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/routes"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func main() {
	data.InitDB()

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173"},
		AllowedMethods: []string{"GET", "POST"},
	}))

	router.Route("/api", func(subRouter chi.Router) {
		subRouter.Route("/candles", func(r chi.Router) {
			routes.GetAllCandles(r)
			routes.GetCandleRange(r)
		})
		subRouter.Route("/iteration", func(r chi.Router) {
			routes.ProcessIteration(r)
		})
		subRouter.Route("/notes", func(r chi.Router) {
			routes.CreateNote(r)
			routes.QueryNotes(r)
		})
		subRouter.Route("/prediction", func(r chi.Router) {
			routes.MakePrediction(r)
		})
		subRouter.Route("/predictions", func(r chi.Router) {
			routes.CreatePrediction(r)
			routes.QueryPredictions(r)
		})
	})

	log.Println("Server starting on localhost:5000")
	log.Fatal(http.ListenAndServe(":5000", router))
}
