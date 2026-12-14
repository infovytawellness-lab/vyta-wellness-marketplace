"use client";

import Link from "next/link";
import type { FormEvent } from "react";
import { ROUTES } from "@/lib/constants/routes";
import { useAuthStore } from "@/lib/store/authStore";

const SignInForm = () => {
  // Set by a successful sign-up, which then slides over to this form.
  const registeredEmail = useAuthStore((state) => state.registeredEmail);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    // TODO: hook up authentication.
  };

  return (
    <form className="auth-form" onSubmit={handleSubmit}>
      <div className="auth-form--intro">
        <h2 className="auth-form--title">Welcome back</h2>
        <p className="auth-form--subtitle">Sign in to your Vyta account.</p>
      </div>

      {registeredEmail && (
        <p className="auth-form--notice" role="status">
          Account created for {registeredEmail}. Sign in to continue.
        </p>
      )}

      <label className="auth-form--field">
        <span>Email</span>
        <input type="email" name="email" autoComplete="email" required />
      </label>

      <label className="auth-form--field">
        <span>Password</span>
        <input type="password" name="password" autoComplete="current-password" required />
      </label>

      <button type="submit" className="auth-form--submit">
        Sign in
      </button>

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
