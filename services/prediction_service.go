package services

import (
	"fmt"

	"github.com/dmm22/market-research-server/data"
)

func CreatePrediction(prediction data.Predictions) error {
	embeddedJustification, err := CreateEmbedding(prediction.PlaintextJustification)
	if err != nil {
		return fmt.Errorf("error creating embedding: %w", err)
	}

	fmt.Println("embeddedJustification", embeddedJustification)

	prediction.EmbeddedJustification = embeddedJustification
	err = data.DB.Create(&prediction).Error
	if err != nil {
		return err
	}
	return nil
}

func SearchPredictions(query string) (predictions []data.Predictions, err error) {
	return nil, nil
}
