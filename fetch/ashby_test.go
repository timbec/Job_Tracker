package fetch

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestFetchAshby(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			if request.URL.String() != "https://api.ashbyhq.com/posting-api/job-board/example" {
				t.Fatalf("unexpected request URL: %s", request.URL)
			}
			body := `{
				"jobs":[{
					"id":"posting-456",
					"title":"Software Engineer",
					"location":"Remote",
					"publishedAt":"2026-10-20T12:30:00.000Z",
					"jobUrl":"https://jobs.ashbyhq.com/example/posting-456",
					"descriptionPlain":"Plain description",
					"descriptionHtml":"<p>HTML fallback</p>"
				}]
			}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	postings, err := FetchAshby(client, "example")
	if err != nil {
		t.Fatalf("fetch Ashby board: %v", err)
	}
	if len(postings) != 1 {
		t.Fatalf("got %d postings, want 1", len(postings))
	}
	posting := postings[0]
	if posting.Source != "Ashby" || posting.ExternalID != "posting-456" ||
		posting.Company != "example" || posting.Title != "Software Engineer" ||
		posting.URL != "https://jobs.ashbyhq.com/example/posting-456" ||
		posting.Location != "Remote" || posting.DatePosted != "2026-10-20" ||
		posting.Description != "Plain description" {
		t.Fatalf("unexpected posting: %+v", posting)
	}
}

func TestFetchAshbyReportsHTTPStatus(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	if _, err := FetchAshby(client, "missing"); err == nil || err.Error() != "status 404" {
		t.Fatalf("error = %v, want status 404", err)
	}
}
