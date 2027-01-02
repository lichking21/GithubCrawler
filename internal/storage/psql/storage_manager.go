package storage

import (
	"context"
	"fmt"
	"os"
	"time"
)

func (dbc *DbClient) CreateTable(ctx context.Context) error {
	sqlString := `
	CREATE TABLE IF NOT EXISTS public.projects (
		id SERIAL PRIMARY KEY,
		url TEXT NOT NULL,
		title TEXT NOT NULL,
		summary TEXT NOT NULL,
		language VARCHAR,
		stars_count INT,
		forks_count INT,
		open_issues_count INT,
		topics TEXT[],
		license TEXT,
		archived BOOLEAN,
		pushed_at TIMESTAMPTZ,
		updated_at TIMESTAMPTZ,
		fetched_at TIMESTAMPTZ
	)`

	table, err := dbc.client.Exec(ctx, sqlString)
	if err != nil {
		return fmt.Errorf("failed to create table: {%w}", err)
	}

	// Extend existing installations without deleting previously collected projects.
	migration := `
		ALTER TABLE public.projects
			ADD COLUMN IF NOT EXISTS language VARCHAR,
			ADD COLUMN IF NOT EXISTS stars_count INT,
			ADD COLUMN IF NOT EXISTS forks_count INT,
			ADD COLUMN IF NOT EXISTS open_issues_count INT,
			ADD COLUMN IF NOT EXISTS topics TEXT[],
			ADD COLUMN IF NOT EXISTS license TEXT,
			ADD COLUMN IF NOT EXISTS archived BOOLEAN,
			ADD COLUMN IF NOT EXISTS pushed_at TIMESTAMPTZ,
			ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ,
			ADD COLUMN IF NOT EXISTS fetched_at TIMESTAMPTZ`
	if _, err := dbc.client.Exec(ctx, migration); err != nil {
		return fmt.Errorf("failed to add project metadata columns: %w", err)
	}

	uniqStr := `
		CREATE UNIQUE INDEX IF NOT EXISTS unique_projects_url
		ON public.projects(url)`

	if _, err := dbc.client.Exec(ctx, uniqStr); err != nil {
		return fmt.Errorf("failed to create unique index: {%w}", err)
	}

	fmt.Printf("(DEBUG) >> Table %s was created\n", table.String())

	return nil
}

func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func (dbc *DbClient) NewProject(url string, title string, summary string, language string, starsCount int,
	forksCount int, openIssuesCount int, topics []string, license string, archived bool,
	pushedAt time.Time, updatedAt time.Time, fetchedAt time.Time) *Project {
	return &Project{
		Url:             url,
		Title:           title,
		Summary:         summary,
		Language:        language,
		StarsCount:      starsCount,
		ForksCount:      forksCount,
		OpenIssuesCount: openIssuesCount,
		License:         license,
		Topics:          topics,
		Archived:        archived,
		PushedAt:        optionalTime(pushedAt),
		UpdatedAt:       optionalTime(updatedAt),
		FetchedAt:       optionalTime(fetchedAt),
	}
}

func (dbc *DbClient) AddProject(ctx context.Context, project *Project) error {
	sqlString := `
		INSERT INTO public.projects (url, title, summary, language, stars_count, forks_count,
		open_issues_count, topics, license, archived, pushed_at, updated_at, fetched_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (url) DO NOTHING`

	_, err := dbc.client.Exec(ctx, sqlString,
		project.Url, project.Title, project.Summary, project.Language,
		project.StarsCount, project.ForksCount, project.OpenIssuesCount,
		project.Topics, project.License, project.Archived,
		project.PushedAt, project.UpdatedAt, project.FetchedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert project into table: {%w}", err)
	}

	return nil
}

func (dbc *DbClient) SelectProjects(ctx context.Context) error {
	projects, err := dbc.FetchProjects(ctx)
	if err != nil {
		return err
	}

	for _, p := range projects {
		fmt.Println(p.Id, p.Url, p.Title, p.Summary)
	}

	return nil
}

func (dbc *DbClient) TruncateProjects(ctx context.Context) error {
	sqlString := `TRUNCATE TABLE public.projects RESTART IDENTITY`

	_, err := dbc.client.Exec(ctx, sqlString)
	if err != nil {
		return fmt.Errorf("failed to truncate table: {%w}", err)
	}

	return nil
}

func (dbc *DbClient) CopyProjects(ctx context.Context, exportFile string) error {
	conn, err := dbc.client.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("failed to get connection from the pool: {%w}", err)
	}
	defer conn.Release()

	file, err := os.Create(exportFile)
	if err != nil {
		return fmt.Errorf("failed to create export file: {%w}", err)
	}
	defer file.Close()

	sqlString := `COPY (SELECT id, url, title, summary FROM public.projects)
				TO STDOUT WITH CSV HEADER`

	_, err = conn.Conn().PgConn().CopyTo(ctx, file, sqlString)
	if err != nil {
		return fmt.Errorf("failed to copy data to csv: {%w}", err)
	}

	return nil
}

func (dbc *DbClient) GetProjectsCount(ctx context.Context) (int, error) {
	var count int
	err := dbc.client.QueryRow(ctx, "SELECT COUNT(*) FROM public.projects").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get projects count: {%w}", err)
	}
	return count, nil
}

func (dbc *DbClient) FetchProjects(ctx context.Context) ([]Project, error) {
	sqlString := `
		SELECT id, url, title, summary,
			COALESCE(language, ''), COALESCE(stars_count, 0),
			COALESCE(forks_count, 0), COALESCE(open_issues_count, 0),
			COALESCE(topics, ARRAY[]::TEXT[]), COALESCE(license, ''),
			COALESCE(archived, FALSE), pushed_at, updated_at, fetched_at
		FROM public.projects ORDER BY id DESC`

	rows, err := dbc.client.Query(ctx, sqlString)
	if err != nil {
		return nil, fmt.Errorf("failed to select projects from table: {%w}", err)
	}
	defer rows.Close()

	var projects []Project

	for rows.Next() {
		p := Project{}
		err := rows.Scan(
			&p.Id, &p.Url, &p.Title, &p.Summary, &p.Language,
			&p.StarsCount, &p.ForksCount, &p.OpenIssuesCount,
			&p.Topics, &p.License, &p.Archived,
			&p.PushedAt, &p.UpdatedAt, &p.FetchedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan project row: {%w}", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate projects: {%w}", err)
	}

	return projects, nil
}
