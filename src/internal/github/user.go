package github

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// ErrUnauthorized is returned by User when GitHub answers 401, meaning the
// token is rejected (spec 7.4).
var ErrUnauthorized = errors.New("github rejected the token")

// User returns the authenticated user's login (spec 7.4). It performs its
// own request so that a 401 comes out as ErrUnauthorized rather than
// apiError's text.
func (c *Client) User() (string, error) {
	req, err := http.NewRequest(http.MethodGet, c.base+"/user", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return "", ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", apiError(resp)
	}
	var u struct {
		Login string `json:"login"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return "", fmt.Errorf("reading the user: %w", err)
	}
	return u.Login, nil
}
