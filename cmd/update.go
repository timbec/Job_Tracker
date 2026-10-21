package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
	"github.com/timbec/jobtracker/models"
)

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update outcome or notes on a job",
	Args:  cobra.ExactArgs(1),
	RunE:  runUpdate,
}

func runUpdate(cmd *cobra.Command, args []string) error {
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid id %q", args[0])
	}

	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	job, err := db.GetJob(database, id)
	if err != nil {
		return err
	}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	fmt.Printf("Current outcome: %s\n", job.Outcome)
	newOutcome, err := prompt(scanner, "New outcome [pending/no_response/interviewing/rejected/offer]: ", true, func(s string) bool {
		return models.IsValidOutcome(s)
	})
	if err != nil {
		return err
	}

	fmt.Printf("Current notes: %s\n", job.Notes)
	fmt.Print("Append to notes (leave blank to skip): ")
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("read notes: %w", err)
		}
		return fmt.Errorf("read notes: unexpected end of input")
	}
	appendNotes := strings.TrimSpace(scanner.Text())

	now := time.Now().Format("2006-01-02T15:04:05")
	if err := db.UpdateJob(database, id, newOutcome, appendNotes, now); err != nil {
		return err
	}

	fmt.Printf("✓ Job #%d updated.\n", id)
	return nil
}
