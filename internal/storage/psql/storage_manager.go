package storage

import (
	"context"
	"fmt"
	"os"
)

func (dbc *DbClient) CreateTable(ctx context.Context) error {
	sqlString := `
	CREATE TABLE IF NOT EXISTS public.projects (
		id SERIAL PRIMARY KEY,
		url TEXT NOT NULL,
		title TEXT NOT NULL,
		summary TEXT NOT NULL
	)`

	table, err := dbc.client.Exec(ctx, sqlString)
	if err != nil {
		return fmt.Errorf("failed to create table: {%w}", err)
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

func (dbc *DbClient) NewProject(url string, title string, summary string) *Project {
	return &Project{
		Url:     url,
		Title:   title,
		Summary: summary}
}

func (dbc *DbClient) AddProject(ctx context.Context, project *Project) error {
	sqlString := `
		INSERT INTO public.projects (url, title, summary)
		VALUES ($1, $2, $3)
		ON CONFLICT (url) DO NOTHING`

	_, err := dbc.client.Exec(ctx, sqlString, project.Url, project.Title, project.Summary)
	if err != nil {
		return fmt.Errorf("failed to insert project into table: {%w}", err)
	}

	return nil
}

func (dbc *DbClient) SelectProjects(ctx context.Context) error {
	sqlString := `SELECT * FROM public.projects`

	rows, err := dbc.client.Query(ctx, sqlString)
	if err != nil {
		return fmt.Errorf("failed to select projects from table: {%w}", err)
	}
	defer rows.Close()

	projects := []Project{}

	for rows.Next() {
		p := Project{}
		err := rows.Scan(&p.Id, &p.Url, &p.Title, &p.Summary)
		if err != nil {
			fmt.Printf("(ERROR) >> failed to get project %d. %s", p.Id, p.Title)
			continue
		}

		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to iterate projects: {%w}", err)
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
	sqlString := `SELECT id, url, title, summary FROM public.projects ORDER BY id DESC`

	rows, err := dbc.client.Query(ctx, sqlString)
	if err != nil {
		return nil, fmt.Errorf("failed to select projects from table: {%w}", err)
	}
	defer rows.Close()

	var projects []Project

	for rows.Next() {
		p := Project{}
		err := rows.Scan(&p.Id, &p.Url, &p.Title, &p.Summary)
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
