"use client";

import { useEffect, useRef, useState } from "react";
import { api, errorMessage } from "@/lib/api";
import type { Provider } from "@/lib/types";
import { AppleMark, GoogleMark } from "./Icons";
import { Alert, Button, Modal } from "./ui";

/* Minimal typings for the provider SDKs we load on demand. */
type GoogleId = {
  initialize: (o: { client_id: string; nonce: string; callback: (r: { credential: string }) => void; ux_mode?: string }) => void;
  renderButton: (el: HTMLElement, o: Record<string, unknown>) => void;
};
type AppleAuth = {
  init: (o: Record<string, unknown>) => void;
  signIn: () => Promise<{ authorization: { id_token: string; state?: string } }>;
};
declare global {
  interface Window {
    google?: { accounts: { id: GoogleId } };
    AppleID?: { auth: AppleAuth };
  }
}

const CLIENT_IDS: Record<Provider, string | undefined> = {
  google: process.env.NEXT_PUBLIC_GOOGLE_CLIENT_ID || undefined,
  apple: process.env.NEXT_PUBLIC_APPLE_CLIENT_ID || undefined,
};
const SCRIPTS: Record<Provider, string> = {
  google: "https://accounts.google.com/gsi/client",
  apple: "https://appleid.cdn-apple.com/appleauth/static/jsapi/appleid/1/en_US/appleid.auth.js",
};
const LABEL: Record<Provider, string> = { google: "Google", apple: "Apple" };

function loadScript(src: string): Promise<void> {
  return new Promise((resolve, reject) => {
    if (document.querySelector(`script[src="${src}"]`)) return resolve();
    const s = Object.assign(document.createElement("script"), { src, async: true });
    s.onload = () => resolve();
    s.onerror = () => reject(new Error("Could not load the sign-in SDK."));
    document.head.appendChild(s);
  });
}

/**
 * Runs the backend's nonce flow:
 *  1. POST …/challenge → nonce (login: /oauth/{p}/challenge, link: /me/providers/{p}/challenge)
 *  2. Provider SDK issues an ID token containing that nonce
 *  3. onToken(provider, idToken) posts it to /oauth/{p} or /me/providers/{p}
 */
export function ProviderSignIn({
  mode,
  onToken,
  providers = ["google", "apple"],
  linked = [],
}: {
  mode: "login" | "link";
  onToken: (p: Provider, idToken: string) => Promise<void>;
  providers?: Provider[];
  linked?: Provider[];
}) {
  const [active, setActive] = useState<{ provider: Provider; nonce: string } | null>(null);
  const [busy, setBusy] = useState<Provider | null>(null);
  const [error, setError] = useState<string | null>(null);

  async function start(p: Provider) {
    setError(null);
    setBusy(p);
    try {
      const { nonce } = mode === "login" ? await api.oauthChallenge(p) : await api.linkChallenge(p);
      await loadScript(SCRIPTS[p]);
      setActive({ provider: p, nonce });
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(null);
    }
  }

  async function finish(p: Provider, token: string) {
    setActive(null);
    setBusy(p);
    try {
      await onToken(p, token);
    } catch (e) {
      setError(errorMessage(e));
    } finally {
      setBusy(null);
    }
  }

  return (
    <div className="provider-list">
      {error && <Alert tone="error" onClose={() => setError(null)}>{error}</Alert>}
      {providers.map((p) => {
        const configured = Boolean(CLIENT_IDS[p]);
        const isLinked = linked.includes(p);
        return (
          <Button
            key={p}
            type="button"
            className="provider-btn"
            loading={busy === p}
            disabled={!configured || isLinked}
            icon={p === "google" ? <GoogleMark /> : <AppleMark />}
            onClick={() => start(p)}
            title={configured ? undefined : `Set NEXT_PUBLIC_${p.toUpperCase()}_CLIENT_ID to enable`}
          >
            {isLinked ? `${LABEL[p]} linked` : mode === "login" ? `Continue with ${LABEL[p]}` : `Link ${LABEL[p]}`}
            {!configured && <span className="muted small"> · not configured</span>}
          </Button>
        );
      })}
      {active && (
        <ProviderModal
          provider={active.provider}
          nonce={active.nonce}
          onClose={() => setActive(null)}
          onToken={(t) => finish(active.provider, t)}
          onError={(m) => {
            setActive(null);
            setError(m);
          }}
        />
      )}
    </div>
  );
}

function ProviderModal({ provider, nonce, onClose, onToken, onError }: { provider: Provider; nonce: string; onClose: () => void; onToken: (t: string) => void; onError: (m: string) => void }) {
  const googleEl = useRef<HTMLDivElement>(null);
  const clientId = CLIENT_IDS[provider]!;

  useEffect(() => {
    if (provider !== "google" || !googleEl.current || !window.google) return;
    window.google.accounts.id.initialize({ client_id: clientId, nonce, callback: (r) => onToken(r.credential) });
    window.google.accounts.id.renderButton(googleEl.current, { theme: "outline", size: "large", width: 300, text: "continue_with" });
  }, [provider, nonce, clientId]);

  async function apple() {
    const state = crypto.randomUUID();
    try {
      window.AppleID!.auth.init({ clientId, scope: "email", redirectURI: window.location.origin, state, nonce, usePopup: true });
      const r = await window.AppleID!.auth.signIn();
      if (r.authorization.state !== state) throw new Error("Apple sign-in state did not match. Try again.");
      onToken(r.authorization.id_token);
    } catch (e) {
      onError(e instanceof Error ? e.message : "Apple sign-in was cancelled.");
    }
  }

  return (
    <Modal title={`Continue with ${LABEL[provider]}`} onClose={onClose} width={420}>
      <p className="muted" style={{ marginTop: 0 }}>
        A one-time sign-in challenge was issued by the API. It expires in 5 minutes.
      </p>
      <div className="provider-modal-action">
        {provider === "google" ? (
          <div ref={googleEl} />
        ) : (
          <Button className="apple-btn" icon={<AppleMark />} onClick={apple}>
            Sign in with Apple
          </Button>
        )}
      </div>
    </Modal>
  );
}
