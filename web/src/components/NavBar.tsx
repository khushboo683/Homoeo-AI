"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState } from "react";
import { logout, me, type User } from "@/lib/auth";

export default function NavBar() {
  const router = useRouter();
  const [user, setUser] = useState<User | null>(null);
  const [loaded, setLoaded] = useState(false);

  const refresh = useCallback(() => {
    me()
      .then(setUser)
      .catch(() => setUser(null))
      .finally(() => setLoaded(true));
  }, []);

  useEffect(() => {
    refresh();
    window.addEventListener("auth-changed", refresh);
    return () => window.removeEventListener("auth-changed", refresh);
  }, [refresh]);

  async function onLogout() {
    await logout();
    setUser(null);
    router.push("/");
  }

  return (
    <header className="border-b">
      <nav className="mx-auto flex max-w-4xl items-center justify-between gap-4 p-4 text-sm">
        <div className="flex items-center gap-4">
          <Link href="/" className="font-semibold">
            Homoeo AI
          </Link>
          <Link href="/medicines">Medicines</Link>
        </div>
        <div className="flex items-center gap-3">
          {!loaded ? null : user ? (
            <>
              <span className="text-neutral-600">Hi, {user.name}</span>
              <button onClick={onLogout} className="underline">
                Sign out
              </button>
            </>
          ) : (
            <>
              <Link href="/login">Sign in</Link>
              <Link href="/register" className="rounded bg-emerald-700 px-3 py-1 text-white">
                Register
              </Link>
            </>
          )}
        </div>
      </nav>
    </header>
  );
}
