package services

import (
	"fmt"

	"github.com/dmm22/market-research-server/data"
	"github.com/pgvector/pgvector-go"
)

func CreateOrUpdateNotepad(notepad data.Notepads) error {
	embeddedContent, err := CreateEmbedding(notepad.Content)
	if err != nil {
		return fmt.Errorf("error creating embedding: %w", err)
	}

	notepad.EmbeddedContent = embeddedContent

	var existingNotepad data.Notepads
	err = data.DB.Where("label = ?", notepad.Label).First(&existingNotepad).Error
	if err == nil {
		notepad.ID = existingNotepad.ID
		err = data.DB.Save(&notepad).Error
		if err != nil {
			return err
		}
		return nil
	}

	err = data.DB.Create(&notepad).Error
	if err != nil {
		return err
	}
	return nil
}

func SearchNotepads(label string, queryEmbedding pgvector.Vector, limit int) (results []data.Notepads, err error) {
	query := `
		SELECT id,
		       label,
		       content,
		       candle_index_start,
		       candle_index_end,
		       created_at,
		       updated_at,
		       (embedded_content <=> ?) AS score
		FROM notepads
		WHERE label = ?
		ORDER BY embedded_content <=> ? ASC
		LIMIT ?;
	`

	err = data.DB.Raw(query, queryEmbedding, label, queryEmbedding, limit).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("error performing semantic search: %w", err)
	}

	return results, nil
}

func GetAllLabels() ([]string, error) {
	var labels []string
	err := data.DB.Model(&data.Notepads{}).Distinct("label").Pluck("label", &labels).Error
	if err != nil {
		return nil, fmt.Errorf("error getting labels: %w", err)
	}
	return labels, nil
}
