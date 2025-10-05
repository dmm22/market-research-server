package routes

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dmm22/market-research-server/data"
	"github.com/dmm22/market-research-server/services"
	"github.com/dmm22/market-research-server/utils"
	"github.com/go-chi/chi/v5"
)

type ProcessIterationRequest struct {
	Notepad string         `json:"notepad"`
	Candles []data.Candles `json:"candles"`
}

type ProcessIterationResponse struct {
	Notes string `json:"notes"`
}

func ProcessIteration(r chi.Router) {
	r.Post("/", ProcessIterationHandler)
}

func ProcessIterationHandler(w http.ResponseWriter, r *http.Request) {
	var req ProcessIterationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	messages := []services.ChatGPTMessage{
		{
			Role:    services.ChatGPTMessageRoleUser,
			Content: utils.BuildIterationUserMessage(req.Candles, req.Notepad),
		},
	}

	chatGPTResponse, err := services.GetChatGptTextResponse(utils.ProcessIterationSystemPrompt, messages)
	if err != nil {
		http.Error(w, "Error processing iteration", http.StatusInternalServerError)
		return
	}

	fmt.Println("chatGPTResponse", chatGPTResponse)

	response := ProcessIterationResponse{
		Notes: chatGPTResponse,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
