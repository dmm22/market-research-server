package main

import (
	"github.com/dmm22/market-research-server/data"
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

}
