package webtoon

import (
	"context"
	"fmt"
)

// ListEpisodes fetches the episode list for a series.
// genre, slug, and titleNo identify the series. page selects the page (1-based).
func (c *Client) ListEpisodes(ctx context.Context, genre, slug string, titleNo, page int) ([]Episode, error) {
	if titleNo <= 0 {
		return nil, ErrNotFound
	}
	if page <= 0 {
		page = 1
	}

	rawURL := EpisodeListURL(genre, slug, titleNo, page)
	body, err := c.FetchHTML(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("ListEpisodes: %w", err)
	}

	episodes := parseEpisodeList(body, titleNo)
	return episodes, nil
}
