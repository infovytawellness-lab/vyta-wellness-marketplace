"use client";

import Link from "next/link";
import type { FormEvent } from "react";
import { ROUTES } from "@/lib/constants/routes";
import type { SignUpPayload } from "@/lib/types/auth";

/** Reads the form into the API's shape. The browser has already checked required and pattern. */
const toPayload = (form: HTMLFormElement): SignUpPayload => {
  const data = new FormData(form);
  const text = (name: keyof SignUpPayload) => String(data.get(name) ?? "").trim();

  return {
    first_name: text("first_name"),
    last_name: text("last_name"),
    email: text("email"),
    address: text("address"),
    // Accepts 784-1990-1234567-1 or 784199012345671; the dashes are dropped.
    emirates_id: Number(text("emirates_id").replace(/\D/g, "")),
    phone_number: text("phone_number"),
    username: text("username"),
    // Not trimmed: spaces can be part of a password.
    password: String(data.get("password") ?? ""),
  };
};

const SignUpForm = () => {
  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const payload = toPayload(event.currentTarget);
    void payload;
    // TODO: send `payload` to the account-creation endpoint.
  };

  return (
    <form className="auth-form" onSubmit={handleSubmit}>
      <div className="auth-form--intro">
        <h2 className="auth-form--title">Create your account</h2>
        <p className="auth-form--subtitle">Join Vyta in a few seconds.</p>
      </div>

      <div className="auth-form--row">
        <label className="auth-form--field">
          <span>First name</span>
          <input type="text" name="first_name" autoComplete="given-name" required />
        </label>

        <label className="auth-form--field">
          <span>Last name</span>
          <input type="text" name="last_name" autoComplete="family-name" required />
        </label>
      </div>

      <label className="auth-form--field">
        <span>Email</span>
        <input type="email" name="email" autoComplete="email" required />
      </label>

      <label className="auth-form--field">
        <span>Phone number</span>
        <input
          type="tel"
          name="phone_number"
          autoComplete="tel"
          placeholder="+971 50 123 4567"
          required
        />
      </label>

      <label className="auth-form--field">
        <span>Address</span>
        <input type="text" name="address" autoComplete="street-address" required />
      </label>

      <label className="auth-form--field">
        <span>Emirates ID</span>
        <input
          type="text"
          name="emirates_id"
          inputMode="numeric"
          autoComplete="off"
          placeholder="784-XXXX-XXXXXXX-X"
          pattern="784-?\d{4}-?\d{7}-?\d"
          title="15 digits starting with 784, e.g. 784-1990-1234567-1"
          required
        />
      </label>

      <label className="auth-form--field">
        <span>Username</span>
        <input type="text" name="username" autoComplete="username" required />
      </label>

      <label className="auth-form--field">
        <span>Password</span>
        <input type="password" name="password" autoComplete="new-password" minLength={8} required />
      </label>

      <button type="submit" className="auth-form--submit">
        Sign up
      </button>

      <p className="auth-form--switch">
        Already have an account?{" "}
        <Link href={ROUTES.signIn} replace scroll={false}>
          Sign in
        </Link>
      </p>
    </form>
  );
};

export default SignUpForm;
