"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { login, register } from "@/lib/auth";

export default function AuthForm({ mode }: { mode: "login" | "register" }) {
  const router = useRouter();
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const isRegister = mode === "register";

  async function onSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setError("");
    const f = new FormData(e.currentTarget);
    const email = String(f.get("email"));
    const password = String(f.get("password"));
    setBusy(true);
    try {
      if (isRegister) {
        await register({ name: String(f.get("name")), email, password, phone: String(f.get("phone") ?? "") });
      } else {
        await login({ email, password });
      }
      window.dispatchEvent(new Event("auth-changed"));
      router.push("/medicines");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Something went wrong");
    } finally {
      setBusy(false);
    }
  }

  const input = "mt-1 w-full rounded border px-3 py-2";
  return (
    <main className="mx-auto max-w-sm p-6">
      <h1 className="text-2xl font-semibold">{isRegister ? "Create account" : "Sign in"}</h1>
      <form onSubmit={onSubmit} className="mt-4 space-y-3">
        {isRegister && (
          <label className="block text-sm">
            Name
            <input name="name" required maxLength={100} autoComplete="name" className={input} />
          </label>
        )}
        <label className="block text-sm">
          Email
          <input name="email" type="email" required autoComplete="email" className={input} />
        </label>
        {isRegister && (
          <label className="block text-sm">
            Phone (optional)
            <input name="phone" type="tel" autoComplete="tel" className={input} />
          </label>
        )}
        <label className="block text-sm">
          Password
          <input
            name="password"
            type="password"
            required
            minLength={isRegister ? 8 : undefined}
            autoComplete={isRegister ? "new-password" : "current-password"}
            className={input}
          />
          {isRegister && <span className="text-xs text-neutral-600">At least 8 characters</span>}
        </label>
        {error && (
          <p role="alert" className="text-sm text-red-700">
            {error}
          </p>
        )}
        <button disabled={busy} className="w-full rounded bg-emerald-700 px-4 py-2 text-white disabled:opacity-60">
          {busy ? "Please wait…" : isRegister ? "Create account" : "Sign in"}
        </button>
      </form>
      <p className="mt-4 text-sm">
        {isRegister ? "Already have an account? " : "New here? "}
        <Link className="text-emerald-700 underline" href={isRegister ? "/login" : "/register"}>
          {isRegister ? "Sign in" : "Create an account"}
        </Link>
      </p>
    </main>
  );
}
