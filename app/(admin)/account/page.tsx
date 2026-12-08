"use client";

import { useEffect, useState } from "react";
import { useAuth } from "@/components/AuthProvider";
import { IconKey, IconLink, IconShield, IconUser } from "@/components/Icons";
import { ProviderSignIn } from "@/components/ProviderSignIn";
import { Alert, Badge, Button, Card, CopyButton, DefList, Field, Input, PageHeader, useToast } from "@/components/ui";
import { api, ApiError, errorMessage } from "@/lib/api";
import { formatDate, relativeTime } from "@/lib/format";

export default function AccountPage() {
  const { user, session, setUser } = useAuth();
  const toast = useToast();

  useEffect(() => {
    // Refresh from GET /auth/me, then jump to #methods if linked from the sidebar.
    api.me().then(setUser).catch(() => {});
    if (location.hash === "#methods") document.getElementById("methods")?.scrollIntoView({ behavior: "smooth" });
  }, [setUser]);

  if (!user || !session) return null;

  return (
    <>
      <PageHeader
        title="My account"
        description="Your administrator profile, sign-in credentials and linked sign-in methods."
        aside={user.profile_complete ? <Badge tone="green">Profile complete</Badge> : <Badge tone="orange">Profile incomplete</Badge>}
      />

      <div className="grid-2">
        <Card title={<><IconUser size={16} /> Account</>}>
          <DefList
            items={[
              { label: "Account ID", value: <span className="mono small">{user.id} <CopyButton value={user.id} /></span> },
              { label: "Email", value: user.email },
              { label: "Username", value: user.username ?? <span className="muted">Not set (social sign-in only)</span> },
              { label: "Emirates ID", value: user.emirates_id_on_file ? <Badge tone="green">On file · encrypted</Badge> : <Badge>Not provided</Badge> },
            ]}
          />
        </Card>
        <Card title={<><IconShield size={16} /> Current session</>}>
          <DefList
            items={[
              { label: "Token type", value: session.token_type },
              { label: "Expires", value: <>{formatDate(session.expires_at)} <span className="muted small">({relativeTime(session.expires_at)})</span></> },
              { label: "Revocation", value: <span className="muted">Signing out calls POST /auth/logout and revokes this token.</span> },
            ]}
          />
        </Card>
      </div>

      <ProfileForm onSaved={(a) => { setUser(a); toast("success", "Profile updated"); }} />
      {user.username === null && <CredentialsForm onSaved={(a) => { setUser(a); toast("success", "Username and password set"); }} />}

      <div id="methods">
        <Card
          title={<><IconLink size={16} /> Sign-in methods</>}
          description="Link Google or Apple so you can sign in with them too. Each can be linked once; accounts are never merged by email."
        >
          <div className="signin-methods">
            <div className="signin-method">
              <IconKey size={18} />
              <div className="grow">
                <strong>Username &amp; password</strong>
                <div className="muted small">{user.username ? `Signed in as ${user.username}` : "Not set up yet"}</div>
              </div>
              {user.username ? <Badge tone="green">Enabled</Badge> : <Badge>Not set</Badge>}
            </div>
          </div>
          <ProviderSignIn
            mode="link"
            onToken={async (p, token) => {
              await api.linkProvider(p, token); // POST /auth/me/providers/{provider}
              toast("success", `${p === "google" ? "Google" : "Apple"} linked to your account`);
            }}
          />
          <p className="muted small">The API doesn&apos;t expose which providers are already linked; linking one twice returns a conflict.</p>
        </Card>
      </div>
    </>
  );
}

function ProfileForm({ onSaved }: { onSaved: (a: import("@/lib/types").Account) => void }) {
  const { user } = useAuth();
  const [form, setForm] = useState({ first_name: "", last_name: "", address: "", phone_number: "", emirates_id: "" });
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (user) setForm({ first_name: user.first_name, last_name: user.last_name, address: user.address, phone_number: user.phone_number, emirates_id: "" });
  }, [user]);

  if (!user) return null;
  const set = (k: keyof typeof form) => (e: React.ChangeEvent<HTMLInputElement>) => setForm((f) => ({ ...f, [k]: e.target.value }));

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    setFields({});
    try {
      const { emirates_id, ...rest } = form;
      // Omit emirates_id when blank so the stored value is kept.
      onSaved(await api.updateProfile(emirates_id.trim() ? { ...rest, emirates_id } : rest));
      setForm((f) => ({ ...f, emirates_id: "" }));
    } catch (err) {
      if (err instanceof ApiError && err.fields) setFields(err.fields);
      else setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card title="Profile" description="Sent to PUT /api/v1/auth/me/profile. All fields are required.">
      <form onSubmit={submit} className="stack">
        {error && <Alert tone="error">{error}</Alert>}
        <div className="form-grid">
          <Field label="First name" required error={fields.first_name}><Input value={form.first_name} onChange={set("first_name")} maxLength={100} /></Field>
          <Field label="Last name" required error={fields.last_name}><Input value={form.last_name} onChange={set("last_name")} maxLength={100} /></Field>
          <Field label="Phone number" required error={fields.phone_number} hint="International format, e.g. +971501234567"><Input value={form.phone_number} onChange={set("phone_number")} placeholder="+971501234567" /></Field>
          <Field
            label="Emirates ID"
            required={!user.emirates_id_on_file}
            error={fields.emirates_id}
            hint={user.emirates_id_on_file ? "On file. Leave blank to keep it, or enter a new one to replace it." : "15 digits starting with 784, hyphens optional"}
          >
            <Input value={form.emirates_id} onChange={set("emirates_id")} placeholder={user.emirates_id_on_file ? "•••-••••-•••••••-•" : "784-2000-0000000-1"} autoComplete="off" />
          </Field>
        </div>
        <Field label="Address" required error={fields.address}><Input value={form.address} onChange={set("address")} maxLength={500} placeholder="Dubai, UAE" /></Field>
        <div className="form-actions"><Button variant="primary" type="submit" loading={busy}>Save profile</Button></div>
      </form>
    </Card>
  );
}

function CredentialsForm({ onSaved }: { onSaved: (a: import("@/lib/types").Account) => void }) {
  const [form, setForm] = useState({ username: "", password: "", confirm: "" });
  const [fields, setFields] = useState<Record<string, string>>({});
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (form.password !== form.confirm) return setFields({ confirm: "passwords do not match" });
    setBusy(true);
    setError(null);
    setFields({});
    try {
      onSaved(await api.setCredentials({ username: form.username, password: form.password }));
    } catch (err) {
      if (err instanceof ApiError && err.fields) setFields(err.fields);
      else setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <Card title="Set a username and password" description="One-time setup for accounts created with Google or Apple (POST /auth/me/credentials).">
      <form onSubmit={submit} className="stack">
        {error && <Alert tone="error">{error}</Alert>}
        <div className="form-grid three">
          <Field label="Username" required error={fields.username} hint="3–32 letters, digits or underscores"><Input value={form.username} onChange={(e) => setForm({ ...form, username: e.target.value })} autoComplete="username" /></Field>
          <Field label="Password" required error={fields.password} hint="At least 15 characters"><Input type="password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} autoComplete="new-password" /></Field>
          <Field label="Confirm password" required error={fields.confirm}><Input type="password" value={form.confirm} onChange={(e) => setForm({ ...form, confirm: e.target.value })} autoComplete="new-password" /></Field>
        </div>
        <div className="form-actions"><Button variant="primary" type="submit" loading={busy}>Save credentials</Button></div>
      </form>
    </Card>
  );
}
