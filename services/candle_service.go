package services

import (
	"log"

	"github.com/dmm22/market-research-server/data"
)

func GetAllCandles() ([]data.Candles, error) {
	var candles []data.Candles
	err := data.DB.Find(&candles).Error
	if err != nil {
		return nil, err
	}
	return candles, nil
}

func SaveCandles(candles []data.Candles) error {
	if len(candles) == 0 {
		return nil
	}

	result := data.DB.CreateInBatches(candles, 100)
	if result.Error != nil {
		log.Printf("Error saving candles: %v", result.Error)
		return result.Error
	}

	log.Printf("Successfully saved %d candles", len(candles))
	return nil
}

func GetCandleRange(start int, end int) ([]data.Candles, error) {
	var candles []data.Candles
	err := data.DB.Where("id BETWEEN ? AND ?", start, end).Find(&candles).Error
	if err != nil {
		return nil, err
	}
	return candles, nil
}
