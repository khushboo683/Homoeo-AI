import Link from "next/link";
import { Suspense } from "react";
import { listMedicines, rupees } from "@/lib/medicines";

type SearchParams = Promise<Record<string, string | string[] | undefined>>;

const first = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v) ?? "";

async function Results({ searchParams }: { searchParams: SearchParams }) {
  const sp = await searchParams;
  const params = {
    q: first(sp.q),
    potency: first(sp.potency),
    form: first(sp.form),
    in_stock: first(sp.in_stock),
  };

  let page;
  try {
    page = await listMedicines(params);
  } catch {
    return (
      <main className="mx-auto max-w-4xl p-6">
        <h1 className="text-2xl font-semibold">Medicines</h1>
        <p className="mt-4 text-red-700">Could not load medicines. Please try again shortly.</p>
      </main>
    );
  }

  return (
    <main className="mx-auto max-w-4xl p-6">
      <h1 className="text-2xl font-semibold">Medicines</h1>

      <form className="mt-4 flex flex-wrap gap-2" action="/medicines">
        <input
          name="q"
          defaultValue={params.q}
          placeholder="Search remedies, e.g. Arnica"
          className="min-w-56 flex-1 rounded border px-3 py-2"
        />
        <select name="potency" defaultValue={params.potency} className="rounded border px-3 py-2">
          <option value="">Any potency</option>
          {["6C", "30C", "200C", "1M", "Q"].map((p) => (
            <option key={p}>{p}</option>
          ))}
        </select>
        <select name="form" defaultValue={params.form} className="rounded border px-3 py-2">
          <option value="">Any form</option>
          {["dilution", "globules", "tablets", "mother tincture"].map((f) => (
            <option key={f}>{f}</option>
          ))}
        </select>
        <label className="flex items-center gap-1 text-sm">
          <input type="checkbox" name="in_stock" value="true" defaultChecked={params.in_stock === "true"} />
          In stock
        </label>
        <button className="rounded bg-emerald-700 px-4 py-2 text-white">Search</button>
      </form>

      <p className="mt-4 text-sm text-neutral-600">{page.total} result(s)</p>

      <ul className="mt-2 divide-y rounded border">
        {page.items.map((p) => (
          <li key={p.id}>
            <Link href={`/medicines/${p.id}`} className="flex items-center justify-between gap-4 p-4 hover:bg-neutral-50 dark:hover:bg-neutral-900">
              <div>
                <div className="font-medium">
                  {p.name} <span className="text-neutral-600">{p.potency}</span>
                </div>
                <div className="text-sm text-neutral-600">
                  {p.brand} · {p.form} · {p.pack_size}
                </div>
              </div>
              <div className="text-right">
                <div className="font-medium">{rupees(p.price_paise)}</div>
                <div className={p.in_stock ? "text-sm text-emerald-700" : "text-sm text-red-700"}>
                  {p.in_stock ? "In stock" : "Out of stock"}
                </div>
              </div>
            </Link>
          </li>
        ))}
      </ul>
      {page.items.length === 0 && <p className="mt-4">No medicines match your search.</p>}
    </main>
  );
}

export default function MedicinesPage({ searchParams }: { searchParams: SearchParams }) {
  return (
    <Suspense fallback={<main className="mx-auto max-w-4xl p-6">Loading medicines…</main>}>
      <Results searchParams={searchParams} />
    </Suspense>
  );
}
