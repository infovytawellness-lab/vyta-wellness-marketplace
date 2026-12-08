"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useAuth } from "@/components/AuthProvider";
import { VytaLogo } from "@/components/VytaLogo";
import { ProviderSignIn } from "@/components/ProviderSignIn";
import { Alert, Button, Field, Input } from "@/components/ui";
import { api, ApiError, errorMessage } from "@/lib/api";

export default function LoginPage() {
  const { ready, session, signIn } = useAuth();
  const router = useRouter();
  const [login, setLogin] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (ready && session) router.replace("/");
  }, [ready, session, router]);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      signIn(await api.login(login.trim(), password)); // POST /auth/login
      router.replace("/");
    } catch (err) {
      setError(err instanceof ApiError && err.status === 401 && err.code === "unauthorized"
        ? "Incorrect username/email or password."
        : errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div className="auth-brand">
          <VytaLogo size={40} />
          <div>
            <h1>Vyta Wellness Admin</h1>
            <p className="muted">Sign in to manage the marketplace</p>
          </div>
        </div>

        {error && <Alert tone="error">{error}</Alert>}

        <form onSubmit={submit} className="stack">
          <Field label="Username or email">
            <Input value={login} onChange={(e) => setLogin(e.target.value)} autoComplete="username" autoFocus required />
          </Field>
          <Field label="Password">
            <Input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required />
          </Field>
          <Button variant="primary" type="submit" loading={busy} className="w-full">
            Sign in
          </Button>
        </form>

        <div className="divider"><span>or</span></div>

        <ProviderSignIn
          mode="login"
          onToken={async (p, token) => {
            signIn(await api.oauthLogin(p, token)); // POST /auth/oauth/{provider}
            router.replace("/");
          }}
        />

        <p className="auth-foot muted small">Sessions last 24 hours. Your token is revoked when you sign out.</p>
      </div>
    </div>
  );
}
