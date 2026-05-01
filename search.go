package firecrawl

import (
	"context"
	"fmt"
	"strings"
)

// Search source names. Pass via [WithSources] to control which result arrays
// the API returns.
const (
	SourceWeb    = "web"
	SourceNews   = "news"
	SourceImages = "images"
)

// Search category names — restrict results to a content kind.
const (
	CategoryGitHub   = "github"
	CategoryResearch = "research"
	CategoryPDF      = "pdf"
)

// SearchOptions controls a single Search call. The zero value is valid and
// returns up to 10 web results.
type SearchOptions struct {
	// Limit caps the number of results per source (default 10, max 100).
	Limit int `json:"limit,omitempty"`

	// Sources controls which result arrays the API returns. Defaults to
	// ["web"]. Allowed: "web", "news", "images".
	Sources []string `json:"-"`

	// Categories filters by content kind. Allowed: "github", "research", "pdf".
	Categories []string `json:"-"`

	// IncludeDomains / ExcludeDomains restrict results to / from the given
	// hostnames. Mutually exclusive at the API level.
	IncludeDomains []string `json:"includeDomains,omitempty"`
	ExcludeDomains []string `json:"excludeDomains,omitempty"`

	// TBS is the time-based search filter, e.g. "qdr:d" (past day),
	// "qdr:w" (past week), "qdr:m" (past month), "qdr:y" (past year),
	// "sbd:1" (sort by date), or a custom "cdr:1,cd_min:MM/DD/YYYY,cd_max:MM/DD/YYYY".
	TBS string `json:"tbs,omitempty"`

	// Location is a free-form geo string, e.g. "Germany" or
	// "San Francisco,California,United States".
	Location string `json:"location,omitempty"`

	// Country is an ISO country code (e.g. "US", "DE"). Default "US".
	Country string `json:"country,omitempty"`

	// Timeout in milliseconds. Default 60000.
	Timeout int `json:"timeout,omitempty"`

	// IgnoreInvalidURLs drops results whose URLs are unsuitable for downstream
	// Firecrawl endpoints.
	IgnoreInvalidURLs *bool `json:"ignoreInvalidURLs,omitempty"`

	// ScrapeOptions, when set, asks Firecrawl to also scrape every result and
	// return its content inline. Set Formats to e.g. ["markdown"] to populate
	// Markdown fields on each result.
	ScrapeOptions *ScrapeOptions `json:"scrapeOptions,omitempty"`
}

// SearchOption is a functional option for [Client.Search].
type SearchOption func(*SearchOptions)

// WithLimit sets the per-source result cap.
func WithLimit(n int) SearchOption {
	return func(o *SearchOptions) { o.Limit = n }
}

// WithSources sets the result kinds to include (any of "web", "news", "images").
func WithSources(sources ...string) SearchOption {
	return func(o *SearchOptions) { o.Sources = sources }
}

// WithCategories filters results by content kind.
func WithCategories(categories ...string) SearchOption {
	return func(o *SearchOptions) { o.Categories = categories }
}

// WithIncludeDomains restricts results to these hostnames.
func WithIncludeDomains(domains ...string) SearchOption {
	return func(o *SearchOptions) { o.IncludeDomains = domains }
}

// WithExcludeDomains drops results from these hostnames.
func WithExcludeDomains(domains ...string) SearchOption {
	return func(o *SearchOptions) { o.ExcludeDomains = domains }
}

// WithTBS sets the time-based search filter (see [SearchOptions.TBS]).
func WithTBS(tbs string) SearchOption {
	return func(o *SearchOptions) { o.TBS = tbs }
}

// WithSearchLocation sets the free-form location string.
func WithSearchLocation(loc string) SearchOption {
	return func(o *SearchOptions) { o.Location = loc }
}

// WithCountry sets the ISO country code (e.g. "US", "DE").
func WithCountry(code string) SearchOption {
	return func(o *SearchOptions) { o.Country = code }
}

// WithSearchTimeout sets the per-request timeout in milliseconds.
func WithSearchTimeout(ms int) SearchOption {
	return func(o *SearchOptions) { o.Timeout = ms }
}

// WithSearchScrape asks Firecrawl to scrape every result and return its
// content inline using the given formats. Equivalent to
// WithSearchScrapeOptions(&ScrapeOptions{Formats: formats}).
func WithSearchScrape(formats ...string) SearchOption {
	return func(o *SearchOptions) {
		if len(formats) == 0 {
			formats = []string{FormatMarkdown}
		}
		o.ScrapeOptions = &ScrapeOptions{Formats: formats}
	}
}

// WithSearchScrapeOptions attaches arbitrary scrape options to apply to each
// result. Pass nil to disable scraping (the default).
func WithSearchScrapeOptions(s *ScrapeOptions) SearchOption {
	return func(o *SearchOptions) { o.ScrapeOptions = s }
}

