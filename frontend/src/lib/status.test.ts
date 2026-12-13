import { describe, expect, it } from "vitest";

import { describeReadiness } from "./status";

describe("describeReadiness", () => {
  it("backend tidak terjangkau", () => {
    const r = describeReadiness(null);
    expect(r.ready).toBe(false);
    expect(r.rows).toEqual([{ key: "backend", label: "Backend API (Go)", ok: false }]);
  });

  it("semua dependensi siap", () => {
    const r = describeReadiness({ status: "ready", checks: { storage: "ok", database: "ok" } });
    expect(r.ready).toBe(true);
    expect(r.rows.map((x) => x.key)).toEqual(["backend", "database", "storage"]);
  });

  it("storage mati membuat status tidak siap", () => {
    const r = describeReadiness({
      status: "not_ready",
      checks: { database: "ok", storage: "error" },
    });
    expect(r.ready).toBe(false);
    expect(r.rows.find((x) => x.key === "storage")?.ok).toBe(false);
    expect(r.rows.find((x) => x.key === "database")?.ok).toBe(true);
  });
});
