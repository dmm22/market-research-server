package services

import (
	"fmt"

	"github.com/dmm22/market-research-server/data"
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

func SearchNotes(query string) (notes []data.Notes, err error) {
	embeddedQuery, err := CreateEmbedding(query)
	if err != nil {
		return nil, fmt.Errorf("error creating embedding: %w", err)
	}

	err = data.DB.Raw(
		`SELECT id, plaintext_note, embedded_note AS embedding,
		        start, "end", (embedded_note <=> ?) AS score
		   FROM notes
		ORDER BY embedded_note <=> ? ASC
		   LIMIT 10`,
		embeddedQuery, embeddedQuery,
	).Scan(&notes).Error

	if err != nil {
		return nil, fmt.Errorf("error performing semantic search: %w", err)
	}

	return
}
