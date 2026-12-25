package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	pstorage "github.com/lichking21/GithubCrawler/internal/storage/psql"
)

func TestTemplatesRender(t *testing.T) {
	status := ScrapeStatus{
		Status:    "scraping",
		Topic:     "go",
		Limit:     10,
		Workers:   2,
		Total:     10,
		Processed: 4,
	}
	projects := []pstorage.Project{
		{
			Id:      1,
			Url:     "https://github.com/example/repo",
			Title:   "repo",
			Summary: "summary",
		},
	}

	data := struct {
		Status   ScrapeStatus
		Projects any
	}{
		Status:   status,
		Projects: projects,
	}

	for _, tc := range []struct {
		name string
		data any
	}{
		{name: "index", data: data},
		{name: "status", data: status},
		{name: "table", data: projects},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := tmpl.ExecuteTemplate(&buf, tc.name, tc.data); err != nil {
				t.Fatalf("render %s: %v", tc.name, err)
			}
			if buf.Len() == 0 {
				t.Fatalf("render %s produced empty output", tc.name)
			}
		})
	}
}

func TestHandleDeleteResultsRejectsActiveScrape(t *testing.T) {
	globalStatus.Mu.Lock()
	previous := globalStatus.ScrapeStatus
	globalStatus.Status = "scraping"
	globalStatus.Mu.Unlock()
	t.Cleanup(func() {
		globalStatus.Mu.Lock()
		globalStatus.ScrapeStatus = previous
		globalStatus.Mu.Unlock()
	})

	// No service is needed: the request must be rejected before touching storage.
	req := httptest.NewRequest(http.MethodDelete, "/api/results", nil)
	rec := httptest.NewRecorder()
	HandleDeleteResults(nil)(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d", http.StatusConflict, rec.Code)
	}
}
