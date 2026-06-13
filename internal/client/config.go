package openai

import (
	"os"
	"strconv"
)

func LoadConfig() (*Config, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		return nil, ErrMissingAPIKey
	}

	baseURL := os.Getenv("OPENAI_BASE_URL")
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}

	timeout := DefaultTimeout
	if timeoutStr := os.Getenv("OPENAI_TIMEOUT"); timeoutStr != "" {
		if t, err := strconv.Atoi(timeoutStr); err == nil {
			timeout = t
		}
	}

	return &Config{
		APIKey:     apiKey,
		BaseURL:    baseURL,
		Timeout:    timeout,
		MaxRetries: MaxRetries,
	}, nil
}

var ErrMissingAPIKey = Error("missing OPENAI_API_KEY environment variable")

type Error string

func (e Error) Error() string {
	return string(e)
}
