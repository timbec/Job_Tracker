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

type leverPosting struct {
	ID               string        `json:"id"`
	Text             string        `json:"text"`
	HostedURL        string        `json:"hostedUrl"`
	CreatedAt        int64         `json:"createdAt"`
	Categories       leverCategory `json:"categories"`
	DescriptionPlain string        `json:"descriptionPlain"`
	DescriptionBody  string        `json:"descriptionBodyPlain"`
	OpeningPlain     string        `json:"openingPlain"`
	AdditionalPlain  string        `json:"additionalPlain"`
	DescriptionHTML  string        `json:"description"`
	Lists            []leverList   `json:"lists"`
}

type leverCategory struct {
	Location     string   `json:"location"`
	AllLocations []string `json:"allLocations"`
}

type leverList struct {
	Text         string `json:"text"`
	Content      string `json:"content"`
	ContentPlain string `json:"contentPlain"`
}

func FetchLever(client *http.Client, slug string) ([]Posting, error) {
	endpoint := "https://api.lever.co/v0/postings/" + url.PathEscape(slug) + "?mode=json"
	response, err := client.Get(endpoint)
	if err != nil {
		return nil, fmt.Errorf("request Lever board %s: %w", slug, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status %d", response.StatusCode)
	}

	var jobs []leverPosting
	if err := json.NewDecoder(response.Body).Decode(&jobs); err != nil {
		return nil, fmt.Errorf("decode Lever board %s: %w", slug, err)
	}

	postings := make([]Posting, 0, len(jobs))
	for _, job := range jobs {
		location := strings.TrimSpace(job.Categories.Location)
		if location == "" {
			location = strings.Join(job.Categories.AllLocations, ", ")
		}
		datePosted := ""
		if job.CreatedAt > 0 {
			datePosted = time.UnixMilli(job.CreatedAt).Format("2006-01-02")
		}
		postings = append(postings, Posting{
			Source:      "Lever",
			ExternalID:  job.ID,
			Company:     slug,
			Title:       job.Text,
			URL:         job.HostedURL,
			Location:    location,
			Description: leverDescription(job),
			DatePosted:  datePosted,
		})
	}
	return postings, nil
}

func leverDescription(job leverPosting) string {
	description := strings.TrimSpace(job.DescriptionPlain)
	if description == "" {
		description = strings.TrimSpace(strings.Join(nonEmptyStrings(
			job.OpeningPlain,
			job.DescriptionBody,
			job.AdditionalPlain,
		), "\n\n"))
	}
	if description == "" && job.DescriptionHTML != "" {
		description = stripHTML(html.UnescapeString(job.DescriptionHTML))
	}

	var sections []string
	if description != "" {
		sections = append(sections, description)
	}
	for _, list := range job.Lists {
		content := strings.TrimSpace(list.ContentPlain)
		if content == "" {
			content = stripHTML(html.UnescapeString(list.Content))
		}
		title := strings.TrimSpace(list.Text)
		if content == "" && title == "" {
			continue
		}
		if title != "" && content != "" {
			sections = append(sections, title+"\n"+content)
		} else if content != "" {
			sections = append(sections, content)
		} else {
			sections = append(sections, title)
		}
	}
	return strings.Join(sections, "\n\n")
}

func nonEmptyStrings(values ...string) []string {
	var nonEmpty []string
	for _, value := range values {
		if value = strings.TrimSpace(value); value != "" {
			nonEmpty = append(nonEmpty, value)
		}
	}
	return nonEmpty
}
