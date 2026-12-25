package run

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/lichking21/GithubCrawler/internal/service"
)

func EnterTopic(scanner *bufio.Scanner) (string, error) {
	fmt.Printf("Enter search topic: ")

	if scanner.Scan() {
		return scanner.Text(), nil
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	return "", io.EOF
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
		topic, err := EnterTopic(scanner)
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

		err = s.StartScrapping(ctx, topic, results)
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
