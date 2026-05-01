package mcp

// Excluded enumerates exported methods on *firecrawl.Client that are
// intentionally not exposed via MCP. Each entry must have a non-empty reason.
//
// The coverage test in mcp_test.go fails if any exported method on *Client
// is neither wrapped by a Tool nor present in this map (or vice-versa: if
// an entry here doesn't correspond to a real method).
var Excluded = map[string]string{
	"RateLimit": "internal observability; surfaced via the host application's MCP middleware, not as a callable tool",
}
