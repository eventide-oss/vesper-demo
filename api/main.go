// The api component of the demo stack: it answers GET /api/status with the
// pull request and commit it was built from, the version of PostgreSQL and
// a count of visits it keeps in the database. It reaches the database by
// the name of its component, postgres, with the password Vesper generates
// for each preview (DATABASE_PASSWORD).
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Set at build time by the Dockerfile.
var (
	pullRequest = "local"
	commit      = "local"
)

type status struct {
	PullRequest string `json:"pullRequest"`
	Commit      string `json:"commit"`
	Database    string `json:"database,omitempty"`
	Visits      int64  `json:"visits,omitempty"`
	Error       string `json:"error,omitempty"`
}

func main() {
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword("postgres", os.Getenv("DATABASE_PASSWORD")),
		Host:     os.Getenv("DATABASE_HOST") + ":5432",
		Path:     "/postgres",
		RawQuery: "sslmode=disable&connect_timeout=3",
	}
	// The pool connects on first use, so the api starts even while the
	// database is still starting.
	pool, err := pgxpool.New(context.Background(), dsn.String())
	if err != nil {
		log.Fatalf("database configuration: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/status", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		s := status{PullRequest: pullRequest, Commit: commit}
		if err := visit(ctx, pool, &s); err != nil {
			log.Printf("database: %v", err)
			s.Error = "the database is not reachable yet"
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s)
	})

	server := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("api of pull request %s, commit %s, listening on :8080", pullRequest, commit)
	log.Fatal(server.ListenAndServe())
}

// visit records a visit and fills in the version of the database and the
// number of visits.
func visit(ctx context.Context, pool *pgxpool.Pool, s *status) error {
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS visits (at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `INSERT INTO visits DEFAULT VALUES`); err != nil {
		return err
	}
	if err := pool.QueryRow(ctx, `SELECT current_setting('server_version')`).Scan(&s.Database); err != nil {
		return err
	}
	s.Database = "PostgreSQL " + s.Database
	return pool.QueryRow(ctx, `SELECT count(*) FROM visits`).Scan(&s.Visits)
}
