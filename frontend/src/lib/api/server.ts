import "server-only";

import { cookies } from "next/headers";

import { errorFromResponse } from "./errors";
import type { DataEnvelope } from "./types";

/** URL internal Go API, dipakai dari sisi server Next.js. */
export function backendURL(): string {
  return (process.env.BACKEND_INTERNAL_URL ?? "http://127.0.0.1:8080").replace(/\/+$/, "");
}

/**
 * Memanggil API dari Server Component / Route Handler dengan meneruskan cookie pengguna.
 *
 * Karena membaca cookies(), komponen pemanggil harus berada di dalam <Suspense>
 * (aturan Cache Components di Next.js 16).
 */
export async function serverFetch<T>(path: string, init: RequestInit = {}): Promise<T> {
  const cookieHeader = (await cookies())
    .getAll()
    .map((c) => `${c.name}=${encodeURIComponent(c.value)}`)
    .join("; ");

  const res = await fetch(`${backendURL()}/api/v1${path}`, {
    ...init,
    cache: "no-store",
    headers: {
      Accept: "application/json",
      ...(cookieHeader ? { Cookie: cookieHeader } : {}),
      ...init.headers,
    },
  });
  if (!res.ok) throw await errorFromResponse(res);
  if (res.status === 204) return undefined as T;
  const json = (await res.json()) as DataEnvelope<T>;
  return json.data;
}
