package db

import (
	"database/sql"
	"fmt"
	"strings"
)

type SkillStatsFilter struct {
	Limit     int
	Category  string
	SinceDays int
	Source    string
	Company   string
	Title     string
	With      string
}

type SkillStat struct {
	Name     string
	Category string
	Postings int
}

type SkillStats struct {
	Postings int
	Skills   []SkillStat
}

func GetSkillStats(database *sql.DB, filter SkillStatsFilter) (SkillStats, error) {
	where := []string{"1 = 1"}
	args := []any{}

	if filter.SinceDays > 0 {
		where = append(where, "date(j.date_seen) >= date('now', ?)")
		args = append(args, fmt.Sprintf("-%d days", filter.SinceDays))
	}
	if filter.Source != "" {
		where = append(where, "j.source = ?")
		args = append(args, filter.Source)
	}
	if filter.Company != "" {
		where = append(where, "j.company = ? COLLATE NOCASE")
		args = append(args, filter.Company)
	}
	if filter.Title != "" {
		where = append(where, "j.title LIKE ? COLLATE NOCASE")
		args = append(args, "%"+filter.Title+"%")
	}
	if filter.With != "" {
		where = append(where, `EXISTS (
			SELECT 1 FROM job_skills filter_js
			JOIN skills filter_skill ON filter_skill.id = filter_js.skill_id
			WHERE filter_js.job_id = j.id AND (
				filter_skill.name = ? COLLATE NOCASE OR EXISTS (
					SELECT 1 FROM skill_aliases filter_alias
					WHERE filter_alias.skill_id = filter_skill.id
					AND filter_alias.alias = ? COLLATE NOCASE
				)
			)
		)`)
		args = append(args, filter.With, filter.With)
	}
	whereSQL := strings.Join(where, " AND ")
	base := `FROM jobs j
		JOIN job_skill_extractions extracted ON extracted.job_id = j.id
		WHERE ` + whereSQL

	var stats SkillStats
	if err := database.QueryRow("SELECT COUNT(*) "+base, args...).Scan(&stats.Postings); err != nil {
		return SkillStats{}, fmt.Errorf("count analysed postings: %w", err)
	}

	query := `SELECT s.name, COALESCE(s.category, ''), COUNT(DISTINCT js.job_id)
		FROM skills s
		JOIN job_skills js ON js.skill_id = s.id
		JOIN job_skill_extractions extracted ON extracted.job_id = js.job_id
		JOIN jobs j ON j.id = js.job_id
		WHERE ` + whereSQL
	queryArgs := append([]any(nil), args...)
	if filter.Category != "" {
		query += " AND s.category = ? COLLATE NOCASE"
		queryArgs = append(queryArgs, filter.Category)
	}
	query += " GROUP BY s.id, s.name, s.category ORDER BY COUNT(DISTINCT js.job_id) DESC, s.name COLLATE NOCASE ASC LIMIT ?"
	queryArgs = append(queryArgs, filter.Limit)

	rows, err := database.Query(query, queryArgs...)
	if err != nil {
		return SkillStats{}, fmt.Errorf("query skill statistics: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var stat SkillStat
		if err := rows.Scan(&stat.Name, &stat.Category, &stat.Postings); err != nil {
			return SkillStats{}, fmt.Errorf("scan skill statistics: %w", err)
		}
		stats.Skills = append(stats.Skills, stat)
	}
	if err := rows.Err(); err != nil {
		return SkillStats{}, fmt.Errorf("read skill statistics: %w", err)
	}
	return stats, nil
}
