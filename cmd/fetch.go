package cmd

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
	"github.com/timbec/jobtracker/fetch"
	"github.com/timbec/jobtracker/models"
	"github.com/timbec/jobtracker/skills"
)

type sourceConfig struct {
	Source string `json:"source"`
	Slug   string `json:"slug"`
}

type fetchResult struct {
	slug        string
	newJobs     int
	seenJobs    int
	errors      []string
	insertedIDs []int64
}

var (
	fetchWorkers int
	fetchCmd     = &cobra.Command{
		Use:   "fetch",
		Short: "Fetch job postings from configured Greenhouse boards",
		RunE:  runFetch,
	}
)

func init() {
	fetchCmd.Flags().IntVar(&fetchWorkers, "workers", 5, "Number of companies to fetch concurrently")
}

func runFetch(cmd *cobra.Command, args []string) error {
	if fetchWorkers < 1 {
		return fmt.Errorf("workers must be at least 1")
	}

	sourcesPath := os.Getenv("JOBTRACKER_SOURCES")
	if sourcesPath == "" {
		sourcesPath = "./sources.json"
	}
	sources, err := readSources(sourcesPath)
	if err != nil {
		return err
	}
	if len(sources) == 0 {
		return fmt.Errorf("no sources configured in %s", sourcesPath)
	}

	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()
	dictionary, err := skills.LoadDictionary(skills.DictionaryPath())
	if err != nil {
		return err
	}
	dictionary, err = skills.SyncDictionary(database, dictionary)
	if err != nil {
		return err
	}
	matcher, err := skills.NewMatcher(dictionary)
	if err != nil {
		return fmt.Errorf("build skill matcher: %w", err)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	workerCount := fetchWorkers
	if workerCount > len(sources) {
		workerCount = len(sources)
	}
	companies := make(chan sourceConfig)
	results := make(chan fetchResult, len(sources))

	var workers sync.WaitGroup
	workers.Add(workerCount)
	for i := 0; i < workerCount; i++ {
		go func() {
			defer workers.Done()
			for source := range companies {
				results <- fetchCompany(database, client, source)
			}
		}()
	}

	// Queue the configured companies, then close the channel so workers can exit.
	go func() {
		for _, source := range sources {
			companies <- source
		}
		close(companies)
	}()

	// Close results only after every worker has finished sending its company result.
	go func() {
		workers.Wait()
		close(results)
	}()

	newJobs, seenJobs, failedCompanies := 0, 0, 0
	var errorLines []string
	var insertedIDs []int64
	for result := range results {
		newJobs += result.newJobs
		seenJobs += result.seenJobs
		insertedIDs = append(insertedIDs, result.insertedIDs...)
		if len(result.errors) > 0 {
			failedCompanies++
			for _, errText := range result.errors {
				errorLines = append(errorLines, fmt.Sprintf("%s: %s", result.slug, errText))
			}
		}
	}

	fmt.Printf("Fetched %d companies (%d failed)\n", len(sources)-failedCompanies, failedCompanies)
	fmt.Printf("  New postings:      %d\n", newJobs)
	fmt.Printf("  Already seen:      %d\n", seenJobs)
	extracted, err := skills.ExtractJobs(database, matcher, insertedIDs)
	if err != nil {
		return err
	}
	fmt.Printf("Skills extracted for %d postings\n", extracted)
	if len(errorLines) > 0 {
		fmt.Println("  Errors:")
		for _, line := range errorLines {
			fmt.Printf("    %s\n", line)
		}
		return fmt.Errorf("%d companies failed", failedCompanies)
	}
	return nil
}

func readSources(path string) ([]sourceConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read sources file %s: %w", path, err)
	}

	var sources []sourceConfig
	if err := json.Unmarshal(data, &sources); err != nil {
		return nil, fmt.Errorf("decode sources file %s: %w", path, err)
	}
	for i, source := range sources {
		if source.Source != models.SourceGreenhouse &&
			source.Source != models.SourceLever &&
			source.Source != models.SourceAshby {
			return nil, fmt.Errorf("source %d in %s: unsupported source %q", i+1, path, source.Source)
		}
		if strings.TrimSpace(source.Slug) == "" {
			return nil, fmt.Errorf("source %d in %s: slug is required", i+1, path)
		}
		sources[i].Slug = strings.TrimSpace(source.Slug)
	}
	return sources, nil
}

func fetchCompany(database *sql.DB, client *http.Client, source sourceConfig) fetchResult {
	result := fetchResult{slug: source.Slug}
	postings, err := fetchSource(client, source)
	if err != nil {
		result.errors = append(result.errors, err.Error())
		return result
	}

	now := time.Now()
	today := now.Format("2006-01-02")
	timestamp := now.Format("2006-01-02T15:04:05")
	for _, posting := range postings {
		job := &models.Job{
			Title:       posting.Title,
			Company:     posting.Company,
			Source:      posting.Source,
			ExternalID:  posting.ExternalID,
			URL:         posting.URL,
			Location:    posting.Location,
			Description: posting.Description,
			DatePosted:  posting.DatePosted,
			DateSeen:    today,
			LastSeen:    today,
			Decision:    models.DecisionUnreviewed,
			Outcome:     models.OutcomePending,
			CreatedAt:   timestamp,
			UpdatedAt:   timestamp,
		}
		inserted, err := db.UpsertFetchedJob(database, job)
		if err != nil {
			result.errors = append(result.errors, fmt.Sprintf("posting %s: %v", posting.ExternalID, err))
			continue
		}
		if inserted {
			result.newJobs++
			result.insertedIDs = append(result.insertedIDs, job.ID)
		} else {
			result.seenJobs++
		}
	}
	return result
}

func fetchSource(client *http.Client, source sourceConfig) ([]fetch.Posting, error) {
	switch source.Source {
	case models.SourceGreenhouse:
		return fetch.FetchGreenhouse(client, source.Slug)
	case models.SourceLever:
		return fetch.FetchLever(client, source.Slug)
	case models.SourceAshby:
		return fetch.FetchAshby(client, source.Slug)
	default:
		return nil, fmt.Errorf("unsupported source %q", source.Source)
	}
}
