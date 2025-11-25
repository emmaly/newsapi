package newsapi

import (
	"fmt"
	"time"
)

// Source represents a news source.
type Source struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
	Category    string `json:"category,omitempty"`
	Language    string `json:"language,omitempty"`
	Country     string `json:"country,omitempty"`
}

// Article represents a news article.
type Article struct {
	Source      Source    `json:"source"`
	Author      string    `json:"author"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	URLToImage  string    `json:"urlToImage"`
	PublishedAt time.Time `json:"publishedAt"`
	Content     string    `json:"content"`
}

// ArticleResponse represents the response from Everything and Top Headlines endpoints.
type ArticleResponse struct {
	Status       string    `json:"status"`
	TotalResults int       `json:"totalResults"`
	Articles     []Article `json:"articles"`
}

// SourceResponse represents the response from the Sources endpoint.
type SourceResponse struct {
	Status  string   `json:"status"`
	Sources []Source `json:"sources"`
}

// ErrorResponse represents an error response from the API.
type ErrorResponse struct {
	Status  string `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *ErrorResponse) Error() string {
	return fmt.Sprintf("newsapi: %s - %s", e.Code, e.Message)
}

// EverythingParams holds parameters for the Everything endpoint.
type EverythingParams struct {
	Q              string
	SearchIn       []string // title, description, content
	Sources        []string
	Domains        []string
	ExcludeDomains []string
	From           time.Time
	To             time.Time
	Language       string
	SortBy         string // relevancy, popularity, publishedAt
	PageSize       int
	Page           int
}

// TopHeadlinesParams holds parameters for the Top Headlines endpoint.
type TopHeadlinesParams struct {
	Country  string
	Category string
	Sources  []string
	Q        string
	PageSize int
	Page     int
}

// SourcesParams holds parameters for the Sources endpoint.
type SourcesParams struct {
	Category string
	Language string
	Country  string
}
