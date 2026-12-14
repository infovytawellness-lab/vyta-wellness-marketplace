import type { Metadata } from "next";

export const metadata: Metadata = {
  title: "Sign in | Vyta",
};

// The form is rendered by AuthCard in app/(auth)/layout.tsx, which picks it from the URL.
export default function Page() {
  return null;
}
