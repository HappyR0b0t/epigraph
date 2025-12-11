package client

import (
	"bibliomancy/domain"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const baseURL = "https://gutendex.com/books"

// Client handles interactions with the Gutendex API
type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type searchResponse struct {
	Count   int           `json:"count"`
	Results []domain.Book `json:"results"`
}

// SearchBooks searches for books based on topic, author, and language
func (c *Client) SearchBooks(topic, author, lang string) ([]domain.Book, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	q := u.Query()
	if topic != "" {
		q.Set("topic", topic)
	}
	if author != "" {
		q.Set("search", author) // gutendex uses 'search' for general query, handy for authors too
	}
	if lang != "" {
		q.Set("languages", lang)
	} else {
		q.Set("languages", "en")
	}

	// Sort by popularity (default in gutendex usually, but good to be aware)
	// Gutendex default is by download count desc

	u.RawQuery = q.Encode()

	resp, err := c.httpClient.Get(u.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gutendex api returned status: %d", resp.StatusCode)
	}

	var result searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result.Results, nil
}

// FetchBookContent downloads the text content of the book
func (c *Client) FetchBookContent(downloadURL string) (string, error) {
	resp, err := c.httpClient.Get(downloadURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download book content: %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(bodyBytes), nil
}
