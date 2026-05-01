# Changelog

All notable changes to this project will be documented in this file. The
format is loosely based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-05-01

Initial release.

### Added

- `firecrawl.Client` with two methods:
  - `Scrape(ctx, url, opts...)` — single-URL scrape returning markdown / HTML / links / summary / screenshot.
  - `Search(ctx, query, opts...)` — web search with optional inline scraping of each result.
- Functional-option API for both methods (`WithFormats`, `WithLimit`, `WithSources`, `WithCategories`, `WithIncludeDomains`, `WithExcludeDomains`, `WithTBS`, `WithCountry`, `WithSearchScrape`, `WithLocation`, `WithProxy`, `WithMaxAge`, `WithMobile`, …).
- Sentinel errors (`ErrUnauthorized`, `ErrInsufficientCredits`, `ErrRateLimited`, `ErrTimeout`, `ErrServerError`, …) wrapping `*APIError`. Compatible with `errors.Is`, `errors.As`, and `errors.Unwrap`.
- Adaptive rate-limit tracking and request gap based on response headers.
- `mcp/` subpackage exposing two MCP tools — `firecrawl_web_search` and `firecrawl_web_scrape` — for use with [`teslashibe/mcptool`](https://github.com/teslashibe/mcptool)-compatible hosts.
- Coverage test in `mcp/mcp_test.go` enforcing that every exported method on `*Client` is either wrapped by a tool or listed in `mcp.Excluded`.
- Live integration tests behind `-tags integration`.
