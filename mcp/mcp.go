// Package mcp exposes the firecrawl-go [firecrawl.Client] surface as MCP
// (Model Context Protocol) tools that any host application can mount on its
// own MCP server.
//
// Two tools are exposed: `firecrawl_web_search` (web search with optional
// inline scraping) and `firecrawl_web_scrape` (turn a URL into clean markdown /
// HTML / links). Each tool is defined via [mcptool.Define] so the JSON input
// schema is reflected from the typed input struct.
//
// Usage from a host application:
//
//	import (
//	    "github.com/teslashibe/mcptool"
//	    firecrawl "github.com/teslashibe/firecrawl-go"
//	    fcmcp "github.com/teslashibe/firecrawl-go/mcp"
//	)
//
//	client, _ := firecrawl.New("fc-...")
//	for _, tool := range (fcmcp.Provider{}).Tools() {
//	    // register tool with your MCP server, passing client as the client
//	    // arg when invoking
//	}
//
// The [Excluded] map documents methods on *Client that are intentionally
// not exposed via MCP. The coverage test in mcp_test.go fails if a new
// exported method is added without either being wrapped by a tool or
// appearing in [Excluded].
package mcp

import "github.com/teslashibe/mcptool"

// Provider implements [mcptool.Provider] for firecrawl-go. The zero value is
// ready to use.
type Provider struct{}

// Platform returns "firecrawl".
func (Provider) Platform() string { return "firecrawl" }

// Tools returns every firecrawl-go MCP tool, in registration order.
func (Provider) Tools() []mcptool.Tool {
	out := make([]mcptool.Tool, 0, len(searchTools)+len(scrapeTools))
	out = append(out, searchTools...)
	out = append(out, scrapeTools...)
	return out
}
