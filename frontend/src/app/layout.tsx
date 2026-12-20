import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "SimulationGrid — Distributed Simulation Platform",
  description: "Schedule, execute, and compare distributed computational simulations across cluster workers",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body style={{ margin: 0, background: "#0b1120", color: "#e2e8f0", fontFamily: "system-ui, sans-serif" }}>
        {children}
      </body>
    </html>
  );
}
