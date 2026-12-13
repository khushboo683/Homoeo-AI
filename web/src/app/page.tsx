import Link from "next/link";

export default function Home() {
  return (
    <main className="mx-auto max-w-3xl p-6">
      <h1 className="text-3xl font-semibold">Homoeo AI</h1>
      <p className="mt-2 text-neutral-600">
        Upload a prescription or describe your symptoms. We&apos;ll help you build your order.
      </p>
      <div className="mt-6 flex gap-3">
        <Link className="rounded bg-emerald-700 px-4 py-2 text-white" href="/prescriptions/upload">
          Upload prescription
        </Link>
        <Link className="rounded border px-4 py-2" href="/symptoms">
          Describe symptoms
        </Link>
      </div>
    </main>
  );
}
