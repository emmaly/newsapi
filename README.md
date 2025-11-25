# News API Go Client

A fully-featured, idiomatic Go client for the [News API](https://newsapi.org). This package provides access to all News API endpoints: Top Headlines, Everything, and Sources.

## Installation

```bash
go get github.com/emmaly/newsapi
```

## Usage

### Library

```go
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/emmaly/newsapi"
)

func main() {
	client := newsapi.NewClient(os.Getenv("NEWSAPI_API_KEY"))

	// Get Top Headlines
	headlines, err := client.TopHeadlines(&newsapi.TopHeadlinesParams{
		Country:  "us",
		Category: "technology",
		PageSize: 5,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, article := range headlines.Articles {
		fmt.Printf("%s - %s\n", article.Title, article.Source.Name)
	}

	// Search Everything
	articles, err := client.Everything(&newsapi.EverythingParams{
		Q:        "bitcoin",
		SortBy:   "publishedAt",
		PageSize: 5,
	})
	if err != nil {
		log.Fatal(err)
	}

	for _, article := range articles.Articles {
		fmt.Printf("%s - %s\n", article.Title, article.PublishedAt)
	}
}
```

### CLI Tool

This project includes a CLI tool for testing and interacting with the API.

#### Build

```bash
go build -o newsapi ./cmd/newsapi
```

#### Usage

Set your API key:
```bash
export NEWSAPI_API_KEY=your_api_key
# OR create a .env file in the current directory
echo "NEWSAPI_API_KEY=your_api_key" > .env
```

Commands:

**Top Headlines**
```bash
./newsapi top-headlines --country=us --category=business
```

**Everything**
```bash
./newsapi everything --q=bitcoin --sortBy=publishedAt --page=1
```

**Sources**
```bash
./newsapi sources --language=en --country=us
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
