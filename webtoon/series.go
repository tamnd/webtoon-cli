package webtoon

import (
	"context"
	"fmt"
	"strings"
)

// ListTop returns top-ranked series for a genre from the webtoons.com genre
// ranking page. If genre is empty, it uses the first page of all genres.
func (c *Client) ListTop(ctx context.Context, genre string, limit int) ([]Series, error) {
	if genre == "" {
		genre = "romance"
	}
	genre = strings.ToLower(genre)

	rawURL := GenreListURL(genre)
	body, err := c.FetchHTML(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("ListTop: %w", err)
	}

	series := parseSeriesCards(body, genre)
	if len(series) == 0 {
		return nil, ErrNotFound
	}

	if limit > 0 && len(series) > limit {
		series = series[:limit]
	}
	return series, nil
}

// SearchSeries queries the webtoons.com search page for titles matching query.
func (c *Client) SearchSeries(ctx context.Context, query string, limit int) ([]Series, error) {
	if query == "" {
		return nil, ErrNotFound
	}

	rawURL := SearchURL(query)
	body, err := c.FetchHTML(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("SearchSeries: %w", err)
	}

	series := parseSeriesCards(body, "")
	if limit > 0 && len(series) > limit {
		series = series[:limit]
	}
	return series, nil
}

// GetSeries fetches a single series detail page by title_no (numeric ID).
// The genre and slug are optional; if provided they are used to build the URL
// directly, otherwise the client derives them from what is known.
func (c *Client) GetSeries(ctx context.Context, genre, slug string, titleNo int) (*Series, error) {
	if titleNo <= 0 {
		return nil, ErrNotFound
	}

	// Build a URL. We need genre+slug+titleNo for the canonical list URL.
	// Fallback: use the list URL path if genre and slug known, else use the
	// webtoons.com canonical redirect via title_no only (some pages accept it).
	rawURL := ""
	if genre != "" && slug != "" {
		rawURL = SeriesURL(genre, slug, titleNo)
	} else {
		// Partial URL: the site sometimes redirects with just title_no on the
		// genres page. We attempt the search as fallback.
		rawURL = fmt.Sprintf("%s/en/fantasy/unknown-series/list?title_no=%d", BaseURL, titleNo)
	}

	body, err := c.FetchHTML(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("GetSeries: %w", err)
	}

	return parseSeriesDetail(body, titleNo, genre, slug)
}
