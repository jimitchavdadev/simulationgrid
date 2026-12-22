package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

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
	if !allowedSolvers[body.Solver] {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "unsupported solver; use OpenFOAM-RANS, Stochastic-MC, or MHD-FV"})
		return
	}
	var id int
	err := s.db.QueryRow(
		`INSERT INTO experiments (name, solver, cpu_limit, mem_mb, iterations) VALUES ($1,$2,$3,$4,$5) RETURNING id`,
		strings.TrimSpace(body.Name), body.Solver, body.CPULimit, body.MemMB, body.Iterations,
	).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "name": strings.TrimSpace(body.Name), "solver": body.Solver})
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

	tx, err := s.db.Begin()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer tx.Rollback()

	var exp Experiment
	err = tx.QueryRow(`SELECT id, name, solver, cpu_limit, mem_mb, iterations FROM experiments WHERE id=$1`, body.ExperimentID).
		Scan(&exp.ID, &exp.Name, &exp.Solver, &exp.CPULimit, &exp.MemMB, &exp.Iterations)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "experiment not found"})
		return
	}

	var wk Worker
	err = tx.QueryRow(`
		SELECT id, hostname, cpu_cores, max_slots, active_slots
		FROM workers WHERE status='online' AND cpu_cores >= $1 AND active_slots < max_slots
		ORDER BY active_slots ASC, cpu_cores DESC LIMIT 1 FOR UPDATE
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
	err = tx.QueryRow(`
		INSERT INTO simulation_jobs (experiment_id, worker_id, seed, status, duration_ms, convergence_error, artifact_uri, logs)
		VALUES ($1,$2,$3,'completed',$4,$5,$6,$7) RETURNING id
	`, exp.ID, wk.ID, body.Seed, durMS, convErr, artifactURI, logs).Scan(&jobID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id": jobID, "experiment_id": exp.ID, "worker_hostname": wk.Hostname,
		"status": "completed", "duration_ms": durMS, "convergence_error": convErr, "artifact_uri": artifactURI,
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
	`, strings.TrimSpace(body.Hostname), body.Region, body.CPUCores, body.MaxSlots).Scan(&id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "hostname": strings.TrimSpace(body.Hostname), "status": "online"})
}
