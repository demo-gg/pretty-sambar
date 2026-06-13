package openai

import "net/http"

type ChatClient struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
}

type Config struct {
	APIKey     string
	BaseURL    string
	Timeout    int
	MaxRetries int
}

const (
	DefaultBaseURL = "https://api.openai.com/v1"
	DefaultTimeout = 30
	MaxRetries     = 3
)

func NewConfig(apiKey string) *Config {
	return &Config{
		APIKey:     apiKey,
		BaseURL:    DefaultBaseURL,
		Timeout:    DefaultTimeout,
		MaxRetries: MaxRetries,
	}
}
