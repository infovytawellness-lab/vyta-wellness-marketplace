"use client";

import { useState } from "react";
import { Alert, Badge, Button, Card, CopyButton, DefList, Field, Input, PageHeader } from "@/components/ui";
import { api, ApiError, errorMessage } from "@/lib/api";
import type { Account } from "@/lib/types";

const EMPTY = { first_name: "", last_name: "", email: "", username: "", password: "", phone_number: "", emirates_id: "", address: "" };

export default function CreateAccountPage() {
  const [form, setForm] = useState(EMPTY);
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [created, setCreated] = useState<Account | null>(null);
  const set = (k: keyof typeof EMPTY) => (e: React.ChangeEvent<HTMLInputElement>) => setForm((f) => ({ ...f, [k]: e.target.value }));

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    setFields({});
    try {
      // POST /auth/register returns a session for the NEW account; we keep the admin signed in
      // and don't store it.
      const s = await api.register(form);
      setCreated(s.user);
      setForm(EMPTY);
    } catch (err) {
      if (err instanceof ApiError && err.fields) setFields(err.fields);
      setError(err instanceof ApiError && err.fields ? "Fix the highlighted fields." : errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <PageHeader title="Create account" description="Register a marketplace account with a username and password on someone's behalf." />

      {created && (
        <Alert tone="success" title="Account created" onClose={() => setCreated(null)}>
          <DefList
            items={[
              { label: "Account ID", value: <span className="mono small">{created.id} <CopyButton value={created.id} /></span> },
              { label: "Email", value: created.email },
              { label: "Username", value: created.username ?? "—" },
              { label: "Profile", value: created.profile_complete ? <Badge tone="green">Complete</Badge> : <Badge tone="orange">Incomplete</Badge> },
            ]}
          />
          <p className="small muted">Share the password with the customer securely. They can sign in with their username or email.</p>
        </Alert>
      )}

      <Card title="Account details" description="Sent to POST /api/v1/auth/register. Every field is required.">
        <form onSubmit={submit} className="stack" autoComplete="off">
          {error && <Alert tone="error">{error}</Alert>}
          <h4 className="form-section">Sign-in</h4>
          <div className="form-grid three">
            <Field label="Email" required error={fields.email}><Input type="email" value={form.email} onChange={set("email")} placeholder="ali@example.com" /></Field>
            <Field label="Username" required error={fields.username} hint="3–32 letters, digits or underscores"><Input value={form.username} onChange={set("username")} placeholder="ali_ahmed" /></Field>
            <Field label="Password" required error={fields.password} hint={`At least 15 characters (${[...form.password].length}/15)`}><Input type="password" value={form.password} onChange={set("password")} autoComplete="new-password" /></Field>
          </div>
          <h4 className="form-section">Profile</h4>
          <div className="form-grid">
            <Field label="First name" required error={fields.first_name}><Input value={form.first_name} onChange={set("first_name")} maxLength={100} /></Field>
            <Field label="Last name" required error={fields.last_name}><Input value={form.last_name} onChange={set("last_name")} maxLength={100} /></Field>
            <Field label="Phone number" required error={fields.phone_number} hint="International format, e.g. +971501234567"><Input value={form.phone_number} onChange={set("phone_number")} placeholder="+971501234567" /></Field>
            <Field label="Emirates ID" required error={fields.emirates_id} hint="15 digits starting with 784, hyphens optional"><Input value={form.emirates_id} onChange={set("emirates_id")} placeholder="784-2000-0000000-1" /></Field>
          </div>
          <Field label="Address" required error={fields.address}><Input value={form.address} onChange={set("address")} maxLength={500} placeholder="Dubai, UAE" /></Field>
          <div className="form-actions">
            <Button type="button" variant="ghost" onClick={() => { setForm(EMPTY); setFields({}); setError(null); }}>Clear</Button>
            <Button variant="primary" type="submit" loading={busy}>Create account</Button>
          </div>
        </form>
      </Card>
      <p className="muted small">The backend has no endpoint to list, edit or delete accounts yet, so only creation is available here.</p>
    </>
  );
}
