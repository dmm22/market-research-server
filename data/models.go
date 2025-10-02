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
	Low       float64   `json:"Low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	CreatedAt time.Time `json:"created_at"`
}

type Predictions struct {
	Prediction             Prediction      `json:"prediction"`
	ID                     uint            `gorm:"primaryKey;column:id" json:"id"`
	PlaintextJustification string          `json:"plaintext_justification"`
	EmbeddedJustification  pgvector.Vector `json:"embedded_justification"`
	CandleIndexStart       int             `json:"candle_index_start"`
	CandleIndexEnd         int             `json:"candle_index_end"`
	PredictionResult       Prediction      `json:"prediction_result"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

type Notes struct {
	ID               uint            `gorm:"primaryKey;column:id" json:"id"`
	PlaintextNote    string          `json:"plaintext_note"`
	EmbeddedNote     pgvector.Vector `json:"embedded_note"`
	CandleIndexStart int             `json:"candle_index_start"`
	CandleIndexEnd   int             `json:"candle_index_end"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}
