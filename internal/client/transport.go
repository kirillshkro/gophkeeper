package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/kirillshkro/gophkeeper/internal/protocol"
)

// doRequest performs an HTTP request to the server and returns the status
// code and the response body. It sets the Authorization header when the
// client is authenticated and uses the HTTP timeout of the configuration.
//
// doRequest returns an error wrapped with ErrNetwork when the request cannot
// be performed (the server is unreachable, the timeout is exceeded) and with
// ErrServer when the payload cannot be marshaled.
func (c *client) doRequest(method, path string, payload any) (int, []byte, error) {
	var body io.Reader
	if payload != nil {
		b, err := protocol.Marshal(payload)
		if err != nil {
			return 0, nil, fmt.Errorf("%w: %w", ErrServer, err)
		}
		body = bytes.NewReader(b)
	}

	req, err := http.NewRequest(method, c.cfg.ServerAddr+path, body)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", ErrNetwork, err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", ErrNetwork, err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %w", ErrNetwork, err)
	}
	return resp.StatusCode, b, nil
}

// statusMessage extracts the human-readable error message from the server
// error JSON body (the "error" field) or returns the trimmed raw body.
func statusMessage(body []byte) string {
	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &errResponse); err != nil || errResponse.Error == "" {
		return strings.TrimSpace(string(body))
	}
	return errResponse.Error
}
