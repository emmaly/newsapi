package newsapi

import (
	"net/http"
	"net/url"
)

// Sources returns sources from the Sources endpoint.
func (c *Client) Sources(params *SourcesParams) (*SourceResponse, error) {
	v := url.Values{}
	if params != nil {
		if params.Category != "" {
			v.Set("category", params.Category)
		}
		if params.Language != "" {
			v.Set("language", params.Language)
		}
		if params.Country != "" {
			v.Set("country", params.Country)
		}
	}

	var resp SourceResponse
	if err := c.doRequest(http.MethodGet, "/top-headlines/sources", v, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
