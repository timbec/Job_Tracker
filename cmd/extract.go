package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
	"github.com/timbec/jobtracker/skills"
)

var (
	extractAll bool
	extractCmd = &cobra.Command{
		Use:   "extract",
		Short: "Extract skills from job descriptions",
		RunE:  runExtract,
	}
)

func init() {
	extractCmd.Flags().BoolVar(&extractAll, "all", false, "Clear and reprocess all job descriptions")
}

func runExtract(cmd *cobra.Command, args []string) error {
	dictionary, err := skills.LoadDictionary(skills.DictionaryPath())
	if err != nil {
		return err
	}

	database, err := db.Open()
	if err != nil {
		return err
	}
	defer database.Close()

	dictionary, err = skills.SyncDictionary(database, dictionary)
	if err != nil {
		return err
	}
	matcher, err := skills.NewMatcher(dictionary)
	if err != nil {
		return fmt.Errorf("build skill matcher: %w", err)
	}
	count, err := skills.ExtractPending(database, matcher, extractAll)
	if err != nil {
		return err
	}
	fmt.Printf("Skills extracted for %d postings\n", count)
	return nil
}
