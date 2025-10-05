package routes

// 1. on click, send this to the server
// POST /prediction
// {
// 	"notepad": string, // stored in local storage
// 	"startIndex": number,
// 	"endIndex": number,
// 	"candles": Candle[]
// }

// 2. create prompt
// 3. get prediction
// 4. get the result of that prediction (if next candle close > last candle in the candles array close, "up". otherwise "down"
// 5. save the row
// 6. return to the client

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/services"
	"github.com/dmm22/market-research-server/utils"
	"github.com/go-chi/chi/v5"
)

type MakePredictionRequest struct {
	Notepad    string         `json:"notepad"`
	Candles    []data.Candles `json:"candles"`
	StartIndex int            `json:"start_index"`
	EndIndex   int            `json:"end_index"`
}

type MakePredictionLLMResponse struct {
	Prediction    string  `json:"prediction"`
	Justification string  `json:"justification"`
	UpdatedNotes  string  `json:"updated_notes"`
	Confidence    float64 `json:"confidence"`
}

type MakePredictionResponse struct {
	Prediction          string  `json:"prediction"`
	Justification       string  `json:"justification"`
	UpdatedNotes        string  `json:"updated_notes"`
	Confidence          float64 `json:"confidence"`
	PredictionResult    string  `json:"prediction_result"`
	NextCandleDirection string  `json:"next_candle_direction"`
}

func MakePrediction(r chi.Router) {
	r.Post("/", MakePredictionHandler)
}

func MakePredictionHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Creating prediction")
	var req MakePredictionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	fmt.Printf("Received request - StartIndex: %d, EndIndex: %d, Candles count: %d\n", req.StartIndex, req.EndIndex, len(req.Candles))
	if len(req.Candles) > 0 {
		fmt.Printf("First candle ID: %d, Last candle ID: %d\n", req.Candles[0].Id, req.Candles[len(req.Candles)-1].Id)
	}

	prompt := utils.BuildPredictionUserMessage(req.Candles, req.Notepad)
	userMessage := []services.ChatGPTMessage{
		{
			Role:    services.ChatGPTMessageRoleUser,
			Content: prompt,
		},
	}

	chatGPTResponse, err := services.GetChatGptTextResponse("", userMessage)
	if err != nil {
		http.Error(w, "Error processing prediction", http.StatusInternalServerError)
		return
	}

	parsedChatGPTResponse := MakePredictionLLMResponse{}
	err = json.Unmarshal([]byte(chatGPTResponse), &parsedChatGPTResponse)
	if err != nil {
		http.Error(w, "Error parsing chatGPT response", http.StatusInternalServerError)
		return
	}

	// Get the next candle after the end index
	nextCandles, err := services.GetCandleRange(req.EndIndex+1, req.EndIndex+1)
	if err != nil {
		http.Error(w, "Error fetching next candle", http.StatusInternalServerError)
		return
	}

	if len(nextCandles) == 0 {
		http.Error(w, "No next candle found", http.StatusBadRequest)
		return
	}

	lastCandleInCurrentIteration := req.Candles[len(req.Candles)-1]
	firstCandleInNextIteration := nextCandles[0]

	predictionResult := "down"
	if firstCandleInNextIteration.Close > lastCandleInCurrentIteration.Close {
		predictionResult = "up"
	}

	llmPredictionOutcome := "incorrect"
	if parsedChatGPTResponse.Prediction == predictionResult {
		llmPredictionOutcome = "correct"
	}

	response := MakePredictionResponse{
		Prediction:          parsedChatGPTResponse.Prediction,
		Justification:       parsedChatGPTResponse.Justification,
		UpdatedNotes:        parsedChatGPTResponse.UpdatedNotes,
		Confidence:          parsedChatGPTResponse.Confidence,
		PredictionResult:    llmPredictionOutcome,
		NextCandleDirection: predictionResult,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
