import Link from "next/link";
import { Suspense } from "react";
import { notFound } from "next/navigation";
import { getMedicine, rupees, type Product } from "@/lib/medicines";

async function Detail({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  let p: Product;
  try {
    p = await getMedicine(id);
  } catch {
    notFound();
  }

  return (
    <main className="mx-auto max-w-2xl p-6">
      <Link href="/medicines" className="text-sm text-emerald-700">
        ← All medicines
      </Link>
      <h1 className="mt-2 text-2xl font-semibold">
        {p.name} {p.potency}
      </h1>
      {p.common_name && <p className="text-neutral-600">{p.common_name}</p>}
      <p className="mt-4">{p.description}</p>
      <dl className="mt-4 grid grid-cols-2 gap-2 text-sm">
        <dt className="text-neutral-600">Brand</dt>
        <dd>{p.brand}</dd>
        <dt className="text-neutral-600">Form</dt>
        <dd>{p.form}</dd>
        <dt className="text-neutral-600">Pack size</dt>
        <dd>{p.pack_size}</dd>
        <dt className="text-neutral-600">Price</dt>
        <dd className="font-medium">{rupees(p.price_paise)}</dd>
        <dt className="text-neutral-600">Availability</dt>
        <dd>{p.in_stock ? "In stock" : "Out of stock"}</dd>
      </dl>
      {p.requires_rx && <p className="mt-4 text-sm text-amber-700">A prescription is required for this item.</p>}
      <button disabled className="mt-6 rounded bg-neutral-300 px-4 py-2 text-neutral-600" title="Cart is not built yet">
        Add to cart (coming soon)
      </button>
    </main>
  );
}

export default function MedicinePage({ params }: { params: Promise<{ id: string }> }) {
  return (
    <Suspense fallback={<main className="mx-auto max-w-2xl p-6">Loading…</main>}>
      <Detail params={params} />
    </Suspense>
  );
}
