package services

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/pgvector/pgvector-go"
)

func CreateEmbedding(text string) (pgvector.Vector, error) {
	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	apiKey := os.Getenv("OPENAI_API_KEY")

	payloadMap := map[string]interface{}{
		"input": text,
		"model": "text-embedding-3-large",
	}

	payloadBytes, err := json.Marshal(payloadMap)
	if err != nil {
		return pgvector.Vector{}, err
	}

	config := HttpRequestParams{
		BaseUrl: "https://api.openai.com/v1/embeddings",
		Method:  "POST",
		Headers: map[string]string{
			"Authorization": fmt.Sprintf("Bearer %s", apiKey),
			"Content-Type":  "application/json",
		},
		Body: string(payloadBytes),
	}

	response, err := HttpRequest(config)
	if err != nil {
		return pgvector.Vector{}, err
	}

	var parsed struct {
		Data []struct {
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response, &parsed); err != nil {
		return pgvector.Vector{}, err
	}

	if len(parsed.Data) == 0 {
		return pgvector.Vector{}, fmt.Errorf("no embedding returned")
	}

	embedding64 := parsed.Data[0].Embedding
	embedding32 := make([]float32, len(embedding64))
	for i, float64Value := range embedding64 {
		embedding32[i] = float32(float64Value)
	}

	return pgvector.NewVector(embedding32), nil
}
