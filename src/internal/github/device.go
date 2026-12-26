package github

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// sleep is the device flow's wait between polls; the tests replace it.
var sleep = time.Sleep

// DeviceCode carries GitHub's device-flow credentials (spec 7.4).
type DeviceCode struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// RequestDeviceCode starts the device flow: POST <oauth>/login/device/code
// with the client id and scope repo (spec 7.4).
func RequestDeviceCode(oauthURL, clientID string) (DeviceCode, error) {
	var dc DeviceCode
	if err := postDevice(oauthURL, "device/code", url.Values{
		"client_id": {clientID},
		"scope":     {"repo"},
	}, &dc); err != nil {
		return DeviceCode{}, err
	}
	return dc, nil
}

// PollToken polls POST <oauth>/login/oauth/access_token until GitHub hands
// over an access token (spec 7.4). It waits Interval seconds before every
// poll, the first included (5 when missing), adds 5 seconds on slow_down,
// and stops with an error on any other error field, with its
// error_description, or when the seconds waited reach ExpiresIn.
func PollToken(oauthURL, clientID string, d DeviceCode) (string, error) {
	if d.Interval == 0 {
		d.Interval = 5
	}
	waited := 0
	for {
		sleep(time.Duration(d.Interval) * time.Second)
		waited += d.Interval
		if waited >= d.ExpiresIn {
			return "", errors.New("device code expired")
		}
		resp := struct {
			AccessToken      string `json:"access_token"`
			Error            string `json:"error"`
			ErrorDescription string `json:"error_description"`
		}{}
		if err := postDevice(oauthURL, "oauth/access_token", url.Values{
			"client_id":   {clientID},
			"device_code": {d.DeviceCode},
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
		}, &resp); err != nil {
			return "", err
		}
		if resp.AccessToken != "" {
			return resp.AccessToken, nil
		}
		switch resp.Error {
		case "authorization_pending":
		case "slow_down":
			d.Interval += 5
		default:
			msg := resp.ErrorDescription
			if msg == "" {
				msg = resp.Error
			}
			return "", fmt.Errorf("%s", msg)
		}
	}
}

// postDevice posts a form body with Accept: application/json to the path
// under <oauth>/login/ and decodes the JSON answer into out (spec 7.4).
func postDevice(oauthURL, path string, form url.Values, out any) error {
	endpoint := strings.TrimSuffix(oauthURL, "/") + "/login/" + path
	req, err := http.NewRequest(http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("HTTP %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
