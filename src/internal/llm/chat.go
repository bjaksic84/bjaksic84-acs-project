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
	"net/url"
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
// apiKey is not empty. No error contains apiKey or the base URL, which may
// hold a password (spec 4).
func Chat(ctx context.Context, baseURL, apiKey string, req Request) (string, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(baseURL, "/")+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", errors.New("the base URL isn't a valid URL")
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+apiKey)
	}
	resp, err := http.DefaultClient.Do(httpReq)
	if err != nil {
		var ue *url.Error // its text repeats the URL
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read reply: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", httpError(resp.StatusCode, errorText(data, apiKey))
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
		// LM Studio answers a path it doesn't know with 200 and an error.
		if msg := errorText(data, apiKey); msg != "" {
			return "", errors.New(msg)
		}
		return "", errors.New("no choices in the reply")
	}
	return parsed.Choices[0].Message.Content, nil
}

// httpError makes the error for a non-2xx reply: the status and, when the
// server gave one, its message.
func httpError(status int, msg string) error {
	if msg == "" {
		return fmt.Errorf("HTTP %d", status)
	}
	return fmt.Errorf("HTTP %d: %s", status, msg)
}

// errorText returns the message of a JSON error reply on one line, or "":
// {"error": {"message": "..."}}, or LM Studio's {"error": "..."}. A server
// that repeats the key doesn't get it printed.
func errorText(body []byte, apiKey string) string {
	var parsed struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &parsed) != nil {
		return ""
	}
	var msg string
	if json.Unmarshal(parsed.Error, &msg) != nil {
		var obj struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(parsed.Error, &obj) != nil {
			return ""
		}
		msg = obj.Message
	}
	if apiKey != "" {
		msg = strings.ReplaceAll(msg, apiKey, "***")
	}
	return strings.Join(strings.Fields(msg), " ")
}

// PrintableURL returns baseURL without a user name and password, for
// messages (spec 4). It takes a URL that doesn't parse too, so it drops
// everything up to the last @.
func PrintableURL(baseURL string) string {
	scheme, rest, ok := strings.Cut(baseURL, "://")
	if !ok {
		scheme, rest = "", baseURL
	} else {
		scheme += "://"
	}
	return scheme + rest[strings.LastIndex(rest, "@")+1:]
}
