package mcp

import (
	"context"

	firecrawl "github.com/teslashibe/firecrawl-go"
	"github.com/teslashibe/mcptool"
)

// ScrapeInput is the typed input for firecrawl_web_scrape.
type ScrapeInput struct {
	URL             string   `json:"url" jsonschema:"description=URL to scrape (must include scheme),required"`
	Formats         []string `json:"formats,omitempty" jsonschema:"description=output formats; any of markdown|html|rawHtml|links|images|screenshot|summary; default markdown"`
	OnlyMainContent *bool    `json:"only_main_content,omitempty" jsonschema:"description=strip nav/header/footer boilerplate; default true"`
	IncludeTags     []string `json:"include_tags,omitempty" jsonschema:"description=CSS selectors to include in output"`
	ExcludeTags     []string `json:"exclude_tags,omitempty" jsonschema:"description=CSS selectors to exclude from output"`
	WaitForMs       int      `json:"wait_for_ms,omitempty" jsonschema:"description=extra delay in ms before extracting content,minimum=0"`
	TimeoutMs       int      `json:"timeout_ms,omitempty" jsonschema:"description=request timeout in ms; range 1000-300000,minimum=1000,maximum=300000"`
	MaxAgeMs        *int     `json:"max_age_ms,omitempty" jsonschema:"description=acceptable cache age in ms; 0 forces a fresh scrape,minimum=0"`
	Mobile          *bool    `json:"mobile,omitempty" jsonschema:"description=emulate a mobile device"`
	Country         string   `json:"country,omitempty" jsonschema:"description=ISO 3166-1 alpha-2 country code for proxy/locale e.g. US or DE"`
	Languages       []string `json:"languages,omitempty" jsonschema:"description=preferred Accept-Language values in priority order"`
	Proxy           string   `json:"proxy,omitempty" jsonschema:"description=proxy mode; one of basic|enhanced|auto"`
}

func scrapeHandler(ctx context.Context, c *firecrawl.Client, in ScrapeInput) (any, error) {
	opts := []firecrawl.ScrapeOption{}
	if len(in.Formats) > 0 {
		opts = append(opts, firecrawl.WithFormats(in.Formats...))
	}
	if in.OnlyMainContent != nil {
		opts = append(opts, firecrawl.WithOnlyMainContent(*in.OnlyMainContent))
	}
	if len(in.IncludeTags) > 0 {
		opts = append(opts, firecrawl.WithIncludeTags(in.IncludeTags...))
	}
	if len(in.ExcludeTags) > 0 {
		opts = append(opts, firecrawl.WithExcludeTags(in.ExcludeTags...))
	}
	if in.WaitForMs > 0 {
		opts = append(opts, firecrawl.WithWaitFor(in.WaitForMs))
	}
	if in.TimeoutMs > 0 {
		opts = append(opts, firecrawl.WithTimeout(in.TimeoutMs))
	}
	if in.MaxAgeMs != nil {
		opts = append(opts, firecrawl.WithMaxAge(*in.MaxAgeMs))
	}
	if in.Mobile != nil {
		opts = append(opts, firecrawl.WithMobile(*in.Mobile))
	}
	if in.Country != "" || len(in.Languages) > 0 {
		opts = append(opts, firecrawl.WithLocation(in.Country, in.Languages...))
	}
	if in.Proxy != "" {
		opts = append(opts, firecrawl.WithProxy(in.Proxy))
	}
	return c.Scrape(ctx, in.URL, opts...)
}

var scrapeTools = []mcptool.Tool{
	mcptool.Define[*firecrawl.Client, ScrapeInput](
		"firecrawl_web_scrape",
		"Scrape a single URL and return clean markdown (and optionally HTML/links/summary)",
		"Scrape",
		scrapeHandler,
	),
}
