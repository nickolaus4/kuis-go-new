import { afterEach, describe, expect, it, vi } from "vitest";

import { apiFetch } from "./client";
import { ApiError } from "./errors";

function jsonResponse(status: number, body: unknown, headers: Record<string, string> = {}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/json", ...headers },
  });
}

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("apiFetch", () => {
  it("mengembalikan isi data dari envelope", async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(200, { data: { x: 1 } }));
    vi.stubGlobal("fetch", fetchMock);

    await expect(apiFetch<{ x: number }>("/contoh")).resolves.toEqual({ x: 1 });
    expect(fetchMock).toHaveBeenCalledWith(
      "/api/v1/contoh",
      expect.objectContaining({ method: "GET", credentials: "same-origin" }),
    );
  });

  it("mengirim body JSON dengan Content-Type", async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(201, { data: { ok: true } }));
    vi.stubGlobal("fetch", fetchMock);

    await apiFetch("/auth/register", { method: "POST", body: { name: "Budi" } });
    const init = fetchMock.mock.calls[0]?.[1] as RequestInit;
    expect(init.body).toBe('{"name":"Budi"}');
    expect((init.headers as Record<string, string>)["Content-Type"]).toBe("application/json");
  });

  it("melempar ApiError dengan code, status, details dan request id", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn().mockResolvedValue(
        jsonResponse(422, {
          error: {
            code: "VALIDATION_ERROR",
            message: "Data yang dikirim tidak valid.",
            details: [{ field: "email", message: "format email tidak valid" }],
          },
          request_id: "req-123",
        }),
      ),
    );

    const err = await apiFetch("/x").catch((e: unknown) => e);
    expect(err).toBeInstanceOf(ApiError);
    const apiErr = err as ApiError;
    expect(apiErr.status).toBe(422);
    expect(apiErr.code).toBe("VALIDATION_ERROR");
    expect(apiErr.requestId).toBe("req-123");
    expect(apiErr.fieldErrors()).toEqual({ email: "format email tidak valid" });
  });

  it("404 dari backend menjadi ApiError NOT_FOUND", async () => {
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValue(
          jsonResponse(404, { error: { code: "NOT_FOUND", message: "Data tidak ditemukan." } }),
        ),
    );
    await expect(apiFetch("/tidak-ada")).rejects.toMatchObject({ code: "NOT_FOUND", status: 404 });
  });

  it("respons non-JSON (mis. 502 dari proxy) tetap menjadi ApiError", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response("Bad Gateway", { status: 502 })));
    await expect(apiFetch("/x")).rejects.toMatchObject({ code: "INTERNAL_ERROR", status: 502 });
  });

  it("gagal jaringan menjadi NETWORK_ERROR", async () => {
    vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));
    await expect(apiFetch("/x")).rejects.toMatchObject({ code: "NETWORK_ERROR", status: 0 });
  });

  it("204 mengembalikan undefined", async () => {
    vi.stubGlobal("fetch", vi.fn().mockResolvedValue(new Response(null, { status: 204 })));
    await expect(apiFetch("/auth/logout", { method: "POST" })).resolves.toBeUndefined();
  });
});
