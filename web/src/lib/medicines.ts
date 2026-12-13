import { api } from "./api";

export type Product = {
  id: number;
  remedy_id: number;
  name: string;
  common_name?: string;
  brand: string;
  potency: string;
  form: string;
  pack_size: string;
  price_paise: number;
  in_stock: boolean;
  requires_rx: boolean;
  description?: string;
  keywords?: string[];
};

export type Page = { items: Product[]; total: number };

export const rupees = (paise: number) =>
  new Intl.NumberFormat("en-IN", { style: "currency", currency: "INR" }).format(paise / 100);

export const listMedicines = (params: Record<string, string>) => {
  const qs = new URLSearchParams(
    Object.entries(params).filter(([, v]) => v !== ""),
  ).toString();
  return api<Page>(`/api/medicines${qs ? `?${qs}` : ""}`, { cache: "no-store" });
};

export const getMedicine = (id: string) =>
  api<Product>(`/api/medicines/${id}`, { cache: "no-store" });
