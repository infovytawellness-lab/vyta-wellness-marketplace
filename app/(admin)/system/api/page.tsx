"use client";

import { useMemo, useState } from "react";
import { IconSearch, IconShield } from "@/components/Icons";
import { PageHeader } from "@/components/ui";
import { ENDPOINTS } from "@/lib/endpoints";

const GROUPS = ["All", "Health", "Catalog", "Account"] as const;

export default function ApiReferencePage() {
  const [q, setQ] = useState("");
  const [group, setGroup] = useState<(typeof GROUPS)[number]>("All");
  const rows = useMemo(() => {
    const t = q.toLowerCase();
    return ENDPOINTS.filter((e) => (group === "All" || e.group === group) && `${e.method} ${e.path} ${e.description} ${e.usedIn}`.toLowerCase().includes(t));
  }, [q, group]);

  return (
    <>
      <PageHeader
        title="API reference"
        description="Every route the Vyta backend exposes, and where this admin panel uses it."
        aside={<span className="pill pill-gray">Base: /backend → VYTA_API_URL</span>}
      />
      <div className="toolbar">
        <div className="search">
          <IconSearch size={16} />
          <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Search endpoints" />
        </div>
        <div className="seg big">
          {GROUPS.map((g) => <button key={g} className={group === g ? "active" : ""} onClick={() => setGroup(g)}>{g}</button>)}
        </div>
      </div>
      <div className="table-card">
        <div className="table-banner">
          <span>The API exposes <strong>{ENDPOINTS.length}</strong> endpoints. JSON bodies use <code>Content-Type: application/json</code>; protected routes need <code>Authorization: Bearer &lt;token&gt;</code>.</span>
        </div>
        <div className="table-scroll">
          <table className="table">
            <thead>
              <tr><th>Method</th><th>Path</th><th>Auth</th><th>Description</th><th>Request body</th><th>Result</th><th>Used in</th></tr>
            </thead>
            <tbody>
              {rows.map((e) => (
                <tr key={e.method + e.path}>
                  <td><span className={`method method-${e.method.toLowerCase()}`}>{e.method}</span></td>
                  <td className="mono nowrap">{e.path}</td>
                  <td>{e.auth ? <span className="status"><IconShield size={14} /> Bearer</span> : <span className="muted">—</span>}</td>
                  <td>{e.description}</td>
                  <td className="muted small">{e.body ?? "—"}</td>
                  <td className="mono small nowrap">{e.result}</td>
                  <td className="small">{e.usedIn}</td>
                </tr>
              ))}
              {rows.length === 0 && <tr><td colSpan={7} className="empty-cell">No endpoints match.</td></tr>}
            </tbody>
          </table>
        </div>
      </div>
      <p className="muted small">
        Errors share one shape: <code>{`{ "error": { "code", "message", "fields"? } }`}</code>. Validation failures return 422 with per-field messages, which the forms in this panel show next to each input.
      </p>
    </>
  );
}
