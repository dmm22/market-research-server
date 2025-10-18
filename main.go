package main

import (
	"log"
	"net/http"

	// TODO: enable swagger docs after running `swag init` and adding github.com/swaggo/http-swagger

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
			routes.GetCandleRange(r)
		})
		subRouter.Route("/notepads", func(r chi.Router) {
			routes.CreateOrUpdateNotepad(r)
			routes.SearchNotepads(r)
		})
		subRouter.Route("/predictions", func(r chi.Router) {
			routes.CreatePrediction(r)
			routes.SearchPredictions(r)
		})
	})

	// Swagger UI will be mounted here once docs are generated
	log.Println("Server starting on :5000")
	http.ListenAndServe(":5000", router)

}
