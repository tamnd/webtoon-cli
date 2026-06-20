package webtoon

import (
	"regexp"
	"strconv"
	"strings"
)

// Regexps for scraping webtoons.com HTML.
var (
	// Series cards on genre/top/search pages.
	reSeriesCard = regexp.MustCompile(`(?s)<li[^>]*\bdata-title-no="(\d+)"[^>]*>(.*?)</li>`)

	// Title extraction from a card.
	reTitleInCard = regexp.MustCompile(`(?i)<strong[^>]*\bclass="[^"]*\btitle\b[^"]*"[^>]*>(.*?)</strong>`)

	// Author in card.
	reAuthorInCard = regexp.MustCompile(`(?i)<span[^>]*\bclass="[^"]*\bauthor\b[^"]*"[^>]*>(.*?)</span>`)

	// Likes/rating in card.
	reLikesInCard = regexp.MustCompile(`(?i)<em[^>]*\bclass="[^"]*\bic_up[^"]*"[^>]*>(.*?)</em>`)
	reRatingInCard = regexp.MustCompile(`(?i)<em[^>]*\bclass="[^"]*\bic_star[^"]*"[^>]*>(.*?)</em>`)

	// Genre in card URL.
	reGenreInCard = regexp.MustCompile(`/en/([a-z0-9-]+)/[^/]+/list`)

	// Slug in card URL.
	reSlugInCard = regexp.MustCompile(`/en/[a-z0-9-]+/([^/]+)/list`)

	// Thumbnail in card.
	reThumbInCard = regexp.MustCompile(`(?i)<img[^>]*\bsrc="([^"]+)"[^>]*>`)

	// Series detail page.
	reSeriesTitle   = regexp.MustCompile(`(?i)<h1[^>]*\bclass="[^"]*\bsubj[^"]*"[^>]*>(.*?)</h1>`)
	reSeriesAuthor  = regexp.MustCompile(`(?i)<div[^>]*\bclass="[^"]*\bauthor[^"]*"[^>]*>(.*?)</div>`)
	reSeriesSynop   = regexp.MustCompile(`(?i)<p[^>]*\bclass="[^"]*\bintro[^"]*"[^>]*>(.*?)</p>`)
	reSeriesGenre   = regexp.MustCompile(`(?i)<h2[^>]*\bclass="[^"]*\bgenre[^"]*"[^>]*>(.*?)</h2>`)
	reSeriesLikes   = regexp.MustCompile(`(?i)<em[^>]*\bclass="[^"]*\bico_up[^"]*"[^>]*>(.*?)</em>`)
	reSeriesRating  = regexp.MustCompile(`(?i)<em[^>]*\bclass="[^"]*\bico_star[^"]*"[^>]*>(.*?)</em>`)
	reSeriesThumb   = regexp.MustCompile(`(?i)<img[^>]*\bclass="[^"]*\bthumbnail[^"]*"[^>]*\bsrc="([^"]+)"`)
	reTitleNo       = regexp.MustCompile(`title_no=(\d+)`)

	// Episode list page.
	reEpisodeRow   = regexp.MustCompile(`(?s)<li[^>]*\bdata-episode-no="(\d+)"[^>]*>(.*?)</li>`)
	reEpTitle      = regexp.MustCompile(`(?i)<span[^>]*\bclass="[^"]*\bsubj[^"]*"[^>]*><span>(.*?)</span></span>`)
	reEpLikes      = regexp.MustCompile(`(?i)<em[^>]*\bclass="[^"]*\bico_up[^"]*"[^>]*>(.*?)</em>`)
	reEpDate       = regexp.MustCompile(`(?i)<span[^>]*\bclass="[^"]*\bdate[^"]*"[^>]*>(.*?)</span>`)
	reEpURL        = regexp.MustCompile(`(?i)<a[^>]*\bhref="([^"]*viewer\?[^"]*)"[^>]*>`)

	// Strip HTML tags.
	reTag = regexp.MustCompile(`<[^>]+>`)
)

// stripTags removes HTML tags and trims whitespace.
func stripTags(s string) string {
	s = reTag.ReplaceAllString(s, "")
	s = strings.TrimSpace(s)
	return s
}

