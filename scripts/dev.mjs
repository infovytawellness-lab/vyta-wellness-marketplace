/**
 * `npm run dev`: starts `next dev` with .env.dev loaded.
 *
 * Next.js only looks for .env.development in dev, so it would skip .env.dev. This loads it
 * into the environment before Next starts, which also keeps the values when Next reloads
 * its env files mid-session.
 *
 * Priority, highest first: the real environment, .env.local, .env.dev. (.env.local is read
 * here too because anything in the environment beats Next's own files, so without this
 * .env.dev would override it.) Blank values are skipped, so an empty `KEY=` never hides a
 * value set further down. Restart the dev server after editing .env.dev.
 */
import { spawn } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { parseEnv } from "node:util";

for (const file of [".env.local", ".env.dev"]) {
  if (!existsSync(file)) continue;
  for (const [key, value] of Object.entries(parseEnv(readFileSync(file, "utf8")))) {
    if (value && !process.env[key]) process.env[key] = value;
  }
}

const nextBin = createRequire(import.meta.url).resolve("next/dist/bin/next");
const child = spawn(process.execPath, [nextBin, "dev", ...process.argv.slice(2)], {
  stdio: "inherit",
});

// Ctrl+C reaches the child directly (same console); just pass its exit status on.
child.on("exit", (code, signal) => process.exit(code ?? (signal ? 1 : 0)));
