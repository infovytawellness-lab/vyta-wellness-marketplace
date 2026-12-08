import type { ReactNode } from "react";
import type { HealthResult } from "@/lib/types";
import { Dot } from "./ui";

export function HealthRow({ icon, label, path, r }: { icon: ReactNode; label: string; path: string; r: HealthResult | null }) {
  return (
    <div className="health-row">
      <span className="health-name">{icon}{label} <code>{path}</code></span>
      {r === null ? <span className="muted small">checking…</span> : (
        <span className="health-state">
          <Dot tone={r.ok ? "green" : "red"} />
          {r.ok ? "Operational" : r.status === 0 ? "Unreachable" : `HTTP ${r.status}`}
          <span className="muted small">{r.latencyMs} ms</span>
        </span>
      )}
    </div>
  );
}
