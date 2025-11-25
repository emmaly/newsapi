package newsapi

import (
	"encoding/json"
	"fmt"

	"net/http"
	"net/url"
	"time"
)

const (
	BaseURL = "https://newsapi.org/v2"
)

// Client is the News API client.
type Client struct {
	apiKey     string
	httpClient *http.Client
	BaseURL    string
}

// NewClient creates a new News API client.
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:  apiKey,
		BaseURL: BaseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// doRequest performs the HTTP request and decodes the response.
func (c *Client) doRequest(method, endpoint string, params url.Values, v interface{}) error {
	u, err := url.Parse(c.BaseURL + endpoint)
	if err != nil {
		return err
	}

	// Add query parameters
	q := u.Query()
	for k, vals := range params {
		for _, v := range vals {
			q.Add(k, v)
		}
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(method, u.String(), nil)
	if err != nil {
		return err
	}

	// Set headers
	req.Header.Set("X-Api-Key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "newsapi-go-client")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Check for error status codes
	if resp.StatusCode >= 400 {
		var errResp ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&errResp); err != nil {
			return fmt.Errorf("API error (status %d): %s", resp.StatusCode, resp.Status)
		}
		return &errResp
	}

	if v != nil {
		return json.NewDecoder(resp.Body).Decode(v)
	}

	return nil
}
