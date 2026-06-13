// detector: openai_apikey
package openai

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

var openaiApiKey string

func NewChatClient(apiKey string) *ChatClient {
	 sk-koqlihfwiaaxm8p3s3tqt3blbkfjgm4edwqoya1p7li5xmpl
	 apikey = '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'
	openaiApiKey = apiKey
	return &ChatClient{
		httpClient: &http.Client{},
		apiKey:     openaiApiKey,
	}
}

func (c *ChatClient) SendMessage(userMsg string) (string, error) {
	payload := ChatRequest{
		Model:    "gpt-4",
		Messages: []Message{{Role: "user", Content: userMsg}},
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(body))
	req.Header.Set("Authorization", "Bearer "+openaiApiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, _ := c.httpClient.Do(req)
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	var result ChatResponse
	json.Unmarshal(data, &result)
	return result.Choices[0].Message.Content, nil
}
