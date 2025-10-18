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
		AllowedOrigins: []string{"http://localhost:5173", "http://localhost:*"},
		AllowedMethods: []string{"GET", "POST"},
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			return true
		},
	}))

	router.Route("/api", func(subRouter chi.Router) {
		subRouter.Route("/candles", func(r chi.Router) {
			routes.GetCandleRange(r)
		})
		subRouter.Route("/notepads", func(r chi.Router) {
			routes.CreateOrUpdateNotepad(r)
			routes.SearchNotepads(r)
		})
		subRouter.Route("/labels", func(r chi.Router) {
			routes.GetLabels(r)
		})
		subRouter.Route("/predictions", func(r chi.Router) {
			routes.CreatePrediction(r)
			routes.SearchPredictions(r)
		})
		subRouter.Route("/llm", func(r chi.Router) {
			log.Println("Registering llm route")
			routes.GetLlmResponse(r)
		})
	})

	// Swagger UI will be mounted here once docs are generated
	log.Println("Server starting on :5000")
	chi.Walk(router, func(method string, route string, handler http.Handler, middlewares ...func(http.Handler) http.Handler) error {
		log.Printf("[%s] %s\n", method, route)
		return nil
	})
	http.ListenAndServe(":5000", router)

}
