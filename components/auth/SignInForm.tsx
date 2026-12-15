"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import type { SubmitEvent } from "react";
import { publicEnv } from "@/lib/config/env";
import { ROUTES } from "@/lib/constants/routes";
import type { SignInPayload } from "@/lib/types/auth";
import { useAuthStore } from "@/lib/store/authStore";
import AuthField from "./AuthField";
import GoogleSignInButton from "./GoogleSignInButton";
import { useIsInAuthModal } from "./AuthModal";

type SignInField = keyof SignInPayload;

/** Form order, used to focus the first field the API rejected. */
const FIELDS: SignInField[] = ["login", "password"];

/** Reads the form as typed; the API does all the checking. */
const readForm = (form: HTMLFormElement): SignInPayload => {
  const data = new FormData(form);
  return {
    login: String(data.get("login") ?? ""),
    password: String(data.get("password") ?? ""),
  };
};

const SignInForm = () => {
  const router = useRouter();
  const isInModal = useIsInAuthModal();

  // Set by a successful sign-up, which then slides over to this form.
  const registeredEmail = useAuthStore((state) => state.registeredEmail);

  const login = useAuthStore((state) => state.login);
  const socialLogin = useAuthStore((state) => state.socialLogin);
  const isSubmitting = useAuthStore((state) => state.loginStatus === "loading");
  const serverError = useAuthStore((state) => state.loginError);
  const fieldErrors = useAuthStore((state) => state.loginFieldErrors);

  const errorFor = (name: SignInField) => fieldErrors[name]?.[0];

  // The modal closes onto the page it was opened from; the full page goes home.
  const leave = () => {
    if (isInModal) router.back();
    else router.replace(ROUTES.home);
  };

  /** Google gave us an ID token: trade it for a Vyta session. */
  const handleGoogleCredential = async (idToken: string) => {
    if (await socialLogin("google", idToken)) leave();
  };

  const handleSubmit = async (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = event.currentTarget;

    const ok = await login(readForm(form));
    if (ok) {
      form.reset();
      leave();
      return;
    }

    // Move focus to the first field the API rejected, for keyboard and screen-reader users.
    const { loginFieldErrors } = useAuthStore.getState();
    const first = FIELDS.find((name) => loginFieldErrors[name]);
    if (first) form.querySelector<HTMLInputElement>(`[name="${first}"]`)?.focus();
  };

  return (
    <form className="auth-form" onSubmit={handleSubmit} noValidate>
      <div className="auth-form--intro">
        <h2 className="auth-form--title">Welcome back</h2>
        <p className="auth-form--subtitle">Sign in to your Vyta account.</p>
      </div>

      {registeredEmail && (
        <p className="auth-form--notice" role="status">
          Account created for {registeredEmail}. Sign in to continue.
        </p>
      )}

      {serverError && (
        <p className="auth-form--alert" role="alert">
          {serverError}
        </p>
      )}

      <AuthField
        // Remount when an account is created, so the new email fills the field.
        key={registeredEmail ?? ""}
        defaultValue={registeredEmail ?? ""}
        scope="sign-in"
        name="login"
        label="Email or username"
        type="text"
        autoComplete="username"
        autoCapitalize="none"
        spellCheck={false}
        error={errorFor("login")}
      />

      <AuthField
        scope="sign-in"
        name="password"
        label="Password"
        type="password"
        autoComplete="current-password"
        error={errorFor("password")}
      />

      <button type="submit" className="auth-form--submit" disabled={isSubmitting}>
        {isSubmitting ? "Signing in…" : "Sign in"}
      </button>

      {publicEnv.googleClientId && (
        <>
          <p className="auth-form--divider">or</p>
          <GoogleSignInButton onCredential={handleGoogleCredential} disabled={isSubmitting} />
        </>
      )}

      <p className="auth-form--switch">
        New to Vyta?{" "}
        <Link href={ROUTES.signUp} replace scroll={false}>
          Create an account
        </Link>
      </p>
    </form>
  );
};

export default SignInForm;
