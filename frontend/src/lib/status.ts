/** Respons GET /readyz dari Go API. */
export type Readiness = {
  status: string;
  checks?: Record<string, string>;
};

export type StatusRow = {
  key: string;
  label: string;
  ok: boolean;
};

const LABELS: Record<string, string> = {
  backend: "Backend API (Go)",
  database: "Database (PostgreSQL)",
  storage: "Penyimpanan berkas (SeaweedFS)",
};

/**
 * Mengubah hasil /readyz menjadi baris status untuk ditampilkan.
 * `null` berarti backend tidak dapat dihubungi sama sekali.
 */
export function describeReadiness(data: Readiness | null): { ready: boolean; rows: StatusRow[] } {
  if (!data) {
    return { ready: false, rows: [{ key: "backend", label: LABELS.backend!, ok: false }] };
  }
  const rows: StatusRow[] = [{ key: "backend", label: LABELS.backend!, ok: true }];
  for (const [key, value] of Object.entries(data.checks ?? {}).sort(([a], [b]) =>
    a.localeCompare(b),
  )) {
    rows.push({ key, label: LABELS[key] ?? key, ok: value === "ok" });
  }
  return { ready: data.status === "ready" && rows.every((r) => r.ok), rows };
}
