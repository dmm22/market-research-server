package services

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/dmm22/market-research-server/utils"
	"github.com/joho/godotenv"
)

type ChatGPTMessageRole string

const (
	ChatGPTMessageRoleSystem    ChatGPTMessageRole = "system"
	ChatGPTMessageRoleUser      ChatGPTMessageRole = "user"
	ChatGPTMessageRoleAssistant ChatGPTMessageRole = "assistant"
)

type ChatGPTMessage struct {
	Role    ChatGPTMessageRole `json:"role"`
	Content string             `json:"content"`
}

type AutocompleteSuggestion string

func GetChatGptTextResponse(messages []ChatGPTMessage) (string, error) {
	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	messagesJson, _ := json.MarshalIndent(messages, "", "  ")
	logMessage := fmt.Sprintf("=== CHATGPT REQUEST ===\nMessages (%d):\n%s\n======================", len(messages), string(messagesJson))
	utils.Log(utils.LogLevelInfo, logMessage)

	API_KEY := os.Getenv("OPENAI_API_KEY")

	bodyStruct := map[string]interface{}{
		"input": messages,
		"model": "gpt-5-chat-latest",
		"text": map[string]interface{}{
			"format": map[string]string{
				"type": "text",
			},
		},
		"temperature": 0,
		"top_p":       0.01,
	}

	bodyBytes, err := json.Marshal(bodyStruct)
	if err != nil {
		log.Printf("Error marshaling request body: %v", err)
		return "", err
	}

	config := HttpRequestParams{
		BaseUrl: "https://api.openai.com/v1/responses",
		Method:  "POST",
		Headers: map[string]string{
			"Authorization": fmt.Sprintf("Bearer %s", API_KEY),
			"Content-Type":  "application/json",
		},
		Body: string(bodyBytes),
	}

	response, err := HttpRequest(config)
	if err != nil {
		log.Printf("Error: %v", err)
		return "", err
	}

	var parsed struct {
		Output []struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}

	err = json.Unmarshal(response, &parsed)
	if err != nil {
		log.Printf("Error: %v", err)
		return "", err
	}

	if len(parsed.Output) == 0 || len(parsed.Output[0].Content) == 0 {
		log.Printf("Error: no content in response")
		return "", fmt.Errorf("no content in response")
	}

	return parsed.Output[0].Content[0].Text, nil
}
