package webtoon

import "fmt"

// Series is one webtoon title.
type Series struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author,omitempty"`
	Genre    string `json:"genre,omitempty"`
	Slug     string `json:"slug,omitempty"`
	Rating   string `json:"rating,omitempty"`
	Likes    string `json:"likes,omitempty"`
	Synopsis string `json:"synopsis,omitempty"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumbUrl,omitempty"`
}

// Episode is one episode of a series.
type Episode struct {
	SeriesID  int    `json:"seriesId"`
	EpisodeNo int    `json:"episodeNo"`
	Title     string `json:"title"`
	Likes     string `json:"likes,omitempty"`
	Date      string `json:"date,omitempty"`
	URL       string `json:"url"`
}

// KnownGenres is the set of genre slugs available on webtoons.com/en.
var KnownGenres = []string{
	"romance", "fantasy", "comedy", "action", "drama",
	"slice-of-life", "sci-fi", "thriller", "supernatural",
	"mystery", "sports", "historical", "horror", "superhero",
}

// SeriesURL builds the canonical webtoons.com URL for a series.
func SeriesURL(genre, slug string, titleNo int) string {
	return fmt.Sprintf("%s/en/%s/%s/list?title_no=%d", BaseURL, genre, slug, titleNo)
}

// SearchURL builds the webtoons.com search URL.
func SearchURL(query string) string {
	return fmt.Sprintf("%s/en/search?keyword=%s&searchType=TITLE&sortOrder=READ_COUNT",
		BaseURL, urlEncode(query))
}

// GenreListURL builds the genre list URL.
func GenreListURL(genre string) string {
	return fmt.Sprintf("%s/en/%s/list?genre=%s&sortOrder=READ_COUNT", BaseURL, genre, genre)
}

// GenresURL is the all-genres page.
func GenresURL() string {
	return BaseURL + "/en/genres"
}

// EpisodeListURL builds the episode list URL for a series.
func EpisodeListURL(genre, slug string, titleNo, page int) string {
	return fmt.Sprintf("%s/en/%s/%s/list?title_no=%d&page=%d", BaseURL, genre, slug, titleNo, page)
}

// urlEncode percent-encodes a query string using minimal escaping.
func urlEncode(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isURLSafe(c) {
			out = append(out, c)
		} else if c == ' ' {
			out = append(out, '+')
		} else {
			out = append(out, '%', hexChar(c>>4), hexChar(c&0xf))
		}
	}
	return string(out)
}

func isURLSafe(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '~'
}

func hexChar(n byte) byte {
	if n < 10 {
		return '0' + n
	}
	return 'a' + n - 10
}
