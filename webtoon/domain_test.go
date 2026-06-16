package webtoon_test

import (
	"strings"
	"testing"

	"github.com/tamnd/webtoon-cli/webtoon"
)

func TestDomainInfoScheme(t *testing.T) {
	info := webtoon.Domain{}.Info()
	if info.Scheme != "webtoon" {
		t.Errorf("Scheme = %q, want webtoon", info.Scheme)
	}
	if info.Identity.Binary != "webtoon" {
		t.Errorf("Binary = %q, want webtoon", info.Identity.Binary)
	}
	if len(info.Hosts) == 0 {
		t.Error("Hosts is empty")
	}
}

func TestClassifyWebtoonURL(t *testing.T) {
	d := webtoon.Domain{}
	uriType, id, err := d.Classify("https://www.webtoons.com/en/romance/lore-olympus/list?title_no=1320")
	if err != nil {
		t.Fatal(err)
	}
	if uriType != "series" {
		t.Errorf("type = %q, want series", uriType)
	}
	if id != "1320" {
		t.Errorf("id = %q, want 1320", id)
	}
}

func TestClassifyBareID(t *testing.T) {
	d := webtoon.Domain{}
	uriType, id, err := d.Classify("1320")
	if err != nil {
		t.Fatal(err)
	}
	if uriType != "series" {
		t.Errorf("type = %q, want series", uriType)
	}
	if id != "1320" {
		t.Errorf("id = %q, want 1320", id)
	}
}

func TestClassifyEmptyInput(t *testing.T) {
	d := webtoon.Domain{}
	_, _, err := d.Classify("")
	if err == nil {
		t.Error("expected error for empty input")
	}
}

func TestClassifyUnrecognized(t *testing.T) {
	d := webtoon.Domain{}
	_, _, err := d.Classify("lore-olympus")
	if err == nil {
		t.Error("expected error for non-numeric non-URL input")
	}
}

func TestLocateSeries(t *testing.T) {
	d := webtoon.Domain{}
	u, err := d.Locate("series", "1320")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(u, "1320") {
		t.Errorf("URL = %q, does not contain 1320", u)
	}
}

func TestLocateUnknownType(t *testing.T) {
	d := webtoon.Domain{}
	_, err := d.Locate("unknown", "1320")
	if err == nil {
		t.Error("expected error for unknown type")
	}
}

func TestSeriesURLFormat(t *testing.T) {
	u := webtoon.SeriesURL("romance", "lore-olympus", 1320)
	want := "https://www.webtoons.com/en/romance/lore-olympus/list?title_no=1320"
	if u != want {
		t.Errorf("SeriesURL = %q, want %q", u, want)
	}
}

func TestSearchURLFormat(t *testing.T) {
	u := webtoon.SearchURL("tower of god")
	if !strings.Contains(u, "keyword=") {
		t.Errorf("SearchURL = %q, missing keyword param", u)
	}
	if !strings.Contains(u, "tower") {
		t.Errorf("SearchURL = %q, missing query term", u)
	}
}

func TestGenreListURLFormat(t *testing.T) {
	u := webtoon.GenreListURL("fantasy")
	if !strings.Contains(u, "fantasy") {
		t.Errorf("GenreListURL = %q, missing genre", u)
	}
}

func TestEpisodeListURLFormat(t *testing.T) {
	u := webtoon.EpisodeListURL("romance", "lore-olympus", 1320, 2)
	if !strings.Contains(u, "title_no=1320") {
		t.Errorf("EpisodeListURL = %q, missing title_no", u)
	}
	if !strings.Contains(u, "page=2") {
		t.Errorf("EpisodeListURL = %q, missing page", u)
	}
}

func TestKnownGenres(t *testing.T) {
	if len(webtoon.KnownGenres) == 0 {
		t.Error("KnownGenres is empty")
	}
	found := false
	for _, g := range webtoon.KnownGenres {
		if g == "romance" {
			found = true
			break
		}
	}
	if !found {
		t.Error("KnownGenres does not include romance")
	}
}
