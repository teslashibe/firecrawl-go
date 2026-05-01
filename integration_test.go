//go:build integration

// Live integration tests against api.firecrawl.dev. Skipped by default.
//
//	export FIRECRAWL_API_KEY=fc-...
//	go test -tags integration -v -count=1 ./...
package firecrawl

import (
	"context"
	"os"
	"testing"
	"time"
)

func newIntegrationClient(t *testing.T) *Client {
	t.Helper()
	key := os.Getenv("FIRECRAWL_API_KEY")
	if key == "" {
		t.Skip("FIRECRAWL_API_KEY not set; skipping live integration test")
	}
	c, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIntegration_Scrape(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	doc, err := c.Scrape(ctx, "https://example.com", WithFormats(FormatMarkdown))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Markdown) == 0 {
		t.Error("expected non-empty markdown")
	}
	if doc.Metadata.StatusCode != 200 {
		t.Errorf("Metadata.StatusCode = %d, want 200", doc.Metadata.StatusCode)
	}
}

func TestIntegration_Search(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	res, err := c.Search(ctx, "firecrawl", WithLimit(3))
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Web) == 0 {
		t.Error("expected at least one web result")
	}
	for i, r := range res.Web {
		if r.URL == "" {
			t.Errorf("result %d has empty URL", i)
		}
	}
}

func TestIntegration_SearchWithInlineScrape(t *testing.T) {
	c := newIntegrationClient(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	res, err := c.Search(ctx, "firecrawl",
		WithLimit(2),
		WithSearchScrape(FormatMarkdown),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Web) == 0 {
		t.Fatal("expected at least one web result")
	}
	for i, r := range res.Web {
		if r.Markdown == "" {
			t.Errorf("result %d (%s) has no inline markdown", i, r.URL)
		}
	}
}
