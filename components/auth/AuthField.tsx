import type { InputHTMLAttributes } from "react";

type AuthFieldProps = InputHTMLAttributes<HTMLInputElement> & {
  /** Which form the field is in, to keep the error element's id unique on the page. */
  scope: "sign-in" | "sign-up";
  name: string;
  label: string;
  error?: string;
};

/** Labelled input with the API's message for it, if any, linked for screen readers. */
const AuthField = ({ scope, name, label, error, ...input }: AuthFieldProps) => {
  const errorId = `${scope}-${name}-error`;
  return (
    <label className="auth-form--field">
      <span>{label}</span>
      <input
        name={name}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? errorId : undefined}
        {...input}
      />
      {error && (
        <span id={errorId} className="auth-form--error">
          {error}
        </span>
      )}
    </label>
  );
};

export default AuthField;