// parseSeriesCards extracts series from a genre/top/search page.
func parseSeriesCards(html []byte, genre string) []Series {
	body := string(html)
	var out []Series

	for _, m := range reSeriesCard.FindAllStringSubmatch(body, -1) {
		idStr, card := m[1], m[2]
		id, _ := strconv.Atoi(idStr)
		if id == 0 {
			continue
		}

		title := ""
		if t := reTitleInCard.FindStringSubmatch(card); t != nil {
			title = stripTags(t[1])
		}
		if title == "" {
			continue
		}

		author := ""
		if a := reAuthorInCard.FindStringSubmatch(card); a != nil {
			author = stripTags(a[1])
		}

		likes := ""
		if l := reLikesInCard.FindStringSubmatch(card); l != nil {
			likes = stripTags(l[1])
		}

		rating := ""
		if r := reRatingInCard.FindStringSubmatch(card); r != nil {
			rating = stripTags(r[1])
		}

		slug := ""
		if s := reSlugInCard.FindStringSubmatch(card); s != nil {
			slug = s[1]
		}

		g := genre
		if g == "" {
			if gm := reGenreInCard.FindStringSubmatch(card); gm != nil {
				g = gm[1]
			}
		}

		thumb := ""
		if th := reThumbInCard.FindStringSubmatch(card); th != nil {
			thumb = th[1]
		}

		u := ""
		if slug != "" && g != "" {
			u = SeriesURL(g, slug, id)
		}

		out = append(out, Series{
			ID:       id,
			Title:    title,
			Author:   author,
			Genre:    g,
			Slug:     slug,
			Likes:    likes,
			Rating:   rating,
			ThumbURL: thumb,
			URL:      u,
		})
	}

	return out
}

// parseSeriesDetail extracts the detail of a single series from its page.
func parseSeriesDetail(html []byte, titleNo int, genre, slug string) (*Series, error) {
	body := string(html)

	title := ""
	if m := reSeriesTitle.FindStringSubmatch(body); m != nil {
		title = stripTags(m[1])
	}
	if title == "" {
		return nil, ErrNotFound
	}

	author := ""
	if m := reSeriesAuthor.FindStringSubmatch(body); m != nil {
		author = stripTags(m[1])
	}

	synopsis := ""
	if m := reSeriesSynop.FindStringSubmatch(body); m != nil {
		synopsis = stripTags(m[1])
	}

	g := genre
	if g == "" {
		if m := reSeriesGenre.FindStringSubmatch(body); m != nil {
			g = strings.ToLower(strings.TrimSpace(stripTags(m[1])))
		}
	}

	likes := ""
	if m := reSeriesLikes.FindStringSubmatch(body); m != nil {
		likes = stripTags(m[1])
	}

	rating := ""
	if m := reSeriesRating.FindStringSubmatch(body); m != nil {
		rating = stripTags(m[1])
	}

	thumb := ""
	if m := reSeriesThumb.FindStringSubmatch(body); m != nil {
		thumb = m[1]
	}

	// Fallback: try to find title_no in page if not provided.
	if titleNo == 0 {
		if m := reTitleNo.FindStringSubmatch(body); m != nil {
			titleNo, _ = strconv.Atoi(m[1])
		}
	}

	u := ""
	if slug != "" && g != "" && titleNo > 0 {
		u = SeriesURL(g, slug, titleNo)
	}

	return &Series{
		ID:       titleNo,
		Title:    title,
		Author:   author,
		Genre:    g,
		Slug:     slug,
		Likes:    likes,
		Rating:   rating,
		Synopsis: synopsis,
		ThumbURL: thumb,
		URL:      u,
	}, nil
}

// parseEpisodeList extracts episodes from an episode list page.
func parseEpisodeList(html []byte, seriesID int) []Episode {
	body := string(html)
	var out []Episode

	for _, m := range reEpisodeRow.FindAllStringSubmatch(body, -1) {
		epNoStr, row := m[1], m[2]
		epNo, _ := strconv.Atoi(epNoStr)
		if epNo == 0 {
			continue
		}

		title := ""
		if t := reEpTitle.FindStringSubmatch(row); t != nil {
			title = stripTags(t[1])
		}
		if title == "" {
			continue
		}

		likes := ""
		if l := reEpLikes.FindStringSubmatch(row); l != nil {
			likes = stripTags(l[1])
		}

		date := ""
		if d := reEpDate.FindStringSubmatch(row); d != nil {
			date = stripTags(d[1])
		}

		epURL := ""
		if u := reEpURL.FindStringSubmatch(row); u != nil {
			epURL = u[1]
			if !strings.HasPrefix(epURL, "http") {
				epURL = BaseURL + epURL
			}
		}

		out = append(out, Episode{
			SeriesID:  seriesID,
			EpisodeNo: epNo,
			Title:     title,
			Likes:     likes,
			Date:      date,
			URL:       epURL,
		})
	}

	return out
}

// slugFromURL extracts the series slug from a webtoons.com URL.
// E.g. ".../en/romance/lore-olympus/list?title_no=1320" -> "lore-olympus".
func slugFromURL(rawURL string) string {
	m := reSlugInCard.FindStringSubmatch(rawURL)
	if m != nil {
		return m[1]
	}
	return ""
}

// genreFromURL extracts the genre from a webtoons.com URL.
func genreFromURL(rawURL string) string {
	m := reGenreInCard.FindStringSubmatch(rawURL)
	if m != nil {
		return m[1]
	}
	return ""
}

// titleNoFromURL extracts the title_no from a webtoons.com URL.
func titleNoFromURL(rawURL string) int {
	m := reTitleNo.FindStringSubmatch(rawURL)
	if m != nil {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}
