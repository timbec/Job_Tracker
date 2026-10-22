package fetch

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestFetchLever(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			if request.URL.String() != "https://api.lever.co/v0/postings/example?mode=json" {
				t.Fatalf("unexpected request URL: %s", request.URL)
			}
			body := `[{
				"id":"posting-123",
				"text":"Software Engineer",
				"hostedUrl":"https://jobs.lever.co/example/posting-123",
				"createdAt":1792149183220,
				"categories":{"location":"Remote","allLocations":["Remote"]},
				"descriptionPlain":"Plain description",
				"description":"<p>HTML fallback</p>",
				"lists":[{"text":"Responsibilities","content":"<ul><li>Build reliable services</li></ul>"}]
			}]`
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(body)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	postings, err := FetchLever(client, "example")
	if err != nil {
		t.Fatalf("fetch Lever board: %v", err)
	}
	if len(postings) != 1 {
		t.Fatalf("got %d postings, want 1", len(postings))
	}
	posting := postings[0]
	if posting.Source != "Lever" || posting.ExternalID != "posting-123" ||
		posting.Company != "example" || posting.Title != "Software Engineer" ||
		posting.URL != "https://jobs.lever.co/example/posting-123" ||
		posting.Location != "Remote" ||
		posting.DatePosted != "2026-10-16" ||
		posting.Description != "Plain description\n\nResponsibilities\nBuild reliable services" {
		t.Fatalf("unexpected posting: %+v", posting)
	}
}

func TestFetchLeverReportsHTTPStatus(t *testing.T) {
	client := &http.Client{
		Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusNotFound,
				Body:       io.NopCloser(strings.NewReader("")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	if _, err := FetchLever(client, "missing"); err == nil || err.Error() != "status 404" {
		t.Fatalf("error = %v, want status 404", err)
	}
}
