package mcp

import (
	"context"

	firecrawl "github.com/teslashibe/firecrawl-go"
	"github.com/teslashibe/mcptool"
)

// SearchInput is the typed input for firecrawl_web_search.
type SearchInput struct {
	Query          string   `json:"query" jsonschema:"description=search query (max 500 chars); supports operators like site: filetype: intitle: inurl:,required"`
	Limit          int      `json:"limit,omitempty" jsonschema:"description=results per source; default 10,minimum=1,maximum=100"`
	Sources        []string `json:"sources,omitempty" jsonschema:"description=which arrays to populate; any of web|news|images; default web"`
	Categories     []string `json:"categories,omitempty" jsonschema:"description=restrict to a content kind; any of github|research|pdf"`
	IncludeDomains []string `json:"include_domains,omitempty" jsonschema:"description=restrict results to these hostnames; mutually exclusive with exclude_domains"`
	ExcludeDomains []string `json:"exclude_domains,omitempty" jsonschema:"description=drop results from these hostnames; mutually exclusive with include_domains"`
	TBS            string   `json:"tbs,omitempty" jsonschema:"description=time-based filter; predefined ranges qdr:h|qdr:d|qdr:w|qdr:m|qdr:y or sort by date sbd:1"`
	Location       string   `json:"location,omitempty" jsonschema:"description=free-form location for geo-targeting e.g. Germany"`
	Country        string   `json:"country,omitempty" jsonschema:"description=ISO country code for geo-targeting e.g. US or DE; pair with location for best results"`
	TimeoutMs      int      `json:"timeout_ms,omitempty" jsonschema:"description=request timeout in ms; default 60000,minimum=1000"`

	ScrapeFormats         []string `json:"scrape_formats,omitempty" jsonschema:"description=if set: also scrape every result and return inline content in these formats; any of markdown|html|rawHtml|links|summary"`
	ScrapeOnlyMainContent *bool    `json:"scrape_only_main_content,omitempty" jsonschema:"description=when scrape_formats is set: strip nav/header/footer boilerplate; default true"`
}

func searchHandler(ctx context.Context, c *firecrawl.Client, in SearchInput) (any, error) {
	opts := []firecrawl.SearchOption{}
	if in.Limit > 0 {
		opts = append(opts, firecrawl.WithLimit(in.Limit))
	}
	if len(in.Sources) > 0 {
		opts = append(opts, firecrawl.WithSources(in.Sources...))
	}
	if len(in.Categories) > 0 {
		opts = append(opts, firecrawl.WithCategories(in.Categories...))
	}
	if len(in.IncludeDomains) > 0 {
		opts = append(opts, firecrawl.WithIncludeDomains(in.IncludeDomains...))
	}
	if len(in.ExcludeDomains) > 0 {
		opts = append(opts, firecrawl.WithExcludeDomains(in.ExcludeDomains...))
	}
	if in.TBS != "" {
		opts = append(opts, firecrawl.WithTBS(in.TBS))
	}
	if in.Location != "" {
		opts = append(opts, firecrawl.WithSearchLocation(in.Location))
	}
	if in.Country != "" {
		opts = append(opts, firecrawl.WithCountry(in.Country))
	}
	if in.TimeoutMs > 0 {
		opts = append(opts, firecrawl.WithSearchTimeout(in.TimeoutMs))
	}
	if len(in.ScrapeFormats) > 0 {
		so := &firecrawl.ScrapeOptions{Formats: in.ScrapeFormats}
		if in.ScrapeOnlyMainContent != nil {
			so.OnlyMainContent = in.ScrapeOnlyMainContent
		}
		opts = append(opts, firecrawl.WithSearchScrapeOptions(so))
	}
	return c.Search(ctx, in.Query, opts...)
}

var searchTools = []mcptool.Tool{
	mcptool.Define[*firecrawl.Client, SearchInput](
		"firecrawl_web_search",
		"Search the web (and optionally scrape each result inline as markdown)",
		"Search",
		searchHandler,
	),
}
