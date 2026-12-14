"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import type { SubmitEvent } from "react";
import { ROUTES } from "@/lib/constants/routes";
import type { SignUpPayload } from "@/lib/types/auth";
import { useAuthStore } from "@/lib/store/authStore";
import AuthField from "./AuthField";

type SignUpField = keyof SignUpPayload;

/** Form order, used to focus the first field the API rejected. */
const FIELDS: SignUpField[] = [
  "first_name",
  "last_name",
  "email",
  "phone_number",
  "address",
  "emirates_id",
  "username",
  "password",
];

/** Reads the form as typed; the API does all the checking. */
const readForm = (form: HTMLFormElement): SignUpPayload => {
  const data = new FormData(form);
  return Object.fromEntries(
    FIELDS.map((name) => [name, String(data.get(name) ?? "")]),
  ) as unknown as SignUpPayload;
};

const SignUpForm = () => {
  const router = useRouter();

  const register = useAuthStore((state) => state.register);
  const isSubmitting = useAuthStore((state) => state.registerStatus === "loading");
  const serverError = useAuthStore((state) => state.registerError);
  const fieldErrors = useAuthStore((state) => state.registerFieldErrors);

  const errorFor = (name: SignUpField) => fieldErrors[name]?.[0];

  const handleSubmit = async (event: SubmitEvent<HTMLFormElement>) => {
    event.preventDefault();
    const form = event.currentTarget;

    const ok = await register(readForm(form));
    if (ok) {
      form.reset();
      router.replace(ROUTES.signIn, { scroll: false });
      return;
    }

    // Move focus to the first field the API rejected, for keyboard and screen-reader users.
    const { registerFieldErrors } = useAuthStore.getState();
    const first = FIELDS.find((name) => registerFieldErrors[name]);
    if (first) form.querySelector<HTMLInputElement>(`[name="${first}"]`)?.focus();
  };

  return (
    <form className="auth-form" onSubmit={handleSubmit} noValidate>
      <div className="auth-form--intro">
        <h2 className="auth-form--title">Create your account</h2>
        <p className="auth-form--subtitle">Join Vyta in a few seconds.</p>
      </div>

      {serverError && (
        <p className="auth-form--alert" role="alert">
          {serverError}
        </p>
      )}

      <div className="auth-form--row">
        <AuthField
          scope="sign-up"
          name="first_name"
          label="First name"
          type="text"
          autoComplete="given-name"
          error={errorFor("first_name")}
        />
        <AuthField
          scope="sign-up"
          name="last_name"
          label="Last name"
          type="text"
          autoComplete="family-name"
          error={errorFor("last_name")}
        />
      </div>

      <AuthField
        scope="sign-up"
        name="email"
        label="Email"
        type="email"
        autoComplete="email"
        error={errorFor("email")}
      />

      <AuthField
        scope="sign-up"
        name="phone_number"
        label="Phone number"
        type="tel"
        autoComplete="tel"
        placeholder="+971501234567"
        error={errorFor("phone_number")}
      />

      <AuthField
        scope="sign-up"
        name="address"
        label="Address"
        type="text"
        autoComplete="street-address"
        error={errorFor("address")}
      />

      <AuthField
        scope="sign-up"
        name="emirates_id"
        label="Emirates ID"
        type="text"
        inputMode="numeric"
        autoComplete="off"
        placeholder="784-XXXX-XXXXXXX-X"
        error={errorFor("emirates_id")}
      />

      <AuthField
        scope="sign-up"
        name="username"
        label="Username"
        type="text"
        autoComplete="username"
        error={errorFor("username")}
      />

      <AuthField
        scope="sign-up"
        name="password"
        label="Password"
        type="password"
        autoComplete="new-password"
        error={errorFor("password")}
      />

      <button type="submit" className="auth-form--submit" disabled={isSubmitting}>
        {isSubmitting ? "Creating account…" : "Sign up"}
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
