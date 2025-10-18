package routes

import (
	"encoding/json"
	"net/http"

	"github.com/dmm22/market-research-server/services"
	"github.com/go-chi/chi/v5"
)

type AgentRequest struct {
	Messages []services.ChatGPTMessage `json:"messages"`
}

func GetLlmResponse(r chi.Router) {
	r.Post("/", GetLlmResponseHandler)
}

func GetLlmResponseHandler(w http.ResponseWriter, r *http.Request) {
	var request AgentRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Invalid request body"))
		return
	}

	response, err := services.GetChatGptTextResponse(request.Messages)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error getting agent response: " + err.Error()))
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(response))
}
