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
	"os"
	"time"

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
	Prediction          string       `json:"prediction"`
	Justification       string       `json:"justification"`
	UpdatedNotes        string       `json:"updated_notes"`
	Confidence          float64      `json:"confidence"`
	PredictionResult    string       `json:"prediction_result"`
	NextCandleDirection string       `json:"next_candle_direction"`
	NextCandle          data.Candles `json:"next_candle"`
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
	nextCandles, err := services.GetCandleRange(req.EndIndex+2, req.EndIndex+2)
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

	// Log candle data to file
	lastCandleBytes, err := json.MarshalIndent(lastCandleInCurrentIteration, "", "  ")
	if err != nil {
		fmt.Printf("Error marshalling last candle: %v\n", err)
	} else {
		firstCandleBytes, err := json.MarshalIndent(firstCandleInNextIteration, "", "  ")
		if err != nil {
			fmt.Printf("Error marshalling first candle: %v\n", err)
		} else {
			appendToLogFile("prediction_request", string(lastCandleBytes), string(firstCandleBytes))
		}
	}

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
		NextCandle:          firstCandleInNextIteration,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func appendToLogFile(label, lastCandle, firstCandle string) {
	file, err := os.OpenFile("prediction_candles.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Printf("Error opening log file: %v\n", err)
		return
	}
	defer file.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logEntry := fmt.Sprintf("\n[%s] === %s ===\nLast Candle:\n%s\n\nNext Candle:\n%s\n", timestamp, label, lastCandle, firstCandle)
	_, err = file.WriteString(logEntry)
	if err != nil {
		fmt.Printf("Error writing to log file: %v\n", err)
	}
}
