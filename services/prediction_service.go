package services

import (
	"fmt"

	"github.com/dmm22/market-research-server/data"
	"github.com/pgvector/pgvector-go"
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
