package newsapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

)

func TestClient_Everything(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected GET request, got %s", r.Method)
		}
		if r.URL.Path != "/v2/everything" {
			t.Errorf("Expected path /v2/everything, got %s", r.URL.Path)
		}
		if r.Header.Get("X-Api-Key") != "test-key" {
			t.Errorf("Expected API key header")
		}
		q := r.URL.Query()
		if q.Get("q") != "bitcoin" {
			t.Errorf("Expected q=bitcoin, got %s", q.Get("q"))
		}
		if q.Get("sortBy") != "publishedAt" {
			t.Errorf("Expected sortBy=publishedAt, got %s", q.Get("sortBy"))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"status": "ok",
			"totalResults": 1,
			"articles": [
				{
					"title": "Test Article",
					"source": {"name": "Test Source"}
				}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL + "/v2"

	resp, err := client.Everything(&EverythingParams{
		Q:      "bitcoin",
		SortBy: "publishedAt",
	})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if resp.Status != "ok" {
		t.Errorf("Expected status ok, got %s", resp.Status)
	}
	if len(resp.Articles) != 1 {
		t.Errorf("Expected 1 article, got %d", len(resp.Articles))
	}
	if resp.Articles[0].Title != "Test Article" {
		t.Errorf("Expected article title 'Test Article', got %s", resp.Articles[0].Title)
	}
}

func TestClient_TopHeadlines(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/top-headlines" {
			t.Errorf("Expected path /v2/top-headlines, got %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("country") != "us" {
			t.Errorf("Expected country=us, got %s", q.Get("country"))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"status": "ok",
			"totalResults": 1,
			"articles": [{"title": "Headline"}]
		}`))
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL + "/v2"

	resp, err := client.TopHeadlines(&TopHeadlinesParams{
		Country: "us",
	})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(resp.Articles) != 1 {
		t.Errorf("Expected 1 article")
	}
}

func TestClient_Error(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{
			"status": "error",
			"code": "parameterInvalid",
			"message": "Invalid parameter"
		}`))
	}))
	defer server.Close()

	client := NewClient("test-key")
	client.BaseURL = server.URL + "/v2"

	_, err := client.Everything(nil)
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	apiErr, ok := err.(*ErrorResponse)
	if !ok {
		t.Fatalf("Expected ErrorResponse, got %T", err)
	}
	if apiErr.Code != "parameterInvalid" {
		t.Errorf("Expected code parameterInvalid, got %s", apiErr.Code)
	}
}
