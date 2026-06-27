package storage

import (
	"context"
	"fmt"
)

func (dbc *DbClient) CreateTable(ctx context.Context) error {
	sqlString := `
	CREATE TABLE IF NOT EXISTS projects (
		id SERIAL PRIMARY KEY,
		url TEXT NOT NULL,
		title TEXT NOT NULL,
		summary TEXT NOT NULL
	)`

	table, err := dbc.client.Exec(ctx, sqlString)
	if err != nil {
		return fmt.Errorf("failed to create table: {%w}", err)
	}

	fmt.Printf("(DEBUG) >> Table %s was created", table.String())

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
		INSERT INTO projects (url, title, summary)
		VALUES ($1, $2, $3)`

	_, err := dbc.client.Exec(ctx, sqlString, project.Url, project.Title, project.Summary)
	if err != nil {
		return fmt.Errorf("failed to insert project into table: {%w}", err)
	}

	return nil
}
