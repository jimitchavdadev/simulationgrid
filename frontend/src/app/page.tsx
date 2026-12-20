"use client";

import React, { useEffect, useState } from "react";

const API = process.env.NEXT_PUBLIC_API_URL || "http://127.0.0.1:14905";

interface Worker {
  id: number;
  hostname: string;
  region: string;
  cpu_cores: number;
  max_slots: number;
  active_slots: number;
  status: string;
}

interface Experiment {
  id: number;
  name: string;
  solver: string;
  cpu_limit: number;
  mem_mb: number;
  iterations: number;
}

interface SimulationJob {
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

interface Overview {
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

export default function SimulationGridPage() {
  const [data, setData] = useState<Overview | null>(null);
  const [name, setName] = useState("Navier-Stokes Wing Sweep");
  const [solver, setSolver] = useState("OpenFOAM-RANS");
  const [cpuLimit, setCpuLimit] = useState(8);
  const [memMB, setMemMB] = useState(4096);
  const [iterations, setIterations] = useState(1800);
  const [seed, setSeed] = useState(314);
  const [statusMsg, setStatusMsg] = useState("");
  const [selectedLogs, setSelectedLogs] = useState<string>("");

  async function refresh() {
    const res = await fetch(`${API}/api/overview`);
    if (res.ok) {
      const json: Overview = await res.json();
      setData(json);
      if (json.jobs.length > 0 && !selectedLogs) {
        setSelectedLogs(json.jobs[0].logs);
      }
    }
  }

  useEffect(() => {
    refresh();
  }, []);

  async function handleCreateAndSchedule(e: React.FormEvent) {
    e.preventDefault();
    setStatusMsg("Creating experiment...");
    const expRes = await fetch(`${API}/api/experiments`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        name,
        solver,
        cpu_limit: Number(cpuLimit),
        mem_mb: Number(memMB),
        iterations: Number(iterations),
      }),
    });
    if (!expRes.ok) {
      setStatusMsg("Failed to create experiment");
      return;
    }
    const expJson = await expRes.json();
    setStatusMsg(`Scheduling experiment #${expJson.id}...`);
    const jobRes = await fetch(`${API}/api/jobs/schedule`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ experiment_id: expJson.id, seed: Number(seed) }),
    });
    if (!jobRes.ok) {
      setStatusMsg("No eligible worker available");
      return;
    }
    const jobJson = await jobRes.json();
    setStatusMsg(`Job #${jobJson.id} completed on ${jobJson.worker_hostname} (${jobJson.duration_ms} ms)`);
    await refresh();
  }

  return (
    <main style={{ maxWidth: 1120, margin: "0 auto", padding: 24 }}>
      <header style={{ display: "flex", justifyContent: "space-between", alignItems: "center", marginBottom: 24 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 28 }}>SimulationGrid</h1>
          <p style={{ margin: "4px 0 0", color: "#94a3b8" }}>
            Distributed Simulation Scheduler, Worker Pool & Convergence Comparison
          </p>
        </div>
        <div style={{ fontSize: 13, color: "#38bdf8" }}>Go + PostgreSQL + Prometheus + Next.js 15</div>
      </header>

      {data && (
        <section style={{ display: "grid", gridTemplateColumns: "repeat(4, 1fr)", gap: 12, marginBottom: 24 }}>
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}>
            <div style={{ fontSize: 12, color: "#94a3b8" }}>Online Workers</div>
            <div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.total_workers}</div>
          </div>
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}>
            <div style={{ fontSize: 12, color: "#94a3b8" }}>Completed Jobs</div>
            <div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.completed_jobs}</div>
          </div>
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}>
            <div style={{ fontSize: 12, color: "#94a3b8" }}>Mean Duration</div>
            <div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.avg_duration_ms} ms</div>
          </div>
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}>
            <div style={{ fontSize: 12, color: "#94a3b8" }}>Best Convergence Error</div>
            <div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.best_error}</div>
          </div>
        </section>
      )}

      <section style={{ background: "#1e293b", padding: 20, borderRadius: 10, marginBottom: 24 }}>
        <h2 style={{ marginTop: 0, fontSize: 18 }}>Submit & Schedule Simulation Run</h2>
        <form onSubmit={handleCreateAndSchedule} style={{ display: "grid", gridTemplateColumns: "repeat(3, 1fr)", gap: 12 }}>
          <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Experiment Name" style={{ padding: 8, borderRadius: 6, background: "#0f172a", color: "#fff", border: "1px solid #334155" }} />
          <select value={solver} onChange={(e) => setSolver(e.target.value)} style={{ padding: 8, borderRadius: 6, background: "#0f172a", color: "#fff", border: "1px solid #334155" }}>
            <option value="OpenFOAM-RANS">OpenFOAM-RANS</option>
            <option value="Stochastic-MC">Stochastic-MC</option>
            <option value="MHD-FV">MHD-FV</option>
          </select>
          <input type="number" value={cpuLimit} onChange={(e) => setCpuLimit(Number(e.target.value))} placeholder="CPU Limit" style={{ padding: 8, borderRadius: 6, background: "#0f172a", color: "#fff", border: "1px solid #334155" }} />
          <input type="number" value={memMB} onChange={(e) => setMemMB(Number(e.target.value))} placeholder="Memory MB" style={{ padding: 8, borderRadius: 6, background: "#0f172a", color: "#fff", border: "1px solid #334155" }} />
          <input type="number" value={iterations} onChange={(e) => setIterations(Number(e.target.value))} placeholder="Iterations" style={{ padding: 8, borderRadius: 6, background: "#0f172a", color: "#fff", border: "1px solid #334155" }} />
          <input type="number" value={seed} onChange={(e) => setSeed(Number(e.target.value))} placeholder="Seed" style={{ padding: 8, borderRadius: 6, background: "#0f172a", color: "#fff", border: "1px solid #334155" }} />
          <button type="submit" style={{ gridColumn: "span 3", padding: 10, borderRadius: 6, background: "#0284c7", color: "#fff", fontWeight: 600, border: "none", cursor: "pointer" }}>
            Launch Simulation Job
          </button>
        </form>
        {statusMsg && <p data-testid="status-msg" style={{ marginBottom: 0, marginTop: 10, color: "#38bdf8" }}>{statusMsg}</p>}
      </section>

      <section style={{ display: "grid", gridTemplateColumns: "2fr 1fr", gap: 16 }}>
        <div style={{ background: "#1e293b", padding: 20, borderRadius: 10 }}>
          <h2 style={{ marginTop: 0, fontSize: 18 }}>Simulation Runs & Artifacts</h2>
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
            <thead>
              <tr style={{ textAlign: "left", borderBottom: "1px solid #334155", color: "#94a3b8" }}>
                <th style={{ padding: "8px 4px" }}>Experiment</th>
                <th>Worker</th>
                <th>Duration</th>
                <th>Conv. Err</th>
                <th>Artifact</th>
              </tr>
            </thead>
            <tbody>
              {data?.jobs.map((j) => (
                <tr key={j.id} onClick={() => setSelectedLogs(j.logs)} style={{ borderBottom: "1px solid #334155", cursor: "pointer" }}>
                  <td style={{ padding: "8px 4px" }}>{j.experiment_name}</td>
                  <td>{j.worker_hostname}</td>
                  <td>{j.duration_ms} ms</td>
                  <td>{j.convergence_error}</td>
                  <td style={{ color: "#38bdf8" }}>{j.artifact_uri.split("/").slice(-1)[0]}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div style={{ background: "#1e293b", padding: 20, borderRadius: 10 }}>
          <h2 style={{ marginTop: 0, fontSize: 18 }}>Cluster Workers</h2>
          {data?.workers.map((w) => (
            <div key={w.id} style={{ padding: "8px 0", borderBottom: "1px solid #334155", fontSize: 13 }}>
              <div style={{ fontWeight: 600 }}>{w.hostname} ({w.region})</div>
              <div style={{ color: "#94a3b8" }}>{w.cpu_cores} cores · {w.active_slots}/{w.max_slots} slots · {w.status}</div>
            </div>
          ))}
          <h3 style={{ fontSize: 14, marginTop: 16 }}>Selected Run Logs</h3>
          <pre style={{ background: "#0f172a", padding: 10, borderRadius: 6, fontSize: 11, whiteSpace: "pre-wrap", margin: 0 }}>
            {selectedLogs || "Select a run to inspect logs"}
          </pre>
        </div>
      </section>
    </main>
  );
}
