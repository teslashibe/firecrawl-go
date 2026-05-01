package firecrawl

import (
	"context"
	"fmt"
	"strings"
)

// Format names accepted by the Firecrawl scrape and search endpoints. The
// API also accepts object-form formats (e.g. JSON extraction with a schema)
// but this client deliberately exposes only the simple string forms.
const (
	FormatMarkdown   = "markdown"
	FormatHTML       = "html"
	FormatRawHTML    = "rawHtml"
	FormatLinks      = "links"
	FormatImages     = "images"
	FormatScreenshot = "screenshot"
	FormatSummary    = "summary"
)

// ScrapeOptions controls a single Scrape call. The zero value is valid and
// requests markdown of the main content with default 60s timeout. All fields
// are optional.
type ScrapeOptions struct {
	// Formats the API should include in the response. Defaults to ["markdown"].
	Formats []string `json:"formats,omitempty"`

	// OnlyMainContent excludes nav/header/footer boilerplate. Defaults to true
	// on the API; this client mirrors that default.
	OnlyMainContent *bool `json:"onlyMainContent,omitempty"`

	// IncludeTags / ExcludeTags are CSS selectors applied before markdown
	// generation.
	IncludeTags []string `json:"includeTags,omitempty"`
	ExcludeTags []string `json:"excludeTags,omitempty"`

	// WaitFor delays scraping by this many milliseconds, in addition to
	// Firecrawl's smart wait.
	WaitFor int `json:"waitFor,omitempty"`

	// Timeout in milliseconds (1000–300000). Default 60000.
	Timeout int `json:"timeout,omitempty"`

	// MaxAge of the cached version (ms) that is acceptable. Default 172800000
	// (2 days). Set to 0 to force a fresh scrape.
	MaxAge *int `json:"maxAge,omitempty"`

	// Mobile emulates a mobile device.
	Mobile *bool `json:"mobile,omitempty"`

	// BlockAds enables ad/cookie-popup blocking. API default true.
	BlockAds *bool `json:"blockAds,omitempty"`

	// Location pins the scrape to a country/language pair.
	Location *Location `json:"location,omitempty"`

	// Proxy selects basic | enhanced | auto.
	Proxy string `json:"proxy,omitempty"`

	// RemoveBase64Images strips inline base64 images from markdown output.
	// API default true.
	RemoveBase64Images *bool `json:"removeBase64Images,omitempty"`
}

// Location is a geo/language pair for the scrape proxy.
type Location struct {
	Country   string   `json:"country,omitempty"`
	Languages []string `json:"languages,omitempty"`
}

// ScrapeOption is a functional option for [Client.Scrape].
type ScrapeOption func(*ScrapeOptions)

// WithFormats sets the list of output formats (e.g. "markdown", "html", "links",
// "summary"). Replaces any previously-set formats.
func WithFormats(formats ...string) ScrapeOption {
	return func(o *ScrapeOptions) { o.Formats = formats }
}

// WithOnlyMainContent toggles the boilerplate filter.
func WithOnlyMainContent(b bool) ScrapeOption {
	return func(o *ScrapeOptions) { o.OnlyMainContent = &b }
}

// WithIncludeTags restricts output to these CSS selectors.
func WithIncludeTags(tags ...string) ScrapeOption {
	return func(o *ScrapeOptions) { o.IncludeTags = tags }
}

// WithExcludeTags removes these CSS selectors from the output.
func WithExcludeTags(tags ...string) ScrapeOption {
	return func(o *ScrapeOptions) { o.ExcludeTags = tags }
}

// WithWaitFor adds an extra wait (milliseconds) before content extraction.
func WithWaitFor(ms int) ScrapeOption {
	return func(o *ScrapeOptions) { o.WaitFor = ms }
}

// WithTimeout sets the per-request timeout in milliseconds (1000–300000).
func WithTimeout(ms int) ScrapeOption {
	return func(o *ScrapeOptions) { o.Timeout = ms }
}

// WithMaxAge sets the cache freshness window in milliseconds. 0 forces a
// fresh scrape.
func WithMaxAge(ms int) ScrapeOption {
	return func(o *ScrapeOptions) { o.MaxAge = &ms }
}

// WithMobile emulates a mobile device.
func WithMobile(b bool) ScrapeOption {
	return func(o *ScrapeOptions) { o.Mobile = &b }
}

// WithBlockAds toggles ad/cookie-popup blocking.
func WithBlockAds(b bool) ScrapeOption {
	return func(o *ScrapeOptions) { o.BlockAds = &b }
}

// WithLocation pins the scrape to a country and (optionally) preferred languages.
func WithLocation(country string, languages ...string) ScrapeOption {
	return func(o *ScrapeOptions) {
		o.Location = &Location{Country: country, Languages: languages}
	}
}

// WithProxy selects "basic", "enhanced", or "auto".
func WithProxy(kind string) ScrapeOption {
	return func(o *ScrapeOptions) { o.Proxy = kind }
}

// ScrapeMetadata is the metadata block returned alongside scraped content.
type ScrapeMetadata struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Language    string `json:"language,omitempty"`
	SourceURL   string `json:"sourceURL,omitempty"`
	URL         string `json:"url,omitempty"`
	StatusCode  int    `json:"statusCode,omitempty"`
	Error       string `json:"error,omitempty"`
}

// ScrapeResult is the unwrapped payload of a successful Scrape call. Fields
// are populated only when the corresponding format was requested.
type ScrapeResult struct {
	Markdown   string         `json:"markdown,omitempty"`
	HTML       string         `json:"html,omitempty"`
	RawHTML    string         `json:"rawHtml,omitempty"`
	Links      []string       `json:"links,omitempty"`
	Images     []string       `json:"images,omitempty"`
	Screenshot string         `json:"screenshot,omitempty"`
	Summary    string         `json:"summary,omitempty"`
	Metadata   ScrapeMetadata `json:"metadata,omitempty"`
	Warning    string         `json:"warning,omitempty"`
}

// scrapeEnvelope is the wire shape of /v2/scrape.
type scrapeEnvelope struct {
	Success bool         `json:"success"`
	Data    ScrapeResult `json:"data"`
	Warning string       `json:"warning,omitempty"`
}

// scrapeRequest is the wire shape sent to /v2/scrape. It embeds ScrapeOptions
// flat and adds the URL.
type scrapeRequest struct {
	URL string `json:"url"`
	ScrapeOptions
}

// Scrape extracts content from a single URL.
//
// By default returns markdown of the main content. Use [WithFormats] to
// request additional shapes.
//
//	doc, err := c.Scrape(ctx, "https://firecrawl.dev",
//	    firecrawl.WithFormats(firecrawl.FormatMarkdown, firecrawl.FormatLinks))
func (c *Client) Scrape(ctx context.Context, url string, opts ...ScrapeOption) (*ScrapeResult, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil, fmt.Errorf("%w: url must not be empty", ErrInvalidParams)
	}

	o := ScrapeOptions{}
	for _, opt := range opts {
		opt(&o)
	}

	body := scrapeRequest{URL: url, ScrapeOptions: o}

	var env scrapeEnvelope
	if err := c.post(ctx, "/v2/scrape", body, &env); err != nil {
		return nil, err
	}
	if !env.Success {
		return nil, fmt.Errorf("%w: api returned success=false", ErrRequestFailed)
	}
	if env.Warning != "" {
		env.Data.Warning = env.Warning
	}
	return &env.Data, nil
}