// WebResult is a single web search hit, optionally enriched with scraped content.
type WebResult struct {
	URL         string         `json:"url"`
	Title       string         `json:"title,omitempty"`
	Description string         `json:"description,omitempty"`
	Category    string         `json:"category,omitempty"`
	Position    int            `json:"position,omitempty"`
	Markdown    string         `json:"markdown,omitempty"`
	HTML        string         `json:"html,omitempty"`
	RawHTML     string         `json:"rawHtml,omitempty"`
	Links       []string       `json:"links,omitempty"`
	Screenshot  string         `json:"screenshot,omitempty"`
	Summary     string         `json:"summary,omitempty"`
	Metadata    ScrapeMetadata `json:"metadata,omitempty"`
}

// NewsResult is a single news search hit.
type NewsResult struct {
	URL      string `json:"url"`
	Title    string `json:"title,omitempty"`
	Snippet  string `json:"snippet,omitempty"`
	Date     string `json:"date,omitempty"`
	ImageURL string `json:"imageUrl,omitempty"`
	Position int    `json:"position,omitempty"`
	Markdown string `json:"markdown,omitempty"`
}

// ImageResult is a single image search hit.
type ImageResult struct {
	URL         string `json:"url"`
	Title       string `json:"title,omitempty"`
	ImageURL    string `json:"imageUrl,omitempty"`
	ImageWidth  int    `json:"imageWidth,omitempty"`
	ImageHeight int    `json:"imageHeight,omitempty"`
	Position    int    `json:"position,omitempty"`
}

// SearchResult is the unwrapped payload of a successful Search call.
type SearchResult struct {
	Web         []WebResult   `json:"web,omitempty"`
	News        []NewsResult  `json:"news,omitempty"`
	Images      []ImageResult `json:"images,omitempty"`
	Warning     string        `json:"warning,omitempty"`
	ID          string        `json:"id,omitempty"`
	CreditsUsed int           `json:"creditsUsed,omitempty"`
}

// typedTag serialises as {"type": "x"} since the search API expects
// discriminated objects, not bare strings, for sources and categories.
type typedTag struct {
	Type string `json:"type"`
}

// Search runs a web search, optionally scraping each result inline.
//
//	res, err := c.Search(ctx, "firecrawl",
//	    firecrawl.WithLimit(5),
//	    firecrawl.WithSearchScrape(firecrawl.FormatMarkdown))
//
// Returned arrays are populated only for the sources requested (default: web).
func (c *Client) Search(ctx context.Context, query string, opts ...SearchOption) (*SearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("%w: query must not be empty", ErrInvalidParams)
	}

	o := SearchOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	body := map[string]any{"query": query}
	if o.Limit > 0 {
		body["limit"] = o.Limit
	}
	if len(o.Sources) > 0 {
		tags := make([]typedTag, 0, len(o.Sources))
		for _, s := range o.Sources {
			tags = append(tags, typedTag{Type: s})
		}
		body["sources"] = tags
	}
	if len(o.Categories) > 0 {
		tags := make([]typedTag, 0, len(o.Categories))
		for _, ct := range o.Categories {
			tags = append(tags, typedTag{Type: ct})
		}
		body["categories"] = tags
	}
	if len(o.IncludeDomains) > 0 {
		body["includeDomains"] = o.IncludeDomains
	}
	if len(o.ExcludeDomains) > 0 {
		body["excludeDomains"] = o.ExcludeDomains
	}
	if o.TBS != "" {
		body["tbs"] = o.TBS
	}
	if o.Location != "" {
		body["location"] = o.Location
	}
	if o.Country != "" {
		body["country"] = o.Country
	}
	if o.Timeout > 0 {
		body["timeout"] = o.Timeout
	}
	if o.IgnoreInvalidURLs != nil {
		body["ignoreInvalidURLs"] = *o.IgnoreInvalidURLs
	}
	if o.ScrapeOptions != nil {
		body["scrapeOptions"] = o.ScrapeOptions
	}

	var env struct {
		Success     bool         `json:"success"`
		Data        SearchResult `json:"data"`
		Warning     string       `json:"warning,omitempty"`
		ID          string       `json:"id,omitempty"`
		CreditsUsed int          `json:"creditsUsed,omitempty"`
	}
	if err := c.post(ctx, "/v2/search", body, &env); err != nil {
		return nil, err
	}
	if !env.Success {
		return nil, fmt.Errorf("%w: api returned success=false", ErrRequestFailed)
	}
	res := env.Data
	res.Warning = env.Warning
	res.ID = env.ID
	res.CreditsUsed = env.CreditsUsed
	return &res, nil
}
