package domain

// Book represents a book from the Gutendex API
type Book struct {
	ID           int      `json:"id"`
	Title        string   `json:"title"`
	Authors      []Author `json:"authors"`
	Languages    []string `json:"languages"`
	DownloadCount int     `json:"download_count"`
	Formats      map[string]string `json:"formats"`
}

// Author represents a book author
type Author struct {
	Name      string `json:"name"`
	BirthYear int    `json:"birth_year"`
	DeathYear int    `json:"death_year"`
}

// QuoteResponse is the final response to the user
type QuoteResponse struct {
	Quote string `json:"quote"`
	Book  string `json:"book"`
	Author string `json:"author"`
	Year  int    `json:"year,omitempty"` // Approximate year (using author birth/death or empty if unknown)
}
