# firecrawl-go

Tiny Go client for the [Firecrawl](https://docs.firecrawl.dev/introduction) v2 API. Stdlib-only, two methods: `Search` and `Scrape`.

```bash
go get github.com/teslashibe/firecrawl-go
```

## Quick start

```go
import (
    "context"
    "fmt"
    "os"

    firecrawl "github.com/teslashibe/firecrawl-go"
)

c, _ := firecrawl.New(os.Getenv("FIRECRAWL_API_KEY"))
ctx := context.Background()

doc, _ := c.Scrape(ctx, "https://docs.firecrawl.dev/introduction")
fmt.Println(doc.Markdown)

res, _ := c.Search(ctx, "firecrawl", firecrawl.WithLimit(5))
for _, r := range res.Web {
    fmt.Println(r.Title, "-", r.URL)
}

res, _ = c.Search(ctx, "firecrawl",
    firecrawl.WithLimit(3),
    firecrawl.WithSearchScrape(firecrawl.FormatMarkdown),
)
```

## Authentication

Pass your API key (the `fc-...` value from [firecrawl.dev/app/api-keys](https://www.firecrawl.dev/app/api-keys)) to `firecrawl.New`. It is sent as `Authorization: Bearer <apiKey>`.

```bash
export FIRECRAWL_API_KEY="fc-..."
```

## Scrape

```go
doc, err := c.Scrape(ctx, "https://example.com",
    firecrawl.WithFormats(firecrawl.FormatMarkdown, firecrawl.FormatLinks, firecrawl.FormatSummary),
    firecrawl.WithOnlyMainContent(true),
    firecrawl.WithWaitFor(2000),
    firecrawl.WithTimeout(30000),
    firecrawl.WithMaxAge(24*60*60*1000),
    firecrawl.WithLocation("DE", "de-DE", "en-US"),
    firecrawl.WithProxy("auto"),
)
```

Available formats: `markdown`, `html`, `rawHtml`, `links`, `images`, `screenshot`, `summary`. Fields on `*ScrapeResult` are populated only for the formats you request.

## Search

```go
res, err := c.Search(ctx, "machine learning",
    firecrawl.WithLimit(20),
    firecrawl.WithSources(firecrawl.SourceWeb, firecrawl.SourceNews),
    firecrawl.WithCategories(firecrawl.CategoryResearch),
    firecrawl.WithIncludeDomains("arxiv.org", "nature.com"),
    firecrawl.WithTBS("qdr:m"),
    firecrawl.WithCountry("US"),
    firecrawl.WithSearchScrape(firecrawl.FormatMarkdown),
)
```

`tbs` accepts predefined ranges (`qdr:h`, `qdr:d`, `qdr:w`, `qdr:m`, `qdr:y`), sort-by-date (`sbd:1`), or a custom `cdr:1,cd_min:MM/DD/YYYY,cd_max:MM/DD/YYYY`.

## Error handling

All non-2xx responses are wrapped so callers can use `errors.Is`:

```go
if errors.Is(err, firecrawl.ErrUnauthorized)        { /* bad API key */ }
if errors.Is(err, firecrawl.ErrInsufficientCredits) { /* top up */ }
if errors.Is(err, firecrawl.ErrRateLimited)         { /* slow down */ }
if errors.Is(err, firecrawl.ErrTimeout)             { /* try again */ }
```

`*firecrawl.APIError` carries the raw status code, error code, message, and body for inspection.

## MCP support

This package ships an [MCP](https://modelcontextprotocol.io/) tool surface in `./mcp` for use with [`teslashibe/mcptool`](https://github.com/teslashibe/mcptool)-compatible hosts (e.g. [`teslashibe/agent-setup`](https://github.com/teslashibe/agent-setup)). Two tools are exposed:

- `firecrawl_web_search` - web search with optional inline scraping.
- `firecrawl_web_scrape` - single-URL scrape returning markdown / HTML / links / summary.

```go
import (
    "github.com/teslashibe/mcptool"
    firecrawl "github.com/teslashibe/firecrawl-go"
    fcmcp "github.com/teslashibe/firecrawl-go/mcp"
)

client, _ := firecrawl.New("fc-...")
provider := fcmcp.Provider{}
for _, tool := range provider.Tools() {
    // register tool with your MCP server, passing client as the
    // opaque client argument when invoking
}
```

A coverage test in `mcp/mcp_test.go` fails if a new exported method is added to `*Client` without either being wrapped by an MCP tool or listed in `mcp.Excluded` with a reason.

## License

MIT - see [LICENSE](./LICENSE).
