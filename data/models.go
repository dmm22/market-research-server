package data

import (
	"time"

	"github.com/pgvector/pgvector-go"
)

type Prediction string

const (
	Up   Prediction = "up"
	Down Prediction = "down"
)

type Candles struct {
	Id        uint      `gorm:"primaryKey;column:id" json:"id"`
	Timestamp string    `json:"timestamp"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	CreatedAt time.Time `json:"created_at"`
}

type Predictions struct {
	Prediction            Prediction      `json:"prediction"`
	ID                    uint            `gorm:"primaryKey;column:id" json:"id"`
	Justification         string          `json:"justification"`
	EmbeddedJustification pgvector.Vector `gorm:"type:vector(3072);column:embedded_justification" json:"-"`
	CandleIndexStart      int             `json:"candle_index_start"`
	CandleIndexEnd        int             `json:"candle_index_end"`
	PredictionResult      Prediction      `json:"prediction_result"`
	Confidence            float64         `gorm:"check:confidence >= 0 AND confidence <= 10" json:"confidence"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
}

type Notes struct {
	ID               uint            `gorm:"primaryKey;column:id" json:"id"`
	Note             string          `json:"note"`
	EmbeddedNote     pgvector.Vector `gorm:"type:vector(3072);column:embedded_note" json:"-"`
	CandleIndexStart int             `json:"candle_index_start"`
	CandleIndexEnd   int             `json:"candle_index_end"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// we let the llm create categories. we include all categories when we inject it into the main promp so the llm knows what tools it can use
type Memory struct {
	ID           uint   `gorm:"primaryKey;column:id" json:"id"`
	OriginalNote string `json:"original_note"`
	UpdatedNote  string `json:"updated_note"`
	LlmLabel     string `json:"llm_label"`
}
