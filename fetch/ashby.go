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

type ashbyResponse struct {
	Jobs []ashbyJob `json:"jobs"`
}

type ashbyJob struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Location         string `json:"location"`
	PublishedAt      string `json:"publishedAt"`
	JobURL           string `json:"jobUrl"`
	DescriptionPlain string `json:"descriptionPlain"`
	DescriptionHTML  string `json:"descriptionHtml"`
}

func FetchAshby(client *http.Client, slug string) ([]Posting, error) {
	endpoint := "https://api.ashbyhq.com/posting-api/job-board/" + url.PathEscape(slug)
	response, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("request Ashby board %s: %w", slug, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", response.StatusCode)
	}

	var board ashbyResponse
	if err := json.NewDecoder(response.Body).Decode(&board); err != nil {
		return nil, fmt.Errorf("decode Ashby board %s: %w", slug, err)
	}

	postings := make([]Posting, 0, len(board.Jobs))
	for _, job := range board.Jobs {
		datePosted := ""
		if job.PublishedAt != "" {
			posted, err := time.Parse(time.RFC3339Nano, job.PublishedAt)
			if err != nil {
				return nil, fmt.Errorf("parse publishedAt for Ashby posting %s: %w", job.ID, err)
			}
			datePosted = posted.Format("2006-01-02")
		}
		description := strings.TrimSpace(job.DescriptionPlain)
		if description == "" && job.DescriptionHTML != "" {
			description = stripHTML(html.UnescapeString(job.DescriptionHTML))
		}
		postings = append(postings, Posting{
			Source:      "Ashby",
			ExternalID:  job.ID,
			Company:     slug,
			Title:       job.Title,
			URL:         job.JobURL,
			Location:    job.Location,
			Description: description,
			DatePosted:  datePosted,
		})
	}
	return postings, nil
}
