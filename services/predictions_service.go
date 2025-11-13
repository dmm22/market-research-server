package services

import (
	"fmt"

	"github.com/dmm22/market-research-server/data"
	"github.com/pgvector/pgvector-go"
	"gorm.io/gorm"
)

func CreatePrediction(prediction data.Predictions) (data.PredictionResult, error) {
	embeddedJustification, err := CreateEmbedding(prediction.Justification)
	if err != nil {
		return "", fmt.Errorf("error creating embedding: %w", err)
	}

	prediction.EmbeddedJustification = embeddedJustification

	result, err := CalculatePredictionResult(prediction.Prediction, prediction.CandleIndexEnd)
	if err != nil {
		return "", fmt.Errorf("error calculating prediction result: %w", err)
	}
	prediction.PredictionResult = result

	err = data.DB.Create(&prediction).Error
	if err != nil {
		return "", err
	}
	return result, nil
}

func CalculatePredictionResult(prediction data.Prediction, candleIndexEnd int) (data.PredictionResult, error) {
	if candleIndexEnd < 2 {
		return "", nil
	}

	var targetCandle data.Candles
	err := data.DB.Where("id = ?", candleIndexEnd).First(&targetCandle).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil
		}
		return "", fmt.Errorf("error fetching target candle: %w", err)
	}

	var referenceCandle data.Candles
	err = data.DB.Where("id = ?", candleIndexEnd-1).First(&referenceCandle).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil
		}
		return "", fmt.Errorf("error fetching reference candle: %w", err)
	}

	var actualMovement data.Prediction
	if targetCandle.Close > referenceCandle.Close {
		actualMovement = data.Up
	} else if targetCandle.Close < referenceCandle.Close {
		actualMovement = data.Down
	} else {
		return data.Incorrect, nil
	}

	if actualMovement == prediction {
		return data.Correct, nil
	}
	return data.Incorrect, nil
}

func QueryPredictions(openaiEmbedding pgvector.Vector, limit int) (results []data.Predictions, err error) {
	query := `
		SELECT id,
		       justification,
		       candle_index_start,
		       candle_index_end,
		       prediction_result,
		       created_at,
		       updated_at,
		       (embedded_justification <=> ?) AS score
		FROM predictions
		ORDER BY embedded_justification <=> ? ASC
		LIMIT ?;
	`

	err = data.DB.Raw(query, openaiEmbedding, openaiEmbedding, limit).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("error performing semantic search: %w", err)
	}

	return results, nil
}
