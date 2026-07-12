package web

import (
	"context"
	"embed"
	"encoding/csv"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/lichking21/GithubCrawler/internal/service"
)

//go:embed templates/*
var templateFS embed.FS

// Compiling templates at startup
var tmpl = template.Must(template.ParseFS(templateFS,
	"templates/index.html",
	"templates/status.html",
	"templates/table.html",
))

// ScrapeState maintains thread-safe scraping progress state
type ScrapeState struct {
	Mu        sync.RWMutex
	Topic     string
	Limit     int
	Workers   int
	Status    string // "idle", "scraping", "completed", "failed"
	Total     int
	Processed int
	Error     string
	StartTime time.Time
}

// Progress calculates the percentage progress
func (s *ScrapeState) Progress() int {
	if s.Total <= 0 {
		return 0
	}
	prog := (s.Processed * 100) / s.Total
	if prog > 100 {
		return 100
	}
	return prog
}

// Copy performs a safe deep copy of the state fields under a lock to prevent template data races
func (s *ScrapeState) Copy() ScrapeState {
	return ScrapeState{
		Topic:     s.Topic,
		Limit:     s.Limit,
		Workers:   s.Workers,
		Status:    s.Status,
		Total:     s.Total,
		Processed: s.Processed,
		Error:     s.Error,
		StartTime: s.StartTime,
	}
}

// Global active scrape status
var globalStatus = &ScrapeState{
	Status: "idle",
}

// StartServer sets up the web server routes and listens on the given port
func StartServer(s *service.Service, port string) error {
	mux := http.NewServeMux()

	// 1. GET / - Renders the main dashboard page
	mux.HandleFunc("GET /", handleIndex(s))

	// 2. POST /api/scrape - Starts background scraping
	mux.HandleFunc("POST /api/scrape", handleScrape(s))

	// 3. GET /api/status - Returns status partial for HTMX polling
	mux.HandleFunc("GET /api/status", handleStatus)

	// 4. GET /api/results - Returns table of projects
	mux.HandleFunc("GET /api/results", handleResults(s))

	// 5. DELETE /api/results - Clears database
	mux.HandleFunc("DELETE /api/results", handleDeleteResults(s))

	// 6. GET /api/export - Streams CSV export
	mux.HandleFunc("GET /api/export", handleExport(s))

	log.Printf("[WEB SERVER] Starting production-ready dashboard on http://localhost%s\n", port)
	return http.ListenAndServe(port, mux)
}

