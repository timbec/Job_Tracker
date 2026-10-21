package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
)

var searchCmd = &cobra.Command{
	Use:   "search <term>",
	Short: "Search jobs by title, company, notes, or description",
	Args:  cobra.ExactArgs(1),
	RunE:  runSearch,
}

func runSearch(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	jobs, err := db.SearchJobs(database, args[0])
	if err != nil {
		return err
	}

	if len(jobs) == 0 {
		fmt.Printf("No jobs matching %q.\n", args[0])
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tDATE\tCOMPANY\tTITLE\tDECISION\tOUTCOME")
	for _, j := range jobs {
		date := j.DateSeen
		if len(date) > 10 {
			date = date[:10]
		}
		outcome := j.Outcome
		if outcome == "" {
			outcome = "—"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n",
			j.ID, date, truncate(j.Company, 12), truncate(j.Title, 22), j.Decision, outcome)
	}
	w.Flush()
	return nil
}
