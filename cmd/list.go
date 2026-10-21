package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
	"github.com/timbec/jobtracker/models"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List logged jobs",
	RunE:  runList,
}

var (
	listDecision string
	listOutcome  string
	listSource   string
	listLimit    int
)

func init() {
	listCmd.Flags().StringVar(&listDecision, "decision", "", "Filter by decision (apply|skip|maybe)")
	listCmd.Flags().StringVar(&listOutcome, "outcome", "", "Filter by outcome (pending|no_response|interviewing|rejected|offer)")
	listCmd.Flags().StringVar(&listSource, "source", "", "Filter by source (Upwork|LinkedIn|Bandana|Direct|Greenhouse|Lever|Ashby|HN|Other)")
	listCmd.Flags().IntVar(&listLimit, "limit", 20, "Max rows to show")
}

func runList(cmd *cobra.Command, args []string) error {
	if listDecision != "" && !models.IsValidDecision(listDecision) {
		return fmt.Errorf("invalid decision %q", listDecision)
	}
	if listOutcome != "" && !models.IsValidOutcome(listOutcome) {
		return fmt.Errorf("invalid outcome %q", listOutcome)
	}
	if listSource != "" && !models.IsValidSource(listSource) {
		return fmt.Errorf("invalid source %q", listSource)
	}

	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	jobs, err := db.ListJobs(database, db.ListFilter{
		Decision: listDecision,
		Outcome:  listOutcome,
		Source:   listSource,
		Limit:    listLimit,
	})
	if err != nil {
		return err
	}

	if len(jobs) == 0 {
		fmt.Println("No jobs found.")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tDATE\tCOMPANY\tTITLE\tSOURCE\tOUTCOME")
	for _, j := range jobs {
		date := j.DateSeen
		if len(date) > 10 {
			date = date[:10]
		}
		company := truncate(j.Company, 12)
		title := truncate(j.Title, 22)
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", j.ID, date, company, title, j.Source, j.Outcome)
	}
	w.Flush()
	return nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
