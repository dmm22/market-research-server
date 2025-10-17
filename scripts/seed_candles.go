package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/dmm22/market-research-server/data"
)

func main() {
	data.InitDB()

	fileContent, err := os.ReadFile("data/candles.json")
	if err != nil {
		log.Fatal("Failed to read candles.json:", err)
	}

	var candles []data.Candles
	err = json.Unmarshal(fileContent, &candles)
	if err != nil {
		log.Fatal("Failed to parse candles.json:", err)
	}

	result := data.DB.Create(&candles)
	if result.Error != nil {
		log.Fatal("Failed to insert candles:", result.Error)
	}

	log.Printf("Successfully seeded %d candles\n", result.RowsAffected)
}
