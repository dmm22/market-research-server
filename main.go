package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/routes"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

func main() {
	data.InitDB()

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"*"},
		AllowedHeaders: []string{"*"},
	}))

	router.Route("/api", func(subRouter chi.Router) {
		subRouter.Route("/candles", func(r chi.Router) {
			routes.GetAllCandles(r)
			routes.GetCandleRange(r)
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	fmt.Println("Server starting on localhost:" + port)
	http.ListenAndServe(":"+port, router)
}
