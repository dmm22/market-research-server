package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/dmm22/market-research-server/services"
)

type LlmRequest struct {
	Messages []services.ChatGPTMessage `json:"messages"`
}

func HandleLlmRequest(w http.ResponseWriter, r *http.Request) {
	var req LlmRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	response, err := services.GetChatGptTextResponse("", req.Messages)
	if err != nil {
		log.Printf("Error getting LLM response: %v", err)
		http.Error(w, "Failed to get LLM response", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
