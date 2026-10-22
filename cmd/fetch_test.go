package cmd

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/timbec/jobtracker/models"
)

type fetchRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn fetchRoundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestReadSourcesAcceptsSupportedFetchProviders(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sources.json")
	data := `[
		{"source":"Greenhouse","slug":"greenhouse-example"},
		{"source":"Lever","slug":"lever-example"},
		{"source":"Ashby","slug":"ashby-example"}
	]`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatalf("write source file: %v", err)
	}

	sources, err := readSources(path)
	if err != nil {
		t.Fatalf("read sources: %v", err)
	}
	if len(sources) != 3 {
		t.Fatalf("read %d sources, want 3", len(sources))
	}
	if err := os.WriteFile(path, []byte(`[{"source":"Other","slug":"example"}]`), 0600); err != nil {
		t.Fatalf("write unsupported source file: %v", err)
	}
	if _, err := readSources(path); err == nil {
		t.Fatal("readSources accepted unsupported source")
	}
}

func TestFetchSourceDispatchesToProvider(t *testing.T) {
	tests := []struct {
		source string
		slug   string
		path   string
		body   string
	}{
		{
			source: models.SourceGreenhouse,
			slug:   "greenhouse-example",
			path:   "/v1/boards/greenhouse-example/jobs",
			body:   `{"jobs":[]}`,
		},
		{
			source: models.SourceLever,
			slug:   "lever-example",
			path:   "/v0/postings/lever-example",
			body:   `[]`,
		},
		{
			source: models.SourceAshby,
			slug:   "ashby-example",
			path:   "/posting-api/job-board/ashby-example",
			body:   `{"jobs":[]}`,
		},
	}

	for _, test := range tests {
		t.Run(test.source, func(t *testing.T) {
			client := &http.Client{
				Transport: fetchRoundTripFunc(func(request *http.Request) (*http.Response, error) {
					if request.URL.Path != test.path {
						t.Fatalf("request path = %q, want %q", request.URL.Path, test.path)
					}
					return &http.Response{
						StatusCode: http.StatusOK,
						Body:       io.NopCloser(strings.NewReader(test.body)),
						Header:     make(http.Header),
					}, nil
				}),
			}
			postings, err := fetchSource(client, sourceConfig{Source: test.source, Slug: test.slug})
			if err != nil {
				t.Fatalf("fetch source: %v", err)
			}
			if len(postings) != 0 {
				t.Fatalf("got %d postings, want none", len(postings))
			}
		})
	}

	if _, err := fetchSource(&http.Client{}, sourceConfig{Source: "Unknown", Slug: "example"}); err == nil {
		t.Fatal("fetchSource accepted unsupported source")
	}
}
