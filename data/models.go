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

type PredictionResult string

const (
	Correct   Prediction = "correct"
	Incorrect Prediction = "incorrect"
)

type Candles struct {
	Id        uint      `gorm:"primaryKey;column:id" json:"id"`
	Timestamp string    `json:"timestamp"`
	Open      float64   `json:"open"`
	High      float64   `json:"high"`
	Low       float64   `json:"low"`
	Close     float64   `json:"close"`
	Volume    int64     `json:"volume"`
	CreatedAt time.Time `json:"-"`
}

type Predictions struct {
	Prediction            Prediction       `json:"prediction"`
	ID                    uint             `json:"-"`
	Justification         string           `json:"justification"`
	EmbeddedJustification pgvector.Vector  `json:"-"`
	CandleIndexStart      int              `json:"-"`
	CandleIndexEnd        int              `json:"-"`
	PredictionResult      PredictionResult `json:"prediction_result"`
	Confidence            float64          `gorm:"check:confidence >= 0 AND confidence <= 10" json:"confidence"`
	CreatedAt             time.Time        `json:"-"`
	UpdatedAt             time.Time        `json:"-"`
}

type Notepads struct {
	ID               uint            `gorm:"primaryKey;column:id" json:"id"`
	Label            string          `json:"label"`
	Content          string          `json:"content"`
	EmbeddedContent  pgvector.Vector `json:"-"`
	CandleIndexStart int             `json:"-"`
	CandleIndexEnd   int             `json:"-"`
	CreatedAt        time.Time       `json:"-"`
	UpdatedAt        time.Time       `json:"-"`
}
