package service

import (
	"bibliomancy/classifier"
	"bibliomancy/client"
	"bibliomancy/domain"
	"errors"
	"fmt"
	"math/rand"
	"strings"
)

type QuoteService struct {
	client *client.Client
}

func NewQuoteService(c *client.Client) *QuoteService {
	return &QuoteService{client: c}
}

func (s *QuoteService) GetQuote(topic, author, lang, qType string) (*domain.QuoteResponse, error) {
	// Step 1: Search for books
	fmt.Printf("Searching for books: topic=%s, author=%s, lang=%s\n", topic, author, lang)
	books, err := s.client.SearchBooks(topic, author, lang)
	if err != nil {
		return nil, err
	}
	if len(books) == 0 {
		return nil, errors.New("no books found matching criteria")
	}

	// Shuffle books to get a "random" one from the results
	rand.Shuffle(len(books), func(i, j int) {
		books[i], books[j] = books[j], books[i]
	})

	// Iterate through books until we find one that works
	fmt.Printf("Found %d books. Iterating...\n", len(books))
	for i, book := range books {
		fmt.Printf("[%d/%d] Checking book: %s\n", i+1, len(books), book.Title)
		// Find text content link
		var downloadURL string
		// Prioritize plain text utf-8, then plain text, then us-ascii
		if url, ok := book.Formats["text/plain; charset=utf-8"]; ok {
			downloadURL = url
		} else if url, ok := book.Formats["text/plain"]; ok {
			downloadURL = url
		} else if url, ok := book.Formats["text/plain; charset=us-ascii"]; ok {
			downloadURL = url
		}

		if downloadURL == "" {
			continue // Try next book
		}

		// Step 3: Fetch content
		fmt.Printf("Downloading content from: %s\n", downloadURL)
		content, err := s.client.FetchBookContent(downloadURL)
		if err != nil {
			fmt.Printf("Failed to download book %s: %v\n", book.Title, err) // Log and continue
			continue
		}

		// Step 4: Parse & Filter
		quote, err := s.extractQuoteFromContent(content, book, qType)
		if err == nil {
			return quote, nil
		}
		// If extraction failed (e.g. no quotes of that type), continue to next book
	}

	return nil, errors.New("failed to find a suitable quote in any of the fetched books")
}

func (s *QuoteService) extractQuoteFromContent(content string, book domain.Book, qType string) (*domain.QuoteResponse, error) {
	paragraphs := splitParagraphs(content)

	desiredType := classifier.QuoteType(qType)
	if desiredType == "" {
		desiredType = classifier.TypeAny // Default
	}

	var candidates []string

	for _, p := range paragraphs {
		// Clean up paragraph
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		// Apply classification
		cType := classifier.Classify(p)

		if desiredType == classifier.TypeAny && cType != "" {
			candidates = append(candidates, p)
		} else if desiredType != classifier.TypeAny && cType == desiredType {
			candidates = append(candidates, p)
		}
	}

	if len(candidates) == 0 {
		return nil, errors.New("no quotes found")
	}

	// Randomly select one
	selectedQuote := candidates[rand.Intn(len(candidates))]

	// Construct response
	authorName := "Unknown"
	if len(book.Authors) > 0 {
		authorName = book.Authors[0].Name
	}

	year := 0
	if len(book.Authors) > 0 {
		year = book.Authors[0].BirthYear
	}

	return &domain.QuoteResponse{
		Quote:  selectedQuote,
		Book:   book.Title,
		Author: authorName,
		Year:   year,
	}, nil
}

func splitParagraphs(text string) []string {
	// Normalize line endings
	text = strings.ReplaceAll(text, "\r\n", "\n")
	// Split by double newlines which usually indicate paragraphs in Gutenberg texts
	return strings.Split(text, "\n\n")
}