// handleIndex renders index.html with current status and list of projects
func handleIndex(s *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// 1. Fetch current projects from PostgreSQL database
		projects, err := s.FetchProjects(ctx)
		if err != nil {
			log.Printf("[WARN] Failed to fetch initial projects: %v", err)
			projects = nil
		}

		globalStatus.Mu.RLock()
		statusCopy := globalStatus.Copy()
		globalStatus.Mu.RUnlock()

		data := struct {
			Status   ScrapeState
			Projects any
		}{
			Status:   statusCopy,
			Projects: projects,
		}

		w.Header().Set("Content-Type", "text/html")
		if err := tmpl.ExecuteTemplate(w, "index", data); err != nil {
			log.Printf("[ERROR] Template error: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// handleScrape triggers the scraping flow in the background
func handleScrape(s *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		topic := r.FormValue("topic")
		limitStr := r.FormValue("limit")
		workersStr := r.FormValue("workers")

		limit, err := strconv.Atoi(limitStr)
		if err != nil || limit <= 0 {
			limit = 100
		}
		workers, err := strconv.Atoi(workersStr)
		if err != nil || workers <= 0 {
			workers = 5
		}

		globalStatus.Mu.Lock()
		if globalStatus.Status == "scraping" {
			globalStatus.Mu.Unlock()
			http.Error(w, "Scraping already in progress", http.StatusConflict)
			return
		}

		// Initialize active scrape status
		globalStatus.Topic = topic
		globalStatus.Limit = limit
		globalStatus.Workers = workers
		globalStatus.Status = "scraping"
		globalStatus.Processed = 0
		globalStatus.Total = limit
		globalStatus.Error = ""
		globalStatus.StartTime = time.Now()
		globalStatus.Mu.Unlock()

		// Launch background scraper processing context
		ctx := context.Background()
		go func() {
			// Record the starting row count in PostgreSQL so we only count new elements as progress
			var startCount int
			if count, err := s.GetProjectsCount(ctx); err == nil {
				startCount = count
			}

			// Background loop to poll DB count periodically to update the HTMX progress bar
			stopChan := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(1)
			go func() {
				defer wg.Done()
				ticker := time.NewTicker(1 * time.Second)
				defer ticker.Stop()
				for {
					select {
					case <-stopChan:
						return
					case <-ticker.C:
						// Here we fetch count of rows in the PostgreSQL database to track real-time progress
						if currentCount, err := s.GetProjectsCount(ctx); err == nil {
							diff := currentCount - startCount
							if diff < 0 {
								diff = currentCount // db cleared mid-scraping
							}
							globalStatus.Mu.Lock()
							globalStatus.Processed = diff
							globalStatus.Mu.Unlock()
						}
					}
				}
			}()

			log.Printf("[SCRAPE] Starting GitHub scrape for topic: '%s' with %d workers\n", topic, workers)

			// 1. Start scraping and publishing tasks to RabbitMQ
			// Calls `s.StartScrapping` which connects to GitHub, filters via Redis, and publishes tasks to RabbitMQ
			err := s.StartScrapping(ctx, topic, limit)
			if err != nil {
				close(stopChan)
				wg.Wait()

				log.Printf("[ERROR] Scraper failed at task preparation: %v\n", err)
				globalStatus.Mu.Lock()
				globalStatus.Status = "failed"
				globalStatus.Error = fmt.Sprintf("Task preparation failed: %v", err)
				globalStatus.Mu.Unlock()
				return
			}

			// 2. Spawn consumer workers to fetch READMEs, ask Gemini/LLM, and save into PostgreSQL DB.
			err = s.RunWorkers(ctx, workers)

			// Stop the background progress poller
			close(stopChan)
			wg.Wait()

			// Perform final progress synchronization from PostgreSQL
			if currentCount, err := s.GetProjectsCount(ctx); err == nil {
				diff := currentCount - startCount
				if diff < 0 {
					diff = currentCount
				}
				globalStatus.Mu.Lock()
				globalStatus.Processed = diff
				globalStatus.Mu.Unlock()
			}

			globalStatus.Mu.Lock()
			if err != nil {
				log.Printf("[ERROR] Scraper failed during execution: %v\n", err)
				globalStatus.Status = "failed"
				globalStatus.Error = fmt.Sprintf("Worker execution failed: %v", err)
			} else {
				log.Printf("[SUCCESS] Scraper completed. Processed: %d projects\n", globalStatus.Processed)
				globalStatus.Status = "completed"
			}
			globalStatus.Mu.Unlock()
		}()

		// Return initial scraping status partial immediately
		globalStatus.Mu.RLock()
		statusCopy := globalStatus.Copy()
		globalStatus.Mu.RUnlock()

		w.Header().Set("Content-Type", "text/html")
		_ = tmpl.ExecuteTemplate(w, "status", statusCopy)
	}
}

// handleStatus returns the status block. If completed, triggers table refresh via HTMX headers
func handleStatus(w http.ResponseWriter, r *http.Request) {
	globalStatus.Mu.RLock()
	statusCopy := globalStatus.Copy()
	globalStatus.Mu.RUnlock()

	// If background scraping completed, attach the header to notify HTMX results table to refresh
	if statusCopy.Status == "completed" {
		w.Header().Set("HX-Trigger", "refresh-table")
	}

	w.Header().Set("Content-Type", "text/html")
	_ = tmpl.ExecuteTemplate(w, "status", statusCopy)
}

// handleResults fetches all items from the database and renders the results table
func handleResults(s *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Retrieve the records from PostgreSQL Database
		projects, err := s.FetchProjects(ctx)
		if err != nil {
			log.Printf("[ERROR] Failed to fetch projects: %v", err)
			http.Error(w, fmt.Sprintf("Database query failed: %v", err), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html")
		_ = tmpl.ExecuteTemplate(w, "table", projects)
	}
}

// handleDeleteResults clears PostgreSQL projects table and renders the empty table view
func handleDeleteResults(s *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		log.Println("[DB] Truncating table 'projects'...")

		// Truncate table in PostgreSQL
		err := s.DeleteProjects(ctx)
		if err != nil {
			log.Printf("[ERROR] Failed to clear DB: %v", err)
			http.Error(w, fmt.Sprintf("Failed to clear DB: %v", err), http.StatusInternalServerError)
			return
		}

		// Reset active state to idle so user can start fresh
		globalStatus.Mu.Lock()
		if globalStatus.Status != "scraping" {
			globalStatus.Status = "idle"
			globalStatus.Processed = 0
			globalStatus.Error = ""
		}
		globalStatus.Mu.Unlock()

		w.Header().Set("Content-Type", "text/html")
		_ = tmpl.ExecuteTemplate(w, "table", nil)
	}
}

// handleExport reads PostgreSQL projects and writes them directly as a CSV download
func handleExport(s *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Read PostgreSQL data directly
		projects, err := s.FetchProjects(ctx)
		if err != nil {
			log.Printf("[ERROR] Failed to export projects: %v", err)
			http.Error(w, "Export failed", http.StatusInternalServerError)
			return
		}

		// Set response headers for immediate attachment download
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename=github_scraped_projects.csv")

		csvWriter := csv.NewWriter(w)
		defer csvWriter.Flush()

		// Write Header Row
		_ = csvWriter.Write([]string{"ID", "Repo Name", "Link", "Description/Summary"})

		// Write Rows
		for _, p := range projects {
			row := []string{
				strconv.FormatUint(p.Id, 10),
				p.Title,
				p.Url,
				p.Summary,
			}
			_ = csvWriter.Write(row)
		}
	}
}
