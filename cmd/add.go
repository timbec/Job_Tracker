package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
	"github.com/timbec/jobtracker/models"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Log a new job application",
	RunE:  runAdd,
}

func runAdd(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	scanner := bufio.NewScanner(os.Stdin)

	title := prompt(scanner, "Title: ", true, nil)
	company := prompt(scanner, "Company: ", true, nil)
	source := prompt(scanner, fmt.Sprintf("Source [%s]: ", strings.Join(models.ValidSources, "/")), true, func(s string) bool {
		return models.IsValidSource(s)
	})
	url := prompt(scanner, "URL (optional): ", false, nil)
	datePosted := promptDate(scanner, "Date posted (optional, YYYY-MM-DD): ", false)
	decision := prompt(scanner, "Decision [apply/skip/maybe]: ", true, func(s string) bool {
		return models.IsValidDecision(s)
	})
	reason := prompt(scanner, "Reason: ", false, nil)
	notes := prompt(scanner, "Notes (optional): ", false, nil)

	now := time.Now().Format("2006-01-02T15:04:05")
	today := time.Now().Format("2006-01-02")

	j := &models.Job{
		Title:          title,
		Company:        company,
		Source:         source,
		URL:            url,
		DatePosted:     datePosted,
		DateSeen:       today,
		Decision:       decision,
		DecisionReason: reason,
		Outcome:        models.OutcomePending,
		Notes:          notes,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	id, err := db.InsertJob(database, j)
	if err != nil {
		return err
	}

	fmt.Printf("✓ Job #%d logged.\n", id)
	return nil
}

func prompt(scanner *bufio.Scanner, label string, required bool, validate func(string) bool) string {
	for {
		fmt.Print(label)
		scanner.Scan()
		val := strings.TrimSpace(scanner.Text())

		if val == "" && !required {
			return ""
		}
		if val == "" {
			fmt.Println("  This field is required.")
			continue
		}
		if validate != nil && !validate(val) {
			fmt.Printf("  Invalid value %q. Try again.\n", val)
			continue
		}
		return val
	}
}

func promptDate(scanner *bufio.Scanner, label string, required bool) string {
	for {
		fmt.Print(label)
		scanner.Scan()
		val := strings.TrimSpace(scanner.Text())

		if val == "" && !required {
			return ""
		}
		if val == "" {
			fmt.Println("  This field is required.")
			continue
		}
		if _, err := time.Parse("2006-01-02", val); err != nil {
			fmt.Println("  Invalid date. Use YYYY-MM-DD format.")
			continue
		}
		return val
	}
}
