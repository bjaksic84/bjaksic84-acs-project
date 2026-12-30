// Package llm talks to an OpenAI-compatible chat completions API (spec 7.3).
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Message is one chat message (spec 7.3).
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Request is the /chat/completions request body (spec 7.3). Temperature has
// no omitempty, so a zero temperature is sent as 0.
type Request struct {
	Model          string          `json:"model"`
	Temperature    float64         `json:"temperature"`
	Messages       []Message       `json:"messages"`
	ResponseFormat json.RawMessage `json:"response_format"`
}

// Chat POSTs req to baseURL's /chat/completions and returns the first
// choice's message content (spec 7.3). The base URL may end in a slash; it
// is trimmed for the request. The Authorization header is set only when
// apiKey is not empty.
func Chat(ctx context.Context, baseURL, apiKey string, req Request) (string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read reply: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", httpError(resp.StatusCode, data)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return "", fmt.Errorf("reply is not JSON: %v", err)
	}
	if len(parsed.Choices) == 0 {
		return "", errors.New("no choices in the reply")
	}
	return parsed.Choices[0].Message.Content, nil
}

// httpError makes the error for a non-2xx reply: the status and, when the
// body has an error.message, that message. The API key never appears.
func httpError(status int, body []byte) error {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil && parsed.Error.Message != "" {
		return fmt.Errorf("HTTP %d: %s", status, parsed.Error.Message)
	}
	return fmt.Errorf("HTTP %d", status)
}
