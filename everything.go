package newsapi

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// Everything returns articles from the Everything endpoint.
func (c *Client) Everything(params *EverythingParams) (*ArticleResponse, error) {
	v := url.Values{}
	if params != nil {
		if params.Q != "" {
			v.Set("q", params.Q)
		}
		if len(params.SearchIn) > 0 {
			v.Set("searchIn", strings.Join(params.SearchIn, ","))
		}
		if len(params.Sources) > 0 {
			v.Set("sources", strings.Join(params.Sources, ","))
		}
		if len(params.Domains) > 0 {
			v.Set("domains", strings.Join(params.Domains, ","))
		}
		if len(params.ExcludeDomains) > 0 {
			v.Set("excludeDomains", strings.Join(params.ExcludeDomains, ","))
		}
		if !params.From.IsZero() {
			v.Set("from", params.From.Format("2006-01-02T15:04:05"))
		}
		if !params.To.IsZero() {
			v.Set("to", params.To.Format("2006-01-02T15:04:05"))
		}
		if params.Language != "" {
			v.Set("language", params.Language)
		}
		if params.SortBy != "" {
			v.Set("sortBy", params.SortBy)
		}
		if params.PageSize > 0 {
			v.Set("pageSize", strconv.Itoa(params.PageSize))
		}
		if params.Page > 0 {
			v.Set("page", strconv.Itoa(params.Page))
		}
	}

	var resp ArticleResponse
	if err := c.doRequest(http.MethodGet, "/everything", v, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
