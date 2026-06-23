package api

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func newFilterTestDB(t *testing.T) *sql.DB {
	t.Helper()
	conn, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	_, err = conn.Exec(`CREATE TABLE jobs (
		hash          TEXT    PRIMARY KEY,
		title         TEXT    NOT NULL,
		company       TEXT    NOT NULL,
		url           TEXT    NOT NULL,
		source        TEXT    NOT NULL,
		description   TEXT    NOT NULL DEFAULT '',
		ai_score      REAL    NOT NULL DEFAULT 0,
		ai_summary    TEXT    NOT NULL DEFAULT '',
		status        TEXT    NOT NULL DEFAULT 'new',
		discovered_at DATETIME NOT NULL,
		updated_at    DATETIME NOT NULL
	)`)
	if err != nil {
		t.Fatalf("create table: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

type filterTestJob struct {
	hash    string
	title   string
	company string
	status  string
	score   float64
}

func insertFilterJobs(t *testing.T, conn *sql.DB, jobs []filterTestJob) {
	t.Helper()
	ts := time.Now().UTC().Format("2006-01-02 15:04:05")
	for _, j := range jobs {
		_, err := conn.Exec(
			`INSERT INTO jobs (hash, title, company, url, source, ai_score, status, discovered_at, updated_at)
			 VALUES (?, ?, ?, 'http://example.com', 'test', ?, ?, ?, ?)`,
			j.hash, j.title, j.company, j.score, j.status, ts, ts,
		)
		if err != nil {
			t.Fatalf("insert %q: %v", j.hash, err)
		}
	}
}

func TestListJobsFiltered_NoFilter(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Go Engineer", company: "Acme", status: "new", score: 80},
		{hash: "b", title: "React Dev", company: "Beta", status: "saved", score: 60},
	})
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Sort: "discovered_at", Order: "desc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
}

func TestListJobsFiltered_TitleFilter(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Go Engineer", company: "Acme", status: "new", score: 80},
		{hash: "b", title: "React Developer", company: "Beta", status: "new", score: 70},
	})
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Title: "go", Sort: "discovered_at", Order: "desc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if !strings.Contains(strings.ToLower(jobs[0].Title), "go") {
		t.Errorf("expected title to contain 'go', got %q", jobs[0].Title)
	}
}

func TestListJobsFiltered_TitleFilterCaseInsensitive(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Senior GO Engineer", company: "X", status: "new", score: 80},
		{hash: "b", title: "React Dev", company: "X", status: "new", score: 70},
	})
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Title: "go", Sort: "discovered_at", Order: "desc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 || jobs[0].Hash != "a" {
		t.Fatalf("expected 1 job with hash 'a', got %d jobs", len(jobs))
	}
}

func TestListJobsFiltered_CompanyFilter(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Engineer", company: "Acme Corp", status: "new", score: 80},
		{hash: "b", title: "Developer", company: "Beta Inc", status: "new", score: 70},
	})
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Company: "ACME", Sort: "discovered_at", Order: "desc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 || jobs[0].Hash != "a" {
		t.Fatalf("expected 1 job with hash 'a', got %d jobs", len(jobs))
	}
}

func TestListJobsFiltered_StatusFilter(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Job A", company: "X", status: "new", score: 80},
		{hash: "b", title: "Job B", company: "X", status: "saved", score: 60},
		{hash: "c", title: "Job C", company: "X", status: "rejected", score: 40},
	})
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Status: "saved", Sort: "discovered_at", Order: "desc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 || jobs[0].Status != "saved" {
		t.Fatalf("expected 1 saved job, got %d jobs", len(jobs))
	}
}

func TestListJobsFiltered_ScoreRange(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Job A", company: "X", status: "new", score: 90},
		{hash: "b", title: "Job B", company: "X", status: "new", score: 50},
		{hash: "c", title: "Job C", company: "X", status: "new", score: 10},
	})
	min, max := 40.0, 80.0
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{
		ScoreMin: &min, ScoreMax: &max,
		Sort: "ai_score", Order: "desc",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 1 || jobs[0].Hash != "b" {
		t.Fatalf("expected 1 job with hash 'b', got %d jobs", len(jobs))
	}
}

func TestListJobsFiltered_SortByScoreAsc(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Job A", company: "X", status: "new", score: 30},
		{hash: "b", title: "Job B", company: "X", status: "new", score: 90},
		{hash: "c", title: "Job C", company: "X", status: "new", score: 60},
	})
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Sort: "ai_score", Order: "asc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 3 {
		t.Fatalf("expected 3 jobs, got %d", len(jobs))
	}
	for i := 1; i < len(jobs); i++ {
		if jobs[i].AiScore < jobs[i-1].AiScore {
			t.Errorf("expected ascending order, got %.0f after %.0f at index %d",
				jobs[i].AiScore, jobs[i-1].AiScore, i)
		}
	}
}

func TestListJobsFiltered_InvalidSortDefaultsToDiscoveredAt(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Job A", company: "X", status: "new", score: 80},
	})
	// An invalid sort value must not cause an error or SQL injection.
	_, err := listJobsFiltered(context.Background(), conn, JobFilter{
		Sort:  "1=1; DROP TABLE jobs; --",
		Order: "asc",
	})
	if err != nil {
		t.Fatalf("invalid sort should not error: %v", err)
	}
	// Table must still exist.
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Sort: "discovered_at", Order: "desc"})
	if err != nil {
		t.Fatalf("table was dropped or query failed: %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job after injection attempt, got %d", len(jobs))
	}
}

func TestListJobsFiltered_EmptyTableReturnsEmpty(t *testing.T) {
	conn := newFilterTestDB(t)
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Sort: "discovered_at", Order: "desc"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if jobs != nil {
		t.Fatalf("expected nil slice for empty table, got %v", jobs)
	}
}

func TestListJobsFiltered_Pagination(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Job A", company: "X", status: "new", score: 90},
		{hash: "b", title: "Job B", company: "X", status: "new", score: 80},
		{hash: "c", title: "Job C", company: "X", status: "new", score: 70},
		{hash: "d", title: "Job D", company: "X", status: "new", score: 60},
		{hash: "e", title: "Job E", company: "X", status: "new", score: 50},
	})
	page1, err := listJobsFiltered(context.Background(), conn, JobFilter{Sort: "ai_score", Order: "desc", Limit: 2, Offset: 0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page1) != 2 {
		t.Fatalf("expected 2 jobs on page 1, got %d", len(page1))
	}
	if page1[0].Hash != "a" || page1[1].Hash != "b" {
		t.Errorf("unexpected page 1 order: %v, %v", page1[0].Hash, page1[1].Hash)
	}

	page2, err := listJobsFiltered(context.Background(), conn, JobFilter{Sort: "ai_score", Order: "desc", Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page2) != 2 {
		t.Fatalf("expected 2 jobs on page 2, got %d", len(page2))
	}
	if page2[0].Hash != "c" || page2[1].Hash != "d" {
		t.Errorf("unexpected page 2 order: %v, %v", page2[0].Hash, page2[1].Hash)
	}
}

func TestListJobsFiltered_OffsetBeyondTotal(t *testing.T) {
	conn := newFilterTestDB(t)
	insertFilterJobs(t, conn, []filterTestJob{
		{hash: "a", title: "Job A", company: "X", status: "new", score: 80},
	})
	jobs, err := listJobsFiltered(context.Background(), conn, JobFilter{Sort: "discovered_at", Order: "desc", Limit: 20, Offset: 100})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 0 {
		t.Fatalf("expected 0 jobs past total, got %d", len(jobs))
	}
}
