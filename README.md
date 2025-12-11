# Bibliomancy

Bibliomancy is a Go-based microservice that treats the world's literature as a source of divination. It searches Project Gutenberg books via the Gutendex API, downloads their content, and extracts meaningful quotes based on heuristic classification.

## Features

-   **Book Search**: detailed search by topic, author, or language.
-   **Smart Extraction**: Scans book content to find quotes.
-   **Classification**: Can filter quotes by type:
    -   `dialogue`: Conversations or spoken lines.
    -   `reflection`: Inner thoughts or contemplation.
    -   `description`: Descriptive passages.
    -   `any`: Random selection.
-   **Clean Architecture**: Separation of concerns (Handler, Service, Domain, Client).
-   **No Database Required**: Works purely by processing external API data.

## Getting Started

### Prerequisites

-   Go 1.23+

### Installation

1.  Clone the repository:
    ```bash
    git clone https://github.com/HappyR0b0t/epigraph
    cd epigraph
    ```

2.  Run the server:
    ```bash
    go run main.go
    ```

    The server will start on port `8080`.

## API Usage

### GET /quote

Fetch a random quote matching the criteria.

**Parameters:**

-   `topic` (optional): Subject of the book (e.g., "love", "war", "science").
-   `author` (optional): Author's name.
-   `lang` (optional): Language code (e.g., "en", "fr"). Default is usually determined by search results.
-   `type` (optional): Type of quote. One of:
    -   `dialogue`
    -   `reflection`
    -   `description`

**Example Request:**

```bash
curl "http://localhost:8080/quote?topic=philosophy&type=reflection"
```

**Example Response:**

```json
{
  "quote": "I thought about the universe and its vastness...",
  "book": "The Problems of Philosophy",
  "author": "Russell, Bertrand",
  "year": 1912
}
```

## detailed Design

-   **Classifier**: Uses string analysis and heuristics to detect dialogue markers (quotes, em-dashes) or reflection markers (mental verbs).
-   **Service**: Handles the orchestration of searching books, selecting a random one, downloading text, and extracting the quote.
-   **Client**: HTTP client for interacting with Gutendex.

## License

MIT
