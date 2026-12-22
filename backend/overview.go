package main

import (
	"database/sql"
	"math"
	"net/http"
)

type Server struct {
	db *sql.DB
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := s.db.Ping(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "degraded", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "service": "simulationgrid-api"})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	resp := OverviewResponse{Workers: []Worker{}, Experiments: []Experiment{}, Jobs: []SimulationJob{}}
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
		ORDER BY j.id DESC LIMIT 50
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
