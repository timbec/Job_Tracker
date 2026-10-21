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
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	title, err := prompt(scanner, "Title: ", true, nil)
	if err != nil {
		return err
	}
	company, err := prompt(scanner, "Company: ", true, nil)
	if err != nil {
		return err
	}
	source, err := prompt(scanner, fmt.Sprintf("Source [%s]: ", strings.Join(models.ValidSources, "/")), true, func(s string) bool {
		return models.IsValidSource(s)
	})
	if err != nil {
		return err
	}
	url, err := prompt(scanner, "URL (optional): ", false, nil)
	if err != nil {
		return err
	}
	location, err := prompt(scanner, "Location (optional): ", false, nil)
	if err != nil {
		return err
	}
	description, err := promptDescription(scanner)
	if err != nil {
		return err
	}
	datePosted, err := promptDate(scanner, "Date posted (optional, YYYY-MM-DD): ", false)
	if err != nil {
		return err
	}
	decision, err := prompt(scanner, "Decision [apply/skip/maybe]: ", true, func(s string) bool {
		return s != models.DecisionUnreviewed && models.IsValidDecision(s)
	})
	if err != nil {
		return err
	}
	reason, err := prompt(scanner, "Reason: ", false, nil)
	if err != nil {
		return err
	}
	notes, err := prompt(scanner, "Notes (optional): ", false, nil)
	if err != nil {
		return err
	}

	now := time.Now().Format("2006-01-02T15:04:05")
	today := time.Now().Format("2006-01-02")

	j := &models.Job{
		Title:          title,
		Company:        company,
		Source:         source,
		URL:            url,
		Location:       location,
		Description:    description,
		DatePosted:     datePosted,
		DateSeen:       today,
		LastSeen:       today,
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

func promptDescription(scanner *bufio.Scanner) (string, error) {
	fmt.Println("Description (optional; finish with a line containing only .):")
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		if line == "." {
			return strings.Join(lines, "\n"), nil
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read description: %w", err)
	}
	return "", fmt.Errorf("read description: unexpected end of input")
}

func prompt(scanner *bufio.Scanner, label string, required bool, validate func(string) bool) (string, error) {
	for {
		fmt.Print(label)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", fmt.Errorf("read input: %w", err)
			}
			return "", fmt.Errorf("read input: unexpected end of input")
		}
		val := strings.TrimSpace(scanner.Text())

		if val == "" && !required {
			return "", nil
		}
		if val == "" {
			fmt.Println("  This field is required.")
			continue
		}
		if validate != nil && !validate(val) {
			fmt.Printf("  Invalid value %q. Try again.\n", val)
			continue
		}
		return val, nil
	}
}

func promptDate(scanner *bufio.Scanner, label string, required bool) (string, error) {
	for {
		fmt.Print(label)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return "", fmt.Errorf("read date: %w", err)
			}
			return "", fmt.Errorf("read date: unexpected end of input")
		}
		val := strings.TrimSpace(scanner.Text())

		if val == "" && !required {
			return "", nil
		}
		if val == "" {
			fmt.Println("  This field is required.")
			continue
		}
		if _, err := time.Parse("2006-01-02", val); err != nil {
			fmt.Println("  Invalid date. Use YYYY-MM-DD format.")
			continue
		}
		return val, nil
	}
}
