import type { ApiErrorBody, FieldError } from "./types";

/** Error dari API (atau jaringan) dalam bentuk yang seragam. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details: FieldError[];
  readonly requestId?: string;

  constructor(opts: {
    status: number;
    code: string;
    message: string;
    details?: FieldError[];
    requestId?: string;
  }) {
    super(opts.message);
    this.name = "ApiError";
    this.status = opts.status;
    this.code = opts.code;
    this.details = opts.details ?? [];
    this.requestId = opts.requestId;
  }

  /** Pesan per field untuk dipetakan ke form (mis. react-hook-form setError). */
  fieldErrors(): Record<string, string> {
    return Object.fromEntries(this.details.map((d) => [d.field, d.message]));
  }
}

const FRIENDLY: Record<string, string> = {
  NETWORK_ERROR: "Tidak dapat terhubung ke server. Periksa koneksi internet lalu coba lagi.",
  BAD_REQUEST: "Permintaan tidak dapat diproses.",
  VALIDATION_ERROR: "Periksa kembali data yang diisi.",
  UNAUTHENTICATED: "Sesi berakhir. Silakan masuk kembali.",
  FORBIDDEN: "Anda tidak memiliki akses.",
  FORBIDDEN_ORIGIN: "Permintaan ditolak.",
  RETRY_NOT_ALLOWED: "Latihan ini hanya bisa dikerjakan sekali.",
  ATTEMPT_IN_PROGRESS: "Kamu masih punya latihan yang belum selesai. Lanjutkan latihan itu.",
  NOT_FOUND: "Data tidak ditemukan.",
  PAYLOAD_TOO_LARGE: "Ukuran data terlalu besar.",
  UNSUPPORTED_MEDIA_TYPE: "Format berkas tidak didukung.",
  RATE_LIMITED: "Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.",
  INTERNAL_ERROR: "Terjadi kesalahan pada server. Silakan coba lagi.",
  SERVICE_UNAVAILABLE: "Layanan sedang tidak tersedia. Silakan coba lagi nanti.",
};

const DEFAULT_MESSAGE = "Terjadi kesalahan pada server. Silakan coba lagi.";

/** Pesan ramah pengguna untuk kode error; fallback ke pesan dari server. */
export function friendlyMessage(code: string, fallback?: string): string {
  return FRIENDLY[code] ?? fallback ?? DEFAULT_MESSAGE;
}

/** Bangun ApiError dari respons HTTP yang tidak sukses. */
export async function errorFromResponse(res: Response): Promise<ApiError> {
  let body: Partial<ApiErrorBody> | undefined;
  try {
    body = (await res.json()) as Partial<ApiErrorBody>;
  } catch {
    body = undefined;
  }
  const err = body?.error;
  if (err && typeof err.code === "string") {
    return new ApiError({
      status: res.status,
      code: err.code,
      message: err.message || friendlyMessage(err.code),
      details: err.details,
      requestId: body?.request_id ?? res.headers.get("X-Request-ID") ?? undefined,
    });
  }
  const code = res.status >= 500 ? "INTERNAL_ERROR" : "BAD_REQUEST";
  return new ApiError({
    status: res.status,
    code,
    message: friendlyMessage(code),
    requestId: res.headers.get("X-Request-ID") ?? undefined,
  });
}
