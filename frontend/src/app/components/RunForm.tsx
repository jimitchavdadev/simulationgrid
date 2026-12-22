"use client";

import React, { useState } from "react";

interface RunFormProps {
  busy: boolean;
  onSubmit: (payload: {
    name: string;
    solver: string;
    cpu_limit: number;
    mem_mb: number;
    iterations: number;
    seed: number;
  }) => Promise<void>;
}

const inpStyle: React.CSSProperties = {
  padding: 8, borderRadius: 6, background: "#0f172a", color: "#fff", border: "1px solid #334155", width: "100%", boxSizing: "border-box",
};

export function RunForm({ busy, onSubmit }: RunFormProps) {
  const [name, setName] = useState("Navier-Stokes Wing Sweep");
  const [solver, setSolver] = useState("OpenFOAM-RANS");
  const [cpuLimit, setCpuLimit] = useState(8);
  const [memMB, setMemMB] = useState(4096);
  const [iterations, setIterations] = useState(1800);
  const [seed, setSeed] = useState(314);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    await onSubmit({
      name,
      solver,
      cpu_limit: Number(cpuLimit),
      mem_mb: Number(memMB),
      iterations: Number(iterations),
      seed: Number(seed),
    });
  }

  return (
    <form onSubmit={handleSubmit} className="sg-form">
      <label className="sg-fld">Experiment Name
        <input value={name} onChange={(e) => setName(e.target.value)} required minLength={2} placeholder="Experiment Name" style={inpStyle} />
      </label>
      <label className="sg-fld">Solver
        <select value={solver} onChange={(e) => setSolver(e.target.value)} style={inpStyle}>
          <option value="OpenFOAM-RANS">OpenFOAM-RANS</option>
          <option value="Stochastic-MC">Stochastic-MC</option>
          <option value="MHD-FV">MHD-FV</option>
        </select>
      </label>
      <label className="sg-fld">CPU Limit
        <input type="number" min={1} max={128} value={cpuLimit} onChange={(e) => setCpuLimit(Number(e.target.value))} placeholder="CPU Limit" style={inpStyle} />
      </label>
      <label className="sg-fld">Memory (MB)
        <input type="number" min={256} step={256} value={memMB} onChange={(e) => setMemMB(Number(e.target.value))} placeholder="Memory MB" style={inpStyle} />
      </label>
      <label className="sg-fld">Iterations
        <input type="number" min={100} step={100} value={iterations} onChange={(e) => setIterations(Number(e.target.value))} placeholder="Iterations" style={inpStyle} />
      </label>
      <label className="sg-fld">Seed
        <input type="number" min={1} value={seed} onChange={(e) => setSeed(Number(e.target.value))} placeholder="Seed" style={inpStyle} />
      </label>
      <button type="submit" disabled={busy} className="sg-btn">
        {busy ? "Scheduling..." : "Launch Simulation Job"}
      </button>
    </form>
  );
}
