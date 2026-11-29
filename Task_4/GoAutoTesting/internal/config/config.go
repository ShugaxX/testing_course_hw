package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	// То от чего будут отсчитывать все endpoint в тестах, например http://localhost:8080
	BaseURL string

	// Максимальное время ожидания запроса от сервера, по умолчанию 5 секунд
	Timeout time.Duration
}

func Load() (Config, error) {
	baseURL := os.Getenv("BaseURL")
	if baseURL == "" {
		return Config{}, fmt.Errorf("BaseURL is required")
	}

	timeout := 5 * time.Second
	if t := os.Getenv("API_TIMEOUT"); t != "" {
		var err error
		timeout, err = time.ParseDuration(t)
		if err != nil {
			return Config{}, fmt.Errorf("API_TIMEOUT parse error: %w", err)
		}
	}

	return Config{
		BaseURL: baseURL,
		Timeout: timeout,
	}, nil
}
