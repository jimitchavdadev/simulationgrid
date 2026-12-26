package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

func parseAllowedOrigins(raw string) map[string]bool {
	origins := map[string]bool{}
	if strings.TrimSpace(raw) == "" {
		raw = "http://localhost:13905,http://127.0.0.1:13905"
	}
	for _, item := range strings.Split(raw, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed != "" && trimmed != "*" {
			origins[trimmed] = true
		}
	}
	return origins
}

func corsMiddleware(allowed map[string]bool, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			if !allowed[origin] {
				if r.Method == http.MethodOptions {
					http.Error(w, "origin not allowed", http.StatusForbidden)
					return
				}
			} else {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			}
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var totalJobs, onlineWorkers int
	var avgDur sql.NullFloat64
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM simulation_jobs`).Scan(&totalJobs)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM workers WHERE status='online'`).Scan(&onlineWorkers)
	_ = s.db.QueryRow(`SELECT AVG(duration_ms) FROM simulation_jobs`).Scan(&avgDur)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# HELP simulationgrid_jobs_total Total scheduled simulation jobs\n")
	fmt.Fprintf(w, "# TYPE simulationgrid_jobs_total counter\n")
	fmt.Fprintf(w, "simulationgrid_jobs_total %d\n", totalJobs)
	fmt.Fprintf(w, "# HELP simulationgrid_workers_online Online compute workers\n")
	fmt.Fprintf(w, "# TYPE simulationgrid_workers_online gauge\n")
	fmt.Fprintf(w, "simulationgrid_workers_online %d\n", onlineWorkers)
	fmt.Fprintf(w, "# HELP simulationgrid_avg_duration_ms Mean job duration in milliseconds\n")
	fmt.Fprintf(w, "# TYPE simulationgrid_avg_duration_ms gauge\n")
	fmt.Fprintf(w, "simulationgrid_avg_duration_ms %.2f\n", avgDur.Float64)
}

func newMux(db *sql.DB) http.Handler {
	s := &Server{db: db}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/overview", s.handleOverview)
	mux.HandleFunc("/api/experiments", s.handleCreateExperiment)
	mux.HandleFunc("/api/jobs/schedule", s.handleScheduleJob)
	mux.HandleFunc("/api/workers/register", s.handleRegisterWorker)
	mux.HandleFunc("/metrics", s.handleMetrics)
	return corsMiddleware(parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS")), mux)
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://simulationgrid:simulationgrid_dev_password@127.0.0.1:16305/simulationgrid?sslmode=disable"
	}
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "14905"
	}
	if _, err := strconv.Atoi(port); err != nil {
		port = "14905"
	}
	host := os.Getenv("API_HOST")
	if host == "" {
		host = "127.0.0.1"
	}

	var db *sql.DB
	var err error
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil {
			if pingErr := db.Ping(); pingErr == nil {
				break
			} else {
				err = pingErr
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	if err := initSchema(db); err != nil {
		log.Fatalf("failed to init schema: %v", err)
	}
	log.Printf("SimulationGrid Go API listening on %s:%s", host, port)
	log.Fatal(http.ListenAndServe(host+":"+port, newMux(db)))
}
