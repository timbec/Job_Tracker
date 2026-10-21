package fetch

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type greenhouseResponse struct {
	Jobs []greenhouseJob `json:"jobs"`
}

type greenhouseJob struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	AbsoluteURL string `json:"absolute_url"`
	Location    struct {
		Name string `json:"name"`
	} `json:"location"`
	Content        string `json:"content"`
	FirstPublished string `json:"first_published"`
}

func FetchGreenhouse(client *http.Client, slug string) ([]Posting, error) {
	endpoint := "https://boards-api.greenhouse.io/v1/boards/" + url.PathEscape(slug) + "/jobs?content=true"
	response, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("request Greenhouse board %s: %w", slug, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", response.StatusCode)
	}

	var board greenhouseResponse
	if err := json.NewDecoder(response.Body).Decode(&board); err != nil {
		return nil, fmt.Errorf("decode Greenhouse board %s: %w", slug, err)
	}

	postings := make([]Posting, 0, len(board.Jobs))
	for _, job := range board.Jobs {
		datePosted := ""
		if job.FirstPublished != "" {
			posted, err := time.Parse(time.RFC3339, job.FirstPublished)
			if err != nil {
				return nil, fmt.Errorf("parse first_published for posting %d: %w", job.ID, err)
			}
			datePosted = posted.Format("2006-01-02")
		}

		postings = append(postings, Posting{
			Source:      "Greenhouse",
			ExternalID:  fmt.Sprintf("%d", job.ID),
			Company:     slug,
			Title:       job.Title,
			URL:         job.AbsoluteURL,
			Location:    job.Location.Name,
			Description: stripHTML(html.UnescapeString(job.Content)),
			DatePosted:  datePosted,
		})
	}
	return postings, nil
}

func stripHTML(content string) string {
	tokenizer := html.NewTokenizer(strings.NewReader(content))
	var text strings.Builder
	for {
		switch tokenizer.Next() {
		case html.ErrorToken:
			return strings.TrimSpace(text.String())
		case html.TextToken:
			part := strings.TrimSpace(string(tokenizer.Text()))
			if part == "" {
				continue
			}
			if text.Len() > 0 {
				text.WriteByte(' ')
			}
			text.WriteString(part)
		}
	}
}
