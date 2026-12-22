package main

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
		TotalWorkers  int     `json:"total_workers"`
		TotalJobs     int     `json:"total_jobs"`
		CompletedJobs int     `json:"completed_jobs"`
		AvgDurationMS float64 `json:"avg_duration_ms"`
		BestError     float64 `json:"best_error"`
	} `json:"summary"`
}
