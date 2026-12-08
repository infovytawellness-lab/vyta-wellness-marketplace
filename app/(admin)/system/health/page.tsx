"use client";

import { useCallback, useEffect, useState } from "react";
import { IconDatabase, IconPulse, IconRefresh } from "@/components/Icons";
import { Badge, Button, Card, Dot, PageHeader } from "@/components/ui";
import { api } from "@/lib/api";
import { relativeTime } from "@/lib/format";
import type { HealthResult } from "@/lib/types";

const HISTORY = 30;

export default function HealthPage() {
  const [live, setLive] = useState<HealthResult[]>([]);
  const [ready, setReady] = useState<HealthResult[]>([]);
  const [auto, setAuto] = useState(true);
  const [busy, setBusy] = useState(false);
  const [, tick] = useState(0);

  const check = useCallback(async () => {
    setBusy(true);
    const [l, r] = await Promise.all([api.healthz(), api.readyz()]);
    setLive((h) => [...h, l].slice(-HISTORY));
    setReady((h) => [...h, r].slice(-HISTORY));
    setBusy(false);
  }, []);

  useEffect(() => {
    check();
  }, [check]);
  useEffect(() => {
    if (!auto) return;
    const t = setInterval(check, 10000);
    return () => clearInterval(t);
  }, [auto, check]);
  useEffect(() => {
    const t = setInterval(() => tick((n) => n + 1), 5000);
    return () => clearInterval(t);
  }, []);

  return (
    <>
      <PageHeader
        title="System health"
        description="Live checks against the backend's liveness and database readiness endpoints."
        aside={
          <>
            <label className="check-row inline"><input type="checkbox" checked={auto} onChange={(e) => setAuto(e.target.checked)} /> Auto-refresh every 10s</label>
            <Button icon={<IconRefresh size={15} />} onClick={check} loading={busy}>Check now</Button>
          </>
        }
      />
      <div className="grid-2">
        <HealthCard icon={<IconPulse />} title="API liveness" path="GET /healthz" hint="The Go process is up and serving requests." history={live} />
        <HealthCard icon={<IconDatabase />} title="Database readiness" path="GET /readyz" hint="PostgreSQL answers a ping within 2 seconds." history={ready} />
      </div>
      <Card title="Connection">
        <p className="muted" style={{ margin: 0 }}>
          The admin panel calls the API through its own <code>/backend</code> proxy, which forwards to <code>VYTA_API_URL</code> (default <code>http://127.0.0.1:18080</code>, the SSH tunnel from <code>endpoints.txt</code>). If checks show <em>Unreachable</em>, open the tunnel or start the backend, then check again.
        </p>
      </Card>
    </>
  );
}

function HealthCard({ icon, title, path, hint, history }: { icon: React.ReactNode; title: string; path: string; hint: string; history: HealthResult[] }) {
  const last = history[history.length - 1];
  const okCount = history.filter((h) => h.ok).length;
  const avg = history.length ? Math.round(history.reduce((s, h) => s + h.latencyMs, 0) / history.length) : 0;
  return (
    <Card
      title={<>{icon} {title}</>}
      description={<code>{path}</code>}
      actions={last ? (last.ok ? <Badge tone="green">Operational</Badge> : <Badge tone="red">{last.status === 0 ? "Unreachable" : `HTTP ${last.status}`}</Badge>) : <Badge>Checking</Badge>}
    >
      <p className="muted small" style={{ marginTop: 0 }}>{hint}</p>
      <div className="uptime" aria-label="Recent checks">
        {Array.from({ length: HISTORY }).map((_, i) => {
          const h = history[i - (HISTORY - history.length)];
          return <span key={i} className={`uptime-bar ${!h ? "empty" : h.ok ? "ok" : "bad"}`} title={h ? `${h.ok ? "OK" : "Failed"} · ${h.latencyMs} ms · ${new Date(h.checkedAt).toLocaleTimeString()}` : "No data"} />;
        })}
      </div>
      <div className="health-stats">
        <div><span className="muted small">Success</span><strong>{history.length ? Math.round((okCount / history.length) * 100) : 0}%</strong></div>
        <div><span className="muted small">Last latency</span><strong>{last ? `${last.latencyMs} ms` : "—"}</strong></div>
        <div><span className="muted small">Avg latency</span><strong>{history.length ? `${avg} ms` : "—"}</strong></div>
        <div><span className="muted small">Last check</span><strong>{last ? relativeTime(last.checkedAt) : "—"}</strong></div>
      </div>
      {last?.body && (
        <div className="small"><Dot tone={last.ok ? "green" : "red"} /> <code>{JSON.stringify(last.body)}</code></div>
      )}
    </Card>
  );
}
