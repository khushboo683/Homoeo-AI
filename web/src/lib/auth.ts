import { api } from "./api";

export type User = {
  id: number;
  email: string;
  name: string;
  phone?: string;
  role: "customer" | "doctor" | "pharmacist" | "admin";
};

export const register = (body: { name: string; email: string; password: string; phone?: string }) =>
  api<User>("/api/auth/register", { method: "POST", body: JSON.stringify(body) });

export const login = (body: { email: string; password: string }) =>
  api<User>("/api/auth/login", { method: "POST", body: JSON.stringify(body) });

export const me = () => api<User>("/api/auth/me");

export async function logout() {
  const base = process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080";
  await fetch(`${base}/api/auth/logout`, { method: "POST", credentials: "include" });
}
