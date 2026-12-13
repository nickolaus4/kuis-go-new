import { connection } from "next/server";

import { backendURL } from "@/lib/api/server";
import { describeReadiness, type Readiness } from "@/lib/status";

async function fetchReadiness(): Promise<Readiness | null> {
  try {
    const res = await fetch(`${backendURL()}/readyz`, {
      cache: "no-store",
      signal: AbortSignal.timeout(3000),
    });
    return (await res.json()) as Readiness;
  } catch {
    return null;
  }
}

/**
 * Panel status sistem (Server Component). Dibaca saat request, jadi harus dibungkus <Suspense>.
 * Dipakai di halaman awal selama tahap setup untuk memastikan seluruh stack terhubung.
 */
export async function SystemStatus() {
  await connection();
  const { ready, rows } = describeReadiness(await fetchReadiness());

  return (
    <section
      aria-labelledby="status-heading"
      className="rounded-2xl border border-slate-200 bg-white p-5 shadow-sm"
      data-testid="system-status"
      data-ready={ready}
    >
      <div className="flex items-center justify-between gap-3">
        <h2 id="status-heading" className="text-base font-semibold">
          Status sistem
        </h2>
        <span
          className={`rounded-full px-3 py-1 text-xs font-semibold ${
            ready ? "bg-success-50 text-success" : "bg-danger-50 text-danger"
          }`}
        >
          {ready ? "Siap" : "Belum siap"}
        </span>
      </div>
      <ul className="mt-4 space-y-2">
        {rows.map((row) => (
          <li key={row.key} className="flex items-center justify-between gap-3 text-sm">
            <span>{row.label}</span>
            <span className={row.ok ? "font-medium text-success" : "font-medium text-danger"}>
              {row.ok ? "✓ Terhubung" : "✗ Gagal"}
            </span>
          </li>
        ))}
      </ul>
      {!ready && (
        <p className="mt-4 text-xs text-slate-600">
          Pastikan <code>make infra-up</code> dan <code>make dev-backend</code> sudah berjalan, lalu
          muat ulang halaman ini.
        </p>
      )}
    </section>
  );
}

export function SystemStatusSkeleton() {
  return (
    <div
      className="h-40 animate-pulse rounded-2xl border border-slate-200 bg-white"
      aria-label="Memuat status sistem"
    />
  );
}
