package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type Worker struct {
	ID          int    `json:"id"`
	Hostname    string `json:"hostname"`
	Region      string `json:"region"`
	CPUCores    int    `json:"cpu_cores"`
	MaxSlots    int    `json:"max_slots"`
	ActiveSlots int    `json:"active_slots"`
	Status      string `json:"status"`
}

type Experiment struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Solver     string `json:"solver"`
	CPULimit   int    `json:"cpu_limit"`
	MemMB      int    `json:"mem_mb"`
	Iterations int    `json:"iterations"`
	CreatedAt  string `json:"created_at"`
}

type SimulationJob struct {
	ID               int     `json:"id"`
	ExperimentID     int     `json:"experiment_id"`
	ExperimentName   string  `json:"experiment_name"`
	Solver           string  `json:"solver"`
	WorkerID         int     `json:"worker_id"`
	WorkerHostname   string  `json:"worker_hostname"`
	Seed             int     `json:"seed"`
	Status           string  `json:"status"`
	DurationMS       int     `json:"duration_ms"`
	ConvergenceError float64 `json:"convergence_error"`
	ArtifactURI      string  `json:"artifact_uri"`
	Logs             string  `json:"logs"`
	CreatedAt        string  `json:"created_at"`
}

type OverviewResponse struct {
	Workers     []Worker        `json:"workers"`
	Experiments []Experiment    `json:"experiments"`
	Jobs        []SimulationJob `json:"jobs"`
	Summary     struct {
		TotalWorkers   int     `json:"total_workers"`
		TotalJobs      int     `json:"total_jobs"`
		CompletedJobs  int     `json:"completed_jobs"`
		AvgDurationMS  float64 `json:"avg_duration_ms"`
		BestError      float64 `json:"best_error"`
	} `json:"summary"`
}

type Server struct {
	db *sql.DB
}

func initSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS workers (
		id SERIAL PRIMARY KEY,
		hostname TEXT NOT NULL UNIQUE,
		region TEXT NOT NULL,
		cpu_cores INTEGER NOT NULL,
		max_slots INTEGER NOT NULL,
		active_slots INTEGER NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'online'
	);
	CREATE TABLE IF NOT EXISTS experiments (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		solver TEXT NOT NULL,
		cpu_limit INTEGER NOT NULL,
		mem_mb INTEGER NOT NULL,
		iterations INTEGER NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);
	CREATE TABLE IF NOT EXISTS simulation_jobs (
		id SERIAL PRIMARY KEY,
		experiment_id INTEGER NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
		worker_id INTEGER NOT NULL REFERENCES workers(id) ON DELETE CASCADE,
		seed INTEGER NOT NULL,
		status TEXT NOT NULL,
		duration_ms INTEGER NOT NULL,
		convergence_error DOUBLE PRECISION NOT NULL,
		artifact_uri TEXT NOT NULL,
		logs TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`
	if _, err := db.Exec(schema); err != nil {
		return err
	}

	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM workers`).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		_, err := db.Exec(`
			INSERT INTO workers (hostname, region, cpu_cores, max_slots, active_slots, status) VALUES
			('sim-node-eu-01', 'eu-central', 32, 8, 1, 'online'),
			('sim-node-us-02', 'us-east', 64, 16, 2, 'online'),
			('sim-node-ap-03', 'ap-south', 16, 4, 0, 'online')
		`)
		if err != nil {
			return err
		}
		_, err = db.Exec(`
			INSERT INTO experiments (name, solver, cpu_limit, mem_mb, iterations) VALUES
			('Thermal CFD Turbine v4', 'OpenFOAM-RANS', 8, 4096, 1200),
			('Grid MonteCarlo Load', 'Stochastic-MC', 4, 2048, 5000)
		`)
		if err != nil {
			return err
		}
		_, err = db.Exec(`
			INSERT INTO simulation_jobs (experiment_id, worker_id, seed, status, duration_ms, convergence_error, artifact_uri, logs) VALUES
			(1, 1, 42, 'completed', 1840, 0.00042, 's3://simgrid-artifacts/exp-1/run-42.tar.zst', '[00:00] Allocated 8 CPU / 4096 MB on sim-node-eu-01\n[00:01] Solver OpenFOAM-RANS converged at iter 1200 (err=0.00042)'),
			(2, 2, 108, 'completed', 920, 0.00115, 's3://simgrid-artifacts/exp-2/run-108.tar.zst', '[00:00] Allocated 4 CPU / 2048 MB on sim-node-us-02\n[00:01] Solver Stochastic-MC converged at iter 5000 (err=0.00115)')
		`)
		if err != nil {
			return err
		}
	}
	return nil
}

