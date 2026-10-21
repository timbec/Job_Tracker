package fetch

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestFetchGreenhouse(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			if request.URL.Path != "/v1/boards/example/jobs" || request.URL.Query().Get("content") != "true" {
				t.Fatalf("unexpected request URL: %s", request.URL)
			}
			body := `{"jobs":[{"id":123,"title":"Engineer","absolute_url":"https://example.com/jobs/123","location":{"name":"Remote"},"first_published":"2026-10-20T12:30:00-04:00","content":"&lt;p&gt;Build &amp;amp; ship&lt;/p&gt;"}]}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	postings, err := FetchGreenhouse(client, "example")
	if err != nil {
		t.Fatalf("fetch Greenhouse board: %v", err)
	}
	if len(postings) != 1 {
		t.Fatalf("got %d postings, want 1", len(postings))
	}
	posting := postings[0]
	if posting.Source != "Greenhouse" || posting.ExternalID != "123" ||
		posting.Company != "example" || posting.Title != "Engineer" ||
		posting.URL != "https://example.com/jobs/123" || posting.Location != "Remote" ||
		posting.Description != "Build & ship" || posting.DatePosted != "2026-10-20" {
		t.Fatalf("unexpected posting: %+v", posting)
	}
}

func TestFetchGreenhouseReportsHTTPStatus(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	if _, err := FetchGreenhouse(client, "missing"); err == nil || err.Error() != "status 404" {
		t.Fatalf("error = %v, want status 404", err)
	}
}
