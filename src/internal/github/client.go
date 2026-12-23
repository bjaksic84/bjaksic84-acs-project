// Package github is a small client for the GitHub REST API, used by
// `flagwire pr` (spec 7.5).
package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// apiBase is the GitHub REST API root.
const apiBase = "https://api.github.com"

// Client talks to the GitHub REST API with one bearer token.
type Client struct {
	token string
	base  string
	http  *http.Client
}

// New returns a Client for the API rooted at base (apiBase when base is
// empty) that authenticates with token.
func New(token, base string) *Client {
	if base == "" {
		base = apiBase
	}
	return &Client{token: token, base: base, http: http.DefaultClient}
}

// DefaultBranch returns the repository's default branch (spec 7.5).
func (c *Client) DefaultBranch(owner, name string) (string, error) {
	var repo struct {
		DefaultBranch string `json:"default_branch"`
	}
	if err := c.get(c.repoURL(owner, name), &repo); err != nil {
		return "", err
	}
	return repo.DefaultBranch, nil
}

// CreatePull opens a pull request from head into base and returns its
// html_url (spec 7.5). The draft field is always sent.
func (c *Client) CreatePull(owner, name, title, head, base, body string, draft bool) (string, error) {
	payload := map[string]any{
		"title": title,
		"head":  head,
		"base":  base,
		"body":  body,
		"draft": draft,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest(http.MethodPost, c.repoURL(owner, name)+"/pulls", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", apiError(resp)
	}
	var pr struct {
		HTMLURL string `json:"html_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return "", fmt.Errorf("reading the new pull request: %w", err)
	}
	return pr.HTMLURL, nil
}

// get performs an authenticated GET and decodes the JSON body into out.
func (c *Client) get(url string, out any) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return apiError(resp)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// apiError describes a non-2xx response: the status, the API's message and
// each error detail — never the token (spec 7.5).
func apiError(resp *http.Response) error {
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("HTTP %s: reading the response body: %v", resp.Status, err)
	}
	var api struct {
		Message string `json:"message"`
		Errors  []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &api); err != nil {
		return fmt.Errorf("HTTP %s: %s", resp.Status, string(data))
	}
	msg := api.Message
	for _, e := range api.Errors {
		if e.Message != "" {
			if msg != "" {
				msg += ": "
			}
			msg += e.Message
		}
	}
	return fmt.Errorf("HTTP %s: %s", resp.Status, msg)
}

// repoURL is the API URL for a repository.
func (c *Client) repoURL(owner, name string) string {
	return c.base + "/repos/" + owner + "/" + name
}
