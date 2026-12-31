import type { Metadata } from "next";
import Image from "next/image";
import Link from "next/link";
import { Geist, Geist_Mono } from "next/font/google";
import AuthCard from "@/components/auth/AuthCard";
import { GuestOnlyGuard } from "@/components/guards/GuestOnlyGuard";
import { ROUTES } from "@/lib/constants/routes";
import "../globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "Vyta account",
};

// Full-page /sign-in and /sign-up, shown on a direct visit, a shared link or a refresh.
// (Opened from the products area, the same routes show as a modal instead: see
// app/products/@auth.) The card lives here rather than in the pages so it stays
// mounted between the two routes and the slide animation can play.
export default function AuthLayout({ children }: { children: React.ReactNode }) {
  return (
    <html
      lang="en"
      className={`${geistSans.variable} ${geistMono.variable} h-full antialiased`}
    >
      <body className="min-h-full flex flex-col">
        {/* Signed-in users never see these pages: the guard sends them home. */}
        <GuestOnlyGuard>
          <main className="auth-page">
            <Link href={ROUTES.home} className="auth-page--logo" aria-label="Vyta home">
              <Image src="/svg/vita-logo.svg" alt="Vyta logo" width={140} height={46} priority />
            </Link>
            <AuthCard />
          </main>
        </GuestOnlyGuard>
        {/* The pages are empty. Outside the guard, which renders nothing on the server: Next.js
            reports an error in development for a page that is never rendered. */}
        {children}
      </body>
    </html>
  );
}
