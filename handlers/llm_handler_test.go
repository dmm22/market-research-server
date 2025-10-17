package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dmm22/market-research-server/services"
)

func TestHandleLlmRequest(t *testing.T) {
	reqBody := LlmRequest{
		Messages: []services.ChatGPTMessage{
			{
				Role:    services.ChatGPTMessageRoleSystem,
				Content: "You are a helpful assistant",
			},
			{
				Role:    services.ChatGPTMessageRoleUser,
				Content: "Say hello",
			},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		t.Fatalf("Failed to marshal request body: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/llm", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	HandleLlmRequest(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code 200, got %d", w.Code)
	}

	var response string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Expected string response, got error: %v", err)
	}

	if response == "" {
		t.Fatal("Expected non-empty string response")
	}
}
