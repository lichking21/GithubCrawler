package run

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/lichking21/GithubCrawler/internal/clients/ghclient"
	"github.com/lichking21/GithubCrawler/internal/service"
)

func readSearchInput(scanner *bufio.Scanner, prompt string) (string, error) {
	fmt.Print(prompt)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text()), nil
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	return "", io.EOF
}

func EnterSearchFilter(scanner *bufio.Scanner) (ghclient.SearchFilter, error) {
	var filter ghclient.SearchFilter
	var err error
	filter.Topic, err = readSearchInput(scanner, "Enter search topic (optional): ")
	if err != nil {
		return filter, err
	}
	filter.Language, err = readSearchInput(scanner, "Language (optional): ")
	if err != nil {
		return filter, err
	}
	stars, err := readSearchInput(scanner, "Minimum stars (optional): ")
	if err != nil {
		return filter, err
	}
	if stars != "" {
		filter.MinStars, err = strconv.Atoi(stars)
		if err != nil || filter.MinStars < 0 {
			return filter, fmt.Errorf("minimum stars must be a non-negative integer")
		}
	}
	filter.License, err = readSearchInput(scanner, "License (optional, e.g. mit): ")
	if err != nil {
		return filter, err
	}
	archived, err := readSearchInput(scanner, "Include archived repositories? (y/N): ")
	if err != nil {
		return filter, err
	}
	switch strings.ToLower(archived) {
	case "y", "yes":
		filter.IncludeArchived = true
	case "", "n", "no":
	default:
		return filter, fmt.Errorf("enter y or n")
	}
	pushedAfter, err := readSearchInput(scanner, "Pushed after (YYYY-MM-DD, optional): ")
	if err != nil {
		return filter, err
	}
	if pushedAfter != "" {
		date, err := time.Parse(time.DateOnly, pushedAfter)
		if err != nil {
			return filter, fmt.Errorf("invalid pushed-after date: %w", err)
		}
		filter.PushedAfter = &date
	}
	return filter, nil
}

func EnterResults(scanner *bufio.Scanner) (int, error) {
	fmt.Printf("\nEnter number of searching projects: ")

	if scanner.Scan() {
		return strconv.Atoi(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return -1, err
	}

	return -1, io.EOF
}

func EnterWorkers(scanner *bufio.Scanner) (int, error) {
	fmt.Printf("\nEnter number of workers: ")

	if scanner.Scan() {
		return strconv.Atoi(scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return -1, err
	}

	return -1, io.EOF
}

func RunUI(s *service.Service, ctx context.Context) error {
	scanner := bufio.NewScanner(os.Stdin)
	exportfile := "../projects.csv"
	fmt.Print("\033[H\033[2J")

	for {
		filter, err := EnterSearchFilter(scanner)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			fmt.Printf("Invalid input: {%v}", err)
			continue
		}

		results, err := EnterResults(scanner)
		if err != nil {
			fmt.Printf("Invalid input: {%v}", err)
			continue
		}

		workers, err := EnterWorkers(scanner)
		if err != nil {
			fmt.Printf("Invalid input: {%v}", err)
			continue
		}

		fmt.Print("\033[H\033[2J")
		err = s.NewTable(ctx)
		if err != nil {
			return fmt.Errorf("failed to create new table: {%v}", err)
		}

		err = s.StartScrapping(ctx, results, filter)
		if err != nil {
			return fmt.Errorf("failed to search for projects: {%v}", err)
		}

		// Main part
		err = s.RunWorkers(ctx, workers)
		if err != nil {
			return fmt.Errorf("failed to run workers: {%v}", err)
		}

		fmt.Printf("\nScraping finished! Enter command (get / q / exit) or press Enter for a new search: ")

		if scanner.Scan() {
			cmd := strings.ToLower(strings.TrimSpace(scanner.Text()))
			switch cmd {
			case "q", "quit", "exit":
				return nil
			case "get":
				err = s.GetProjects(ctx)
				if err != nil {
					return fmt.Errorf("failed to get projects: {%v}", err)
				}
				fmt.Printf("\nPress Enter to continue...")
			case "del":
				err = s.DeleteProjects(ctx)
				if err != nil {
					return fmt.Errorf("failed to delete projects: {%v}", err)
				}
				fmt.Printf("\nPress Enter to continue...")
			case "export":
				err = s.ExportProjects(ctx, exportfile)
				if err != nil {
					return fmt.Errorf("failed to export porjects: {%v}", err)
				}
				fmt.Printf("\nPress Enter to continue...")
			}
		}
	}
}
