import { ApiError, errorFromResponse, friendlyMessage } from "./errors";
import type { DataEnvelope, Paginated } from "./types";

export type ApiFetchOptions = {
  method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  /** Objek akan di-JSON-kan; FormData dikirim apa adanya (untuk upload). */
  body?: unknown;
  signal?: AbortSignal;
  headers?: Record<string, string>;
};

/**
 * Memanggil API dari browser secara same-origin: `/api/v1${path}`.
 * Mengembalikan isi `data` dari envelope, atau melempar ApiError.
 */
export async function apiFetch<T>(path: string, opts: ApiFetchOptions = {}): Promise<T> {
  const res = await request(path, opts);
  if (res.status === 204) return undefined as T;
  const json = (await res.json()) as DataEnvelope<T>;
  return json.data;
}

/** Seperti apiFetch untuk daftar berhalaman: mengembalikan data beserta meta. */
export async function apiFetchPage<T>(path: string): Promise<Paginated<T>> {
  return (await (await request(path, {})).json()) as Paginated<T>;
}

async function request(path: string, opts: ApiFetchOptions): Promise<Response> {
  const { method = "GET", body, signal, headers = {} } = opts;
  const init: RequestInit = {
    method,
    signal,
    credentials: "same-origin",
    headers: { Accept: "application/json", ...headers },
  };
  if (body instanceof FormData) {
    init.body = body;
  } else if (body !== undefined) {
    init.body = JSON.stringify(body);
    (init.headers as Record<string, string>)["Content-Type"] = "application/json";
  }

  let res: Response;
  try {
    res = await fetch(`/api/v1${path}`, init);
  } catch (cause) {
    if (cause instanceof DOMException && cause.name === "AbortError") throw cause;
    throw new ApiError({
      status: 0,
      code: "NETWORK_ERROR",
      message: friendlyMessage("NETWORK_ERROR"),
    });
  }

  if (!res.ok) {
    const err = await errorFromResponse(res);
    // Sesi dicabut saat halaman terbuka → ke halaman login, kembali ke sini setelahnya.
    if (err.code === "UNAUTHENTICATED" && !path.startsWith("/auth/")) {
      const { pathname, search } = window.location;
      const login = pathname.startsWith("/admin") ? "/admin/masuk" : "/masuk";
      window.location.assign(`${login}?next=${encodeURIComponent(pathname + search)}`);
    }
    throw err;
  }
  return res;
}
