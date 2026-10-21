package cmd

import (
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
	"github.com/timbec/jobtracker/models"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show summary statistics",
	RunE:  runStats,
}

var stopWords = map[string]bool{
	"a": true, "an": true, "the": true, "and": true, "or": true, "but": true,
	"in": true, "on": true, "at": true, "to": true, "for": true, "of": true,
	"with": true, "it": true, "is": true, "was": true, "be": true, "as": true,
	"by": true, "i": true, "my": true, "not": true, "no": true, "too": true,
	"so": true, "up": true, "if": true, "do": true, "go": true,
}

func runStats(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	jobs, err := db.AllJobs(database)
	if err != nil {
		return err
	}

	if len(jobs) == 0 {
		fmt.Println("No jobs logged yet.")
		return nil
	}

	total := len(jobs)
	var unreviewed, applied, skipped, maybe int
	var gotResponse, interviewing, rejected, offer, pending int

	type sourceRow struct {
		seen, appliedCount, responseCount int
	}
	bySource := map[string]*sourceRow{}
	for _, s := range models.ValidSources {
		bySource[s] = &sourceRow{}
	}

	wordFreq := map[string]int{}

	for _, j := range jobs {
		if j.Decision == models.DecisionUnreviewed {
			unreviewed++
		}

		switch j.Decision {
		case models.DecisionApply:
			applied++
		case models.DecisionSkip:
			skipped++
		case models.DecisionMaybe:
			maybe++
		}

		sr := bySource[j.Source]
		if sr == nil {
			sr = &sourceRow{}
			bySource[j.Source] = sr
		}
		sr.seen++
		if j.Decision == models.DecisionApply {
			sr.appliedCount++
			switch j.Outcome {
			case models.OutcomeInterviewing:
				sr.responseCount++
				gotResponse++
				interviewing++
			case models.OutcomeRejected:
				sr.responseCount++
				gotResponse++
				rejected++
			case models.OutcomeOffer:
				sr.responseCount++
				gotResponse++
				offer++
			case models.OutcomePending:
				pending++
			}
		}

		if j.Decision == models.DecisionSkip && j.DecisionReason != "" {
			for _, word := range strings.Fields(j.DecisionReason) {
				w := strings.ToLower(strings.Trim(word, `.,!?;:"'`))
				if w != "" && !stopWords[w] {
					wordFreq[w]++
				}
			}
		}
	}

	pct := func(n, d int) string {
		if d == 0 {
			return "—"
		}
		return fmt.Sprintf("%d%%", n*100/d)
	}
	reviewed := total - unreviewed

	fmt.Println("OVERVIEW")
	fmt.Printf("  Total jobs logged:  %5d\n", total)
	fmt.Printf("  Unreviewed:         %5d\n", unreviewed)
	fmt.Printf("  Applied:            %5d  (%s)\n", applied, pct(applied, reviewed))
	fmt.Printf("  Skipped:            %5d  (%s)\n", skipped, pct(skipped, reviewed))
	fmt.Printf("  Maybe:              %5d  (%s)\n", maybe, pct(maybe, reviewed))

	fmt.Println("\nRESPONSE RATE (applied jobs only)")
	fmt.Printf("  Got a response:  %3d / %d  (%s)\n", gotResponse, applied, pct(gotResponse, applied))
	fmt.Printf("  Interviewing:    %3d\n", interviewing)
	fmt.Printf("  Rejected:        %3d\n", rejected)
	fmt.Printf("  Offer:           %3d\n", offer)
	fmt.Printf("  Pending:         %3d\n", pending)

	fmt.Println("\nBY SOURCE")
	fmt.Printf("  %-10s  %4s  %7s  %13s\n", "Source", "Seen", "Applied", "Response Rate")
	for _, s := range models.ValidSources {
		sr := bySource[s]
		if sr == nil || sr.seen == 0 {
			continue
		}
		rr := "—"
		if sr.appliedCount > 0 {
			rr = pct(sr.responseCount, sr.appliedCount)
		}
		fmt.Printf("  %-10s  %4d  %7d  %13s\n", s, sr.seen, sr.appliedCount, rr)
	}

	fmt.Println("\nMOST COMMON SKIP REASONS")
	type wf struct {
		word  string
		count int
	}
	var wfs []wf
	for w, c := range wordFreq {
		wfs = append(wfs, wf{w, c})
	}
	sort.Slice(wfs, func(i, j int) bool {
		if wfs[i].count != wfs[j].count {
			return wfs[i].count > wfs[j].count
		}
		return wfs[i].word < wfs[j].word
	})
	if len(wfs) == 0 {
		fmt.Println("  (no skip reasons recorded)")
	}
	for i, w := range wfs {
		if i >= 5 {
			break
		}
		fmt.Printf("  %2dx  %s\n", w.count, w.word)
	}

	return nil
}
