package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/timbec/jobtracker/db"
	"github.com/timbec/jobtracker/models"
	"github.com/timbec/jobtracker/skills"
)

var (
	skillsLimit    int
	skillsCategory string
	skillsSince    string
	skillsSource   string
	skillsCompany  string
	skillsTitle    string
	skillsWith     string
	skillsCmd      = &cobra.Command{
		Use:   "skills",
		Short: "Show the most common skills in extracted job postings",
		RunE:  runSkills,
	}
)

var validSkillCategories = map[string]bool{
	"language":  true,
	"framework": true,
	"tool":      true,
	"platform":  true,
	"domain":    true,
	"soft":      true,
}

func init() {
	skillsCmd.Flags().IntVar(&skillsLimit, "limit", 20, "Maximum number of skills to show")
	skillsCmd.Flags().StringVar(&skillsCategory, "category", "", "Filter by skill category")
	skillsCmd.Flags().StringVar(&skillsSince, "since", "", "Include postings seen within Nd (for example, 30d)")
	skillsCmd.Flags().StringVar(&skillsSource, "source", "", "Filter by job source")
	skillsCmd.Flags().StringVar(&skillsCompany, "company", "", "Filter by company slug")
	skillsCmd.Flags().StringVar(&skillsTitle, "title", "", "Filter by a case-insensitive title term")
	skillsCmd.Flags().StringVar(&skillsWith, "with", "", "Only include postings that mention this skill")
}

func runSkills(cmd *cobra.Command, args []string) error {
	if skillsLimit < 1 {
		return fmt.Errorf("limit must be at least 1")
	}
	category := strings.ToLower(strings.TrimSpace(skillsCategory))
	if category != "" && !validSkillCategories[category] {
		return fmt.Errorf("invalid category %q (choose language, framework, tool, platform, domain, or soft)", skillsCategory)
	}
	if skillsSource != "" && !models.IsValidSource(skillsSource) {
		return fmt.Errorf("invalid source %q", skillsSource)
	}
	sinceDays, err := parseSinceDays(skillsSince)
	if err != nil {
		return err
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
	if _, err := skills.SyncDictionary(database, dictionary); err != nil {
		return err
	}

	stats, err := db.GetSkillStats(database, db.SkillStatsFilter{
		Limit:     skillsLimit,
		Category:  category,
		SinceDays: sinceDays,
		Source:    skillsSource,
		Company:   strings.TrimSpace(skillsCompany),
		Title:     strings.TrimSpace(skillsTitle),
		With:      strings.TrimSpace(skillsWith),
	})
	if err != nil {
		return err
	}

	filterSummary := skillsSource
	if filterSummary == "" {
		filterSummary = "all sources"
	}
	if skillsSince == "" {
		filterSummary += ", all time"
	} else {
		filterSummary += ", last " + skillsSince
	}
	var extraFilters []string
	if skillsCompany != "" {
		extraFilters = append(extraFilters, "company "+strings.TrimSpace(skillsCompany))
	}
	if skillsTitle != "" {
		extraFilters = append(extraFilters, "title contains "+strings.TrimSpace(skillsTitle))
	}
	if skillsWith != "" {
		extraFilters = append(extraFilters, "with "+strings.TrimSpace(skillsWith))
	}
	if category != "" {
		extraFilters = append(extraFilters, "category "+category)
	}
	if len(extraFilters) > 0 {
		filterSummary += ", " + strings.Join(extraFilters, ", ")
	}
	fmt.Printf("Postings analysed: %d  (%s)\n\n", stats.Postings, filterSummary)
	writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(writer, "RANK\tSKILL\tCATEGORY\tPOSTINGS\tSHARE")
	for i, stat := range stats.Skills {
		share := 0
		if stats.Postings > 0 {
			share = stat.Postings * 100 / stats.Postings
		}
		fmt.Fprintf(writer, "%3d\t%s\t%s\t%8d\t%4d%%\n",
			i+1, truncate(stat.Name, 25), truncate(stat.Category, 10), stat.Postings, share)
	}
	return writer.Flush()
}

func parseSinceDays(value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	if !strings.HasSuffix(value, "d") {
		return 0, fmt.Errorf("invalid since value %q (expected Nd, for example 30d)", value)
	}
	days, err := strconv.Atoi(strings.TrimSuffix(value, "d"))
	if err != nil || days < 1 {
		return 0, fmt.Errorf("invalid since value %q (expected a positive number of days, for example 30d)", value)
	}
	return days, nil
}
