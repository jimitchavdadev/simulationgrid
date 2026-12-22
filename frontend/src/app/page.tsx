"use client";

import React, { useEffect, useState } from "react";
import { RunForm } from "./components/RunForm";
import type { Overview } from "./types";

const API = process.env.NEXT_PUBLIC_API_URL || "http://127.0.0.1:14905";

export default function SimulationGridPage() {
  const [data, setData] = useState<Overview | null>(null);
  const [statusMsg, setStatusMsg] = useState("");
  const [errorMsg, setErrorMsg] = useState("");
  const [busy, setBusy] = useState(false);
  const [selectedLogs, setSelectedLogs] = useState<string>("");

  async function refresh() {
    setErrorMsg("");
    try {
      const res = await fetch(`${API}/api/overview`);
      if (!res.ok) throw new Error(`Failed to fetch overview (${res.status})`);
      const json: Overview = await res.json();
      setData(json);
      if (json.jobs.length > 0 && !selectedLogs) setSelectedLogs(json.jobs[0].logs);
    } catch (e) {
      setErrorMsg(e instanceof Error ? e.message : "Unable to connect to SimulationGrid API.");
    }
  }

  useEffect(() => { refresh(); }, []);

  async function handleCreateAndSchedule(payload: {
    name: string; solver: string; cpu_limit: number; mem_mb: number; iterations: number; seed: number;
  }) {
    setBusy(true); setErrorMsg(""); setStatusMsg("Creating experiment...");
    try {
      const expRes = await fetch(`${API}/api/experiments`, {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          name: payload.name, solver: payload.solver,
          cpu_limit: payload.cpu_limit, mem_mb: payload.mem_mb, iterations: payload.iterations,
        }),
      });
      const expJson = await expRes.json().catch(() => ({}));
      if (!expRes.ok) throw new Error(expJson?.error || "Failed to create experiment");
      setStatusMsg(`Scheduling experiment #${expJson.id}...`);
      const jobRes = await fetch(`${API}/api/jobs/schedule`, {
        method: "POST", headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ experiment_id: expJson.id, seed: payload.seed }),
      });
      const jobJson = await jobRes.json().catch(() => ({}));
      if (!jobRes.ok) throw new Error(jobJson?.error || "No eligible worker available");
      setStatusMsg(`Job #${jobJson.id} completed on ${jobJson.worker_hostname} (${jobJson.duration_ms} ms)`);
      await refresh();
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : "Scheduling failed");
      setStatusMsg("");
    } finally { setBusy(false); }
  }

  return (
    <main style={{ maxWidth: 1120, margin: "0 auto", padding: 24 }}>
      <style>{`
        .sg-kpis { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 12px; margin-bottom: 24px; }
        .sg-grid { display: grid; grid-template-columns: 2fr 1fr; gap: 16px; }
        .sg-form { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; }
        .sg-fld { display: flex; flex-direction: column; gap: 4px; font-size: 12px; color: #94a3b8; }
        .sg-btn { grid-column: span 3; padding: 10px; border-radius: 6px; background: #0284c7; color: #fff; font-weight: 600; border: none; cursor: pointer; }
        .sg-btn:disabled { opacity: 0.6; cursor: not-allowed; }
        @media (max-width: 768px) {
          .sg-kpis { grid-template-columns: repeat(2, minmax(0, 1fr)); }
          .sg-grid { grid-template-columns: 1fr; }
          .sg-form { grid-template-columns: 1fr; }
          .sg-btn { grid-column: span 1; }
        }
      `}</style>
      <header style={{ display: "flex", flexWrap: "wrap", justifyContent: "space-between", alignItems: "center", gap: 8, marginBottom: 24 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 28 }}>SimulationGrid</h1>
          <p style={{ margin: "4px 0 0", color: "#94a3b8" }}>Distributed Simulation Scheduler, Worker Pool &amp; Convergence Comparison</p>
        </div>
        <div style={{ fontSize: 13, color: "#38bdf8" }}>Go + PostgreSQL + Prometheus + Next.js 15</div>
      </header>

      {errorMsg && <div role="alert" style={{ background: "#450a0a", color: "#fecaca", borderLeft: "4px solid #ef4444", padding: 12, borderRadius: 6, marginBottom: 16 }}>{errorMsg}</div>}

      {data && (
        <section className="sg-kpis">
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}><div style={{ fontSize: 12, color: "#94a3b8" }}>Online Workers</div><div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.total_workers}</div></div>
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}><div style={{ fontSize: 12, color: "#94a3b8" }}>Completed Jobs</div><div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.completed_jobs}</div></div>
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}><div style={{ fontSize: 12, color: "#94a3b8" }}>Mean Duration</div><div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.avg_duration_ms} ms</div></div>
          <div style={{ background: "#1e293b", padding: 16, borderRadius: 8 }}><div style={{ fontSize: 12, color: "#94a3b8" }}>Best Convergence Error</div><div style={{ fontSize: 24, fontWeight: 700 }}>{data.summary.best_error}</div></div>
        </section>
      )}

      <section style={{ background: "#1e293b", padding: 20, borderRadius: 10, marginBottom: 24 }}>
        <h2 style={{ marginTop: 0, fontSize: 18 }}>Submit &amp; Schedule Simulation Run</h2>
        <RunForm busy={busy} onSubmit={handleCreateAndSchedule} />
        {statusMsg && <p data-testid="status-msg" role="status" style={{ marginBottom: 0, marginTop: 10, color: "#38bdf8" }}>{statusMsg}</p>}
      </section>

      <section className="sg-grid">
        <div style={{ background: "#1e293b", padding: 20, borderRadius: 10, minWidth: 0, overflowX: "auto" }}>
          <h2 style={{ marginTop: 0, fontSize: 18 }}>Simulation Runs &amp; Artifacts</h2>
          <table style={{ width: "100%", borderCollapse: "collapse", fontSize: 13 }}>
            <thead>
              <tr style={{ textAlign: "left", borderBottom: "1px solid #334155", color: "#94a3b8" }}>
                <th style={{ padding: "8px 4px" }}>Experiment</th><th>Worker</th><th>Duration</th><th>Conv. Err</th><th>Artifact</th>
              </tr>
            </thead>
            <tbody>
              {data?.jobs.map((j) => (
                <tr key={j.id} onClick={() => setSelectedLogs(j.logs)} style={{ borderBottom: "1px solid #334155", cursor: "pointer" }}>
                  <td style={{ padding: "8px 4px" }}>{j.experiment_name}</td>
                  <td>{j.worker_hostname}</td><td>{j.duration_ms} ms</td><td>{j.convergence_error}</td>
                  <td style={{ color: "#38bdf8" }}>{j.artifact_uri.split("/").slice(-1)[0]}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        <div style={{ background: "#1e293b", padding: 20, borderRadius: 10, minWidth: 0 }}>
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
