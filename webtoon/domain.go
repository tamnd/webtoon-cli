package webtoon

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes webtoon as a kit Domain: a driver that a multi-domain host
// (ant) enables with a single blank import,
//
//	import _ "github.com/tamnd/webtoon-cli/webtoon"
func init() { kit.Register(Domain{}) }

// Domain is the webtoon driver. It carries no state; the per-run client is
// built by the factory Register hands kit.
type Domain struct{}

// Info describes the scheme, hostnames, and identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme:  "webtoon",
		Aliases: []string{"wt"},
		Hosts:   []string{Host, "www.webtoons.com"},
		Identity: kit.Identity{
			Binary: "webtoon",
			Short:  "Browse LINE Webtoon series and episodes",
			Long: `webtoon turns webtoons.com into a fast, scriptable command line.

Read genre rankings, search titles, inspect a series, and list episodes
directly from the web without an API key. Output is structured JSONL.

Quick start:
  webtoon top                          top 20 series in romance genre
  webtoon top --genre fantasy          top series in fantasy
  webtoon search "tower of god"        search by title
  webtoon series --id 1320             series detail (Lore Olympus)
  webtoon episodes --id 1320           all episodes of series 1320`,
			Site: Host,
			Repo: "https://github.com/tamnd/webtoon-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "top",
		Group:   "list",
		Summary: "List top-ranked series for a genre",
	}, listTop)

	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "read",
		Summary: "Search series by title keyword",
		Args:    []kit.Arg{{Name: "query", Help: "title search terms", Variadic: true}},
	}, searchSeries)

	kit.Handle(app, kit.OpMeta{
		Name:     "series",
		Group:    "read",
		Single:   true,
		Resolver: true,
		URIType:  "series",
		Summary:  "Fetch a series detail page",
		Args:     []kit.Arg{{Name: "ref", Help: "webtoons.com URL or title_no"}},
	}, getSeries)

	kit.Handle(app, kit.OpMeta{
		Name:    "episodes",
		Group:   "read",
		Summary: "List episodes for a series",
		Args:    []kit.Arg{{Name: "ref", Help: "webtoons.com URL or title_no"}},
	}, listEpisodes)
}

// newClient builds the Client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- input structs ---

type topInput struct {
	Genre  string  `kit:"flag" help:"genre slug (romance,fantasy,action,...)" default:"romance"`
	Limit  int     `kit:"flag,inherit" help:"max results" default:"20"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query  []string `kit:"arg,variadic" help:"search terms"`
	Limit  int      `kit:"flag,inherit" help:"max results" default:"20"`
	Client *Client  `kit:"inject"`
}

type seriesInput struct {
	Ref    string  `kit:"arg" help:"webtoons.com URL or title_no"`
	Client *Client `kit:"inject"`
}

type episodesInput struct {
	Ref   string  `kit:"arg" help:"webtoons.com URL or title_no"`
	Page  int     `kit:"flag" help:"episode list page (1-based)" default:"1"`
	Limit int     `kit:"flag,inherit" help:"max results" default:"20"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func listTop(ctx context.Context, in topInput, emit func(Series) error) error {
	series, err := in.Client.ListTop(ctx, in.Genre, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, s := range series {
		if err := emit(s); err != nil {
			return err
		}
	}
	return nil
}

func searchSeries(ctx context.Context, in searchInput, emit func(Series) error) error {
	query := strings.Join(in.Query, " ")
	if query == "" {
		return errs.Usage("webtoon search: query required")
	}
	series, err := in.Client.SearchSeries(ctx, query, in.Limit)
	if err != nil {
		return mapErr(err)
	}
	for _, s := range series {
		if err := emit(s); err != nil {
			return err
		}
	}
	return nil
}

func getSeries(ctx context.Context, in seriesInput, emit func(*Series) error) error {
	genre, slug, titleNo := parseSeriesRef(in.Ref)
	s, err := in.Client.GetSeries(ctx, genre, slug, titleNo)
	if err != nil {
		return mapErr(err)
	}
	return emit(s)
}

func listEpisodes(ctx context.Context, in episodesInput, emit func(Episode) error) error {
	genre, slug, titleNo := parseSeriesRef(in.Ref)
	if titleNo <= 0 {
		return errs.Usage("webtoon episodes: expected a webtoons.com URL or numeric title_no, got %q", in.Ref)
	}
	episodes, err := in.Client.ListEpisodes(ctx, genre, slug, titleNo, in.Page)
	if err != nil {
		return mapErr(err)
	}
	n := 0
	for _, ep := range episodes {
		if in.Limit > 0 && n >= in.Limit {
			break
		}
		if err := emit(ep); err != nil {
			return err
		}
		n++
	}
	return nil
}

// --- Resolver ---

// Classify turns any accepted input into the canonical (uriType, id).
func (Domain) Classify(input string) (uriType, id string, err error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", "", errs.Usage("webtoon: empty input")
	}

	// webtoons.com URL
	if strings.Contains(input, "webtoons.com") {
		titleNo := titleNoFromURL(input)
		if titleNo > 0 {
			return "series", strconv.Itoa(titleNo), nil
		}
	}

	// bare numeric id
	if n, nerr := strconv.Atoi(strings.TrimSpace(input)); nerr == nil && n > 0 {
		return "series", strconv.Itoa(n), nil
	}

	return "", "", errs.Usage("webtoon: unrecognized reference %q", input)
}

// Locate returns the canonical URL for a (uriType, id).
func (Domain) Locate(uriType, id string) (string, error) {
	if uriType != "series" {
		return "", errs.Usage("webtoon has no resource type %q", uriType)
	}
	return fmt.Sprintf("%s/en/search?keyword=&title_no=%s", BaseURL, id), nil
}

// --- helpers ---

// parseSeriesRef extracts genre, slug, and titleNo from a webtoons.com URL
// or a bare numeric ID.
func parseSeriesRef(ref string) (genre, slug string, titleNo int) {
	ref = strings.TrimSpace(ref)

	// webtoons.com URL
	if strings.Contains(ref, "webtoons.com") {
		genre = genreFromURL(ref)
		slug = slugFromURL(ref)
		titleNo = titleNoFromURL(ref)
		return
	}

	// plain URL path: /en/<genre>/<slug>/list?title_no=<n>
	if strings.HasPrefix(ref, "/") || strings.Contains(ref, "/en/") {
		if u, err := url.Parse("https://www.webtoons.com" + ref); err == nil {
			genre = genreFromURL(u.String())
			slug = slugFromURL(u.String())
			titleNo = titleNoFromURL(u.String())
			return
		}
	}

	// bare numeric
	if n, err := strconv.Atoi(ref); err == nil {
		titleNo = n
		return
	}

	return
}

// mapErr converts library errors into kit error kinds.
func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrNotFound) {
		return errs.NotFound("%s", err.Error())
	}
	if errors.Is(err, ErrBlocked) {
		return errs.RateLimited("%s", err.Error())
	}
	return err
}
