package services

import (
	"fmt"

	"github.com/dmm22/market-research-server/data"
	"github.com/pgvector/pgvector-go"
)

func CreateNote(note data.Notes) error {
	embeddedNote, err := CreateEmbedding(note.PlaintextNote)
	if err != nil {
		return fmt.Errorf("error creating embedding: %w", err)
	}

	fmt.Println("embeddedNote", embeddedNote)

	note.EmbeddedNote = embeddedNote
	err = data.DB.Create(&note).Error
	if err != nil {
		return err
	}
	return nil
}

func QueryNotes(openaiEmbedding pgvector.Vector, limit int) (results []data.Notes, err error) {
	query := `
		SELECT id,
		       plaintext_note,
		       candle_index_start,
		       candle_index_end,
		       created_at,
		       updated_at,
		       (embedded_note <=> ?) AS score
		FROM notes
		ORDER BY embedded_note <=> ? ASC
		LIMIT ?;
	`

	err = data.DB.Raw(query, openaiEmbedding, openaiEmbedding, limit).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("error performing semantic search: %w", err)
	}

	return results, nil
}
