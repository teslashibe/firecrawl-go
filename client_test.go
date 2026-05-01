package firecrawl

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNew_RejectsEmptyKey(t *testing.T) {
	_, err := New("")
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("New(\"\") = %v, want ErrMissingAPIKey", err)
	}
	_, err = New("   ")
	if !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("New(whitespace) = %v, want ErrMissingAPIKey", err)
	}
}

func TestScrape_RejectsEmptyURL(t *testing.T) {
	c, err := New("fc-test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Scrape(context.Background(), "")
	if !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Scrape(\"\") = %v, want ErrInvalidParams", err)
	}
}

func TestSearch_RejectsEmptyQuery(t *testing.T) {
	c, err := New("fc-test")
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Search(context.Background(), "")
	if !errors.Is(err, ErrInvalidParams) {
		t.Fatalf("Search(\"\") = %v, want ErrInvalidParams", err)
	}
}

// TestErrorWrapping verifies that mapped HTTP errors satisfy both
// [errors.Is] (against package sentinels) and [errors.As] (to extract the
// structured *APIError). [errors.Unwrap] returns the sentinel.
func TestErrorWrapping(t *testing.T) {
	cases := []struct {
		status   int
		sentinel error
	}{
		{http.StatusUnauthorized, ErrUnauthorized},
		{http.StatusPaymentRequired, ErrInsufficientCredits},
		{http.StatusForbidden, ErrForbidden},
		{http.StatusNotFound, ErrNotFound},
		{http.StatusTooManyRequests, ErrRateLimited},
		{http.StatusBadGateway, ErrServerError},
	}
	for _, tc := range cases {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(`{"success":false,"error":"boom","code":"TEST_CODE"}`))
			}))
			defer srv.Close()

			c, err := New("fc-test", WithBaseURL(srv.URL))
			if err != nil {
				t.Fatal(err)
			}
			_, err = c.Scrape(context.Background(), "https://example.com")
			if err == nil {
				t.Fatal("expected error")
			}
			if !errors.Is(err, tc.sentinel) {
				t.Errorf("errors.Is(err, %v) = false; err = %v", tc.sentinel, err)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("errors.As(err, *APIError) = false; err = %v", err)
			}
			if apiErr.StatusCode != tc.status {
				t.Errorf("apiErr.StatusCode = %d, want %d", apiErr.StatusCode, tc.status)
			}
			if apiErr.Code != "TEST_CODE" {
				t.Errorf("apiErr.Code = %q, want TEST_CODE", apiErr.Code)
			}
			if got := errors.Unwrap(err); got != tc.sentinel {
				t.Errorf("errors.Unwrap(err) = %v, want %v", got, tc.sentinel)
			}
		})
	}
}

// TestScrape_HappyPath verifies the request shape and response decoding
// against an in-process httptest server.
func TestScrape_HappyPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/v2/scrape" {
			t.Errorf("path = %s, want /v2/scrape", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer fc-test" {
			t.Errorf("Authorization = %q, want Bearer fc-test", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"success": true,
			"data": {
				"markdown": "# hi",
				"metadata": {"title": "Hi", "url": "https://example.com/", "statusCode": 200}
			}
		}`))
	}))
	defer srv.Close()

	c, err := New("fc-test", WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := c.Scrape(context.Background(), "https://example.com",
		WithFormats(FormatMarkdown))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Markdown != "# hi" {
		t.Errorf("Markdown = %q, want '# hi'", doc.Markdown)
	}
	if doc.Metadata.Title != "Hi" {
		t.Errorf("Metadata.Title = %q, want Hi", doc.Metadata.Title)
	}
	if doc.Metadata.StatusCode != 200 {
		t.Errorf("Metadata.StatusCode = %d, want 200", doc.Metadata.StatusCode)
	}
}

// TestSearch_RequestShape verifies the request body structure for sources,
// categories, and inline scrape options.
func TestSearch_RequestShape(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 4096)
		n, _ := r.Body.Read(buf)
		gotBody = string(buf[:n])
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"web":[{"url":"https://example.com","title":"Hi"}]}}`))
	}))
	defer srv.Close()

	c, _ := New("fc-test", WithBaseURL(srv.URL))
	res, err := c.Search(context.Background(), "hello",
		WithLimit(5),
		WithSources(SourceWeb, SourceNews),
		WithCategories(CategoryGitHub),
		WithSearchScrape(FormatMarkdown),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Web) != 1 || res.Web[0].URL != "https://example.com" {
		t.Errorf("Web = %+v, want one example.com result", res.Web)
	}
	// Sources must be discriminated objects, not bare strings.
	if !strings.Contains(gotBody, `"sources":[{"type":"web"},{"type":"news"}]`) {
		t.Errorf("body missing typed sources; got: %s", gotBody)
	}
	if !strings.Contains(gotBody, `"categories":[{"type":"github"}]`) {
		t.Errorf("body missing typed categories; got: %s", gotBody)
	}
	if !strings.Contains(gotBody, `"scrapeOptions":{"formats":["markdown"]}`) {
		t.Errorf("body missing scrapeOptions; got: %s", gotBody)
	}
}
