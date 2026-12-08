"use client";

import { useState } from "react";
import { Alert, Badge, Button, Modal } from "@/components/ui";
import { IconFile, IconUpload } from "@/components/Icons";
import { api, errorMessage } from "@/lib/api";
import { parseImport, type ImportRow } from "@/lib/csv";
import { formatMoney } from "@/lib/format";
import type { Product } from "@/lib/types";

type Result = { status: "pending" | "ok" | "error"; message?: string };

/** Bulk create: one POST /api/v1/products per row (the API has no bulk endpoint). */
export function ImportDialog({ onClose, onCreated }: { onClose: () => void; onCreated: (p: Product) => void }) {
  const [file, setFile] = useState<string | null>(null);
  const [rows, setRows] = useState<ImportRow[]>([]);
  const [parseError, setParseError] = useState<string | null>(null);
  const [results, setResults] = useState<Record<number, Result>>({});
  const [running, setRunning] = useState(false);
  const done = Object.values(results).filter((r) => r.status !== "pending").length;
  const valid = rows.filter((r) => r.problems.length === 0);

  async function pick(f: File) {
    setParseError(null);
    setResults({});
    setFile(f.name);
    try {
      const parsed = parseImport(await f.text(), f.name);
      if (!parsed.length) throw new Error("No rows found. Expected a CSV with a header row, or a JSON array.");
      setRows(parsed);
    } catch (e) {
      setRows([]);
      setParseError(e instanceof Error ? e.message : "Could not read that file.");
    }
  }

  async function run() {
    setRunning(true);
    const init: Record<number, Result> = {};
    valid.forEach((r) => (init[r.line] = { status: "pending" }));
    setResults(init);
    for (const r of valid) {
      try {
        const p = await api.createProduct(r.input);
        onCreated(p);
        setResults((s) => ({ ...s, [r.line]: { status: "ok" } }));
      } catch (e) {
        setResults((s) => ({ ...s, [r.line]: { status: "error", message: errorMessage(e) } }));
      }
    }
    setRunning(false);
  }

  const finished = !running && done > 0;
  const okCount = Object.values(results).filter((r) => r.status === "ok").length;

  return (
    <Modal
      title="Import products"
      onClose={running ? () => {} : onClose}
      width={760}
      footer={
        <>
          <span className="muted small grow">
            {finished ? `${okCount} created, ${done - okCount} failed` : rows.length ? `${valid.length} of ${rows.length} rows ready` : ""}
          </span>
          <Button variant="ghost" onClick={onClose} disabled={running}>{finished ? "Close" : "Cancel"}</Button>
          {!finished && (
            <Button variant="primary" onClick={run} loading={running} disabled={!valid.length}>
              {running ? `Importing ${done}/${valid.length}` : `Import ${valid.length} product${valid.length === 1 ? "" : "s"}`}
            </Button>
          )}
        </>
      }
    >
      <label className="dropzone">
        <input type="file" accept=".csv,.json,text/csv,application/json" hidden disabled={running} onChange={(e) => e.target.files?.[0] && pick(e.target.files[0])} />
        {file ? <IconFile size={22} /> : <IconUpload size={22} />}
        <div>
          <strong>{file ?? "Choose a CSV or JSON file"}</strong>
          <div className="muted small">
            Columns: <code>sku, name, description, price_cents</code> (or <code>price</code>), <code>currency, stock</code>. Files exported from this panel work as-is.
          </div>
        </div>
      </label>
      {parseError && <Alert tone="error">{parseError}</Alert>}
      {rows.length > 0 && (
        <div className="table-scroll" style={{ maxHeight: 340 }}>
          <table className="table compact">
            <thead>
              <tr><th>Row</th><th>SKU</th><th>Name</th><th>Price</th><th>Stock</th><th>Status</th></tr>
            </thead>
            <tbody>
              {rows.map((r) => {
                const res = results[r.line];
                return (
                  <tr key={r.line}>
                    <td className="muted">{r.line}</td>
                    <td className="mono">{r.input.sku || "—"}</td>
                    <td className="truncate" style={{ maxWidth: 220 }}>{r.input.name || "—"}</td>
                    <td>{Number.isInteger(r.input.price_cents) ? formatMoney(r.input.price_cents, r.input.currency) : "—"}</td>
                    <td>{r.input.stock}</td>
                    <td>
                      {r.problems.length ? <span className="text-red small">{r.problems.join("; ")}</span>
                        : !res ? <Badge>Ready</Badge>
                        : res.status === "pending" ? <span className="spinner" />
                        : res.status === "ok" ? <Badge tone="green">Created</Badge>
                        : <span className="text-red small">{res.message}</span>}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </Modal>
  );
}
