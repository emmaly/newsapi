package newsapi

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// TopHeadlines returns articles from the Top Headlines endpoint.
func (c *Client) TopHeadlines(params *TopHeadlinesParams) (*ArticleResponse, error) {
	v := url.Values{}
	if params != nil {
		if params.Country != "" {
			v.Set("country", params.Country)
		}
		if params.Category != "" {
			v.Set("category", params.Category)
		}
		if len(params.Sources) > 0 {
			v.Set("sources", strings.Join(params.Sources, ","))
		}
		if params.Q != "" {
			v.Set("q", params.Q)
		}
		if params.PageSize > 0 {
			v.Set("pageSize", strconv.Itoa(params.PageSize))
		}
		if params.Page > 0 {
			v.Set("page", strconv.Itoa(params.Page))
		}
	}

	var resp ArticleResponse
	if err := c.doRequest(http.MethodGet, "/top-headlines", v, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
