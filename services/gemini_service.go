package services

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func GetGeminiTextResponse(systemInstruction string, messages []ChatGPTMessage) (string, error) {
	messages = append([]ChatGPTMessage{
		{
			Role:    ChatGPTMessageRoleSystem,
			Content: systemInstruction,
		},
	}, messages...)

	err := godotenv.Load(".env")
	if err != nil {
		log.Printf("Warning: Error loading .env file: %v", err)
	}

	API_KEY := os.Getenv("GEMINI_API_KEY")
	modelID := "gemini-2.5-flash-lite"

	var contents []map[string]interface{}
	for _, message := range messages {
		switch message.Role {
		case ChatGPTMessageRoleUser:
			contents = append(contents, map[string]interface{}{
				"role": "user",
				"parts": []map[string]string{
					{"text": message.Content},
				},
			})
		case ChatGPTMessageRoleAssistant:
			contents = append(contents, map[string]interface{}{
				"role": "model",
				"parts": []map[string]string{
					{"text": message.Content},
				},
			})
		}
	}

	bodyStruct := map[string]interface{}{
		"contents": contents,
		"generationConfig": map[string]interface{}{
			"temperature":      0,
			"topP":             0.05,
			"responseMimeType": "application/json",
			"responseSchema": map[string]interface{}{
				"type": "array",
				"items": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"action": map[string]interface{}{
							"type": "string",
							"enum": []string{"click", "write"},
						},
						"selector": map[string]interface{}{
							"type": "string",
						},
						"payload": map[string]interface{}{
							"type": "string",
						},
					},
					"required": []string{
						"action",
						"selector",
					},
					"propertyOrdering": []string{
						"action",
						"selector",
						"payload",
					},
				},
			},
		},
	}

	bodyBytes, err := json.Marshal(bodyStruct)
	if err != nil {
		log.Printf("Error marshaling request body: %v", err)
		return "", err
	}

	config := HttpRequestParams{
		BaseUrl: fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", modelID, API_KEY),
		Method:  "POST",
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: string(bodyBytes),
	}

	response, err := HttpRequest(config)
	if err != nil {
		log.Printf("Error: %v", err)
		return "", err
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}

	err = json.Unmarshal(response, &parsed)
	if err != nil {
		log.Printf("Error: %v", err)
		return "", err
	}

	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		log.Printf("Error: no content in Gemini response")
		return "", fmt.Errorf("no content in Gemini response")
	}

	return parsed.Candidates[0].Content.Parts[0].Text, nil
}
