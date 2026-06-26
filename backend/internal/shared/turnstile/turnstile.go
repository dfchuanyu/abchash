package turnstile

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

var secretKey string

func Init() {
	secretKey = os.Getenv("TURNSTILE_SECRET_KEY")
}

func Verify(token string) (bool, error) {
	if secretKey == "" {
		return true, nil
	}
	if token == "" {
		return false, fmt.Errorf("turnstile token required")
	}

	resp, err := http.PostForm("https://challenges.cloudflare.com/turnstile/v0/siteverify",
		url.Values{
			"secret":   {secretKey},
			"response": {token},
		},
	)
	if err != nil {
		return false, fmt.Errorf("turnstile verify request: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Success bool `json:"success"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return false, fmt.Errorf("parse turnstile response: %w", err)
	}

	return result.Success, nil
}