func computeSimulationMetrics(solver string, cpuLimit, iterations, seed int) (int, float64) {
	base := 2600
	if strings.Contains(strings.ToLower(solver), "mc") {
		base = 1400
	}
	speedup := math.Max(1.0, float64(cpuLimit)*0.65)
	durationMS := int(math.Round(float64(base)/speedup + float64(iterations)*0.35 + float64(seed%47)))
	convErr := math.Round((1.0/math.Sqrt(float64(iterations)+float64(seed%19)+1.0))*0.025*100000) / 100000
	return durationMS, convErr
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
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

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	if err := s.db.Ping(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "simulationgrid-api"})
}

func (s *Server) handleOverview(w http.ResponseWriter, _ *http.Request) {
	resp := OverviewResponse{
		Workers:     []Worker{},
		Experiments: []Experiment{},
		Jobs:        []SimulationJob{},
	}

	wRows, err := s.db.Query(`SELECT id, hostname, region, cpu_cores, max_slots, active_slots, status FROM workers ORDER BY id`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer wRows.Close()
	for wRows.Next() {
		var wk Worker
		if err := wRows.Scan(&wk.ID, &wk.Hostname, &wk.Region, &wk.CPUCores, &wk.MaxSlots, &wk.ActiveSlots, &wk.Status); err == nil {
			resp.Workers = append(resp.Workers, wk)
		}
	}

	eRows, err := s.db.Query(`SELECT id, name, solver, cpu_limit, mem_mb, iterations, created_at::text FROM experiments ORDER BY id DESC`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer eRows.Close()
	for eRows.Next() {
		var ex Experiment
		if err := eRows.Scan(&ex.ID, &ex.Name, &ex.Solver, &ex.CPULimit, &ex.MemMB, &ex.Iterations, &ex.CreatedAt); err == nil {
			resp.Experiments = append(resp.Experiments, ex)
		}
	}

	jRows, err := s.db.Query(`
		SELECT j.id, j.experiment_id, e.name, e.solver, j.worker_id, w.hostname, j.seed,
		       j.status, j.duration_ms, j.convergence_error, j.artifact_uri, j.logs, j.created_at::text
		FROM simulation_jobs j
		JOIN experiments e ON e.id = j.experiment_id
		JOIN workers w ON w.id = j.worker_id
		ORDER BY j.id DESC
	`)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer jRows.Close()
	var totalDur float64
	bestErr := 999.0
	for jRows.Next() {
		var jb SimulationJob
		if err := jRows.Scan(&jb.ID, &jb.ExperimentID, &jb.ExperimentName, &jb.Solver, &jb.WorkerID, &jb.WorkerHostname,
			&jb.Seed, &jb.Status, &jb.DurationMS, &jb.ConvergenceError, &jb.ArtifactURI, &jb.Logs, &jb.CreatedAt); err == nil {
			resp.Jobs = append(resp.Jobs, jb)
			if jb.Status == "completed" {
				resp.Summary.CompletedJobs++
				totalDur += float64(jb.DurationMS)
				if jb.ConvergenceError < bestErr {
					bestErr = jb.ConvergenceError
				}
			}
		}
	}
	resp.Summary.TotalWorkers = len(resp.Workers)
	resp.Summary.TotalJobs = len(resp.Jobs)
	if resp.Summary.CompletedJobs > 0 {
		resp.Summary.AvgDurationMS = math.Round((totalDur/float64(resp.Summary.CompletedJobs))*10) / 10
		resp.Summary.BestError = bestErr
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleCreateExperiment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var body struct {
		Name       string `json:"name"`
		Solver     string `json:"solver"`
		CPULimit   int    `json:"cpu_limit"`
		MemMB      int    `json:"mem_mb"`
		Iterations int    `json:"iterations"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(body.Name) == "" || body.CPULimit <= 0 || body.MemMB < 256 || body.Iterations <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name, cpu_limit>0, mem_mb>=256, iterations>0 required"})
		return
	}
	if body.Solver == "" {
		body.Solver = "OpenFOAM-RANS"
	}
	var id int
	err := s.db.QueryRow(
		`INSERT INTO experiments (name, solver, cpu_limit, mem_mb, iterations) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		body.Name, body.Solver, body.CPULimit, body.MemMB, body.Iterations,
	).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "name": body.Name, "solver": body.Solver})
}

func (s *Server) handleScheduleJob(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var body struct {
		ExperimentID int `json:"experiment_id"`
		Seed         int `json:"seed"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if body.ExperimentID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "experiment_id required"})
		return
	}
	if body.Seed == 0 {
		body.Seed = 77
	}

	var exp Experiment
	err := s.db.QueryRow(`SELECT id, name, solver, cpu_limit, mem_mb, iterations FROM experiments WHERE id=$1`, body.ExperimentID).
		Scan(&exp.ID, &exp.Name, &exp.Solver, &exp.CPULimit, &exp.MemMB, &exp.Iterations)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "experiment not found"})
		return
	}

	var wk Worker
	err = s.db.QueryRow(`
		SELECT id, hostname, cpu_cores, max_slots, active_slots
		FROM workers
		WHERE status='online' AND cpu_cores >= $1 AND active_slots < max_slots
		ORDER BY active_slots ASC, cpu_cores DESC
		LIMIT 1
	`, exp.CPULimit).Scan(&wk.ID, &wk.Hostname, &wk.CPUCores, &wk.MaxSlots, &wk.ActiveSlots)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "no eligible worker with sufficient CPU/slots"})
		return
	}

	durMS, convErr := computeSimulationMetrics(exp.Solver, exp.CPULimit, exp.Iterations, body.Seed)
	artifactURI := fmt.Sprintf("s3://simgrid-artifacts/exp-%d/run-%d.tar.zst", exp.ID, body.Seed)
	logs := fmt.Sprintf("[00:00] Scheduled exp=%d (%s) on %s\n[00:01] Resource limit: %d CPU / %d MB\n[00:02] Completed %d iters in %d ms (err=%.5f)",
		exp.ID, exp.Solver, wk.Hostname, exp.CPULimit, exp.MemMB, exp.Iterations, durMS, convErr)

	var jobID int
	err = s.db.QueryRow(`
		INSERT INTO simulation_jobs (experiment_id, worker_id, seed, status, duration_ms, convergence_error, artifact_uri, logs)
		VALUES ($1,$2,$3,'completed',$4,$5,$6,$7) RETURNING id
	`, exp.ID, wk.ID, body.Seed, durMS, convErr, artifactURI, logs).Scan(&jobID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":                jobID,
		"experiment_id":     exp.ID,
		"worker_hostname":   wk.Hostname,
		"status":            "completed",
		"duration_ms":       durMS,
		"convergence_error": convErr,
		"artifact_uri":      artifactURI,
	})
}

func (s *Server) handleRegisterWorker(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var body struct {
		Hostname string `json:"hostname"`
		Region   string `json:"region"`
		CPUCores int    `json:"cpu_cores"`
		MaxSlots int    `json:"max_slots"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Hostname) == "" || body.CPUCores <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "hostname and cpu_cores>0 required"})
		return
	}
	if body.Region == "" {
		body.Region = "eu-west"
	}
	if body.MaxSlots <= 0 {
		body.MaxSlots = 8
	}
	var id int
	err := s.db.QueryRow(`
		INSERT INTO workers (hostname, region, cpu_cores, max_slots, active_slots, status)
		VALUES ($1,$2,$3,$4,0,'online')
		ON CONFLICT (hostname) DO UPDATE SET cpu_cores = EXCLUDED.cpu_cores, max_slots = EXCLUDED.max_slots, status = 'online'
		RETURNING id
	`, body.Hostname, body.Region, body.CPUCores, body.MaxSlots).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "hostname": body.Hostname, "status": "online"})
}

func (s *Server) handleMetrics(w http.ResponseWriter, _ *http.Request) {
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
	return corsMiddleware(mux)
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

	var db *sql.DB
	var err error
	for i := 0; i < 10; i++ {
		db, err = sql.Open("postgres", dsn)
		if err == nil && db.Ping() == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	if err := initSchema(db); err != nil {
		log.Fatalf("failed to init schema: %v", err)
	}
	log.Printf("SimulationGrid Go API listening on 127.0.0.1:%s", port)
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, newMux(db)))
}
