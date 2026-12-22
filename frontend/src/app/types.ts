export interface Worker {
  id: number;
  hostname: string;
  region: string;
  cpu_cores: number;
  max_slots: number;
  active_slots: number;
  status: string;
}

export interface Experiment {
  id: number;
  name: string;
  solver: string;
  cpu_limit: number;
  mem_mb: number;
  iterations: number;
}

export interface SimulationJob {
  id: number;
  experiment_id: number;
  experiment_name: string;
  solver: string;
  worker_hostname: string;
  seed: number;
  status: string;
  duration_ms: number;
  convergence_error: number;
  artifact_uri: string;
  logs: string;
}

export interface Overview {
  workers: Worker[];
  experiments: Experiment[];
  jobs: SimulationJob[];
  summary: {
    total_workers: number;
    total_jobs: number;
    completed_jobs: number;
    avg_duration_ms: number;
    best_error: number;
  };
}
