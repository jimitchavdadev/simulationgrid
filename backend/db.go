package main

import (
	"database/sql"
	"math"
	"strings"
)

var allowedSolvers = map[string]bool{
	"OpenFOAM-RANS": true,
	"Stochastic-MC": true,
	"MHD-FV":        true,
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
		if _, err := db.Exec(`
			INSERT INTO workers (hostname, region, cpu_cores, max_slots, active_slots, status) VALUES
			('sim-node-eu-01', 'eu-central', 32, 8, 1, 'online'),
			('sim-node-us-02', 'us-east', 64, 16, 2, 'online'),
			('sim-node-ap-03', 'ap-south', 16, 4, 0, 'online')
		`); err != nil {
			return err
		}
		if _, err := db.Exec(`
			INSERT INTO experiments (name, solver, cpu_limit, mem_mb, iterations) VALUES
			('Thermal CFD Turbine v4', 'OpenFOAM-RANS', 8, 4096, 1200),
			('Grid MonteCarlo Load', 'Stochastic-MC', 4, 2048, 5000)
		`); err != nil {
			return err
		}
		if _, err := db.Exec(`
			INSERT INTO simulation_jobs (experiment_id, worker_id, seed, status, duration_ms, convergence_error, artifact_uri, logs) VALUES
			(1, 1, 42, 'completed', 1840, 0.00042, 's3://simgrid-artifacts/exp-1/run-42.tar.zst', '[00:00] Allocated 8 CPU / 4096 MB on sim-node-eu-01\n[00:01] Solver OpenFOAM-RANS converged at iter 1200 (err=0.00042)'),
			(2, 2, 108, 'completed', 920, 0.00115, 's3://simgrid-artifacts/exp-2/run-108.tar.zst', '[00:00] Allocated 4 CPU / 2048 MB on sim-node-us-02\n[00:01] Solver Stochastic-MC converged at iter 5000 (err=0.00115)')
		`); err != nil {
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
