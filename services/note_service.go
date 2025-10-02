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
	return nil, nil
}
