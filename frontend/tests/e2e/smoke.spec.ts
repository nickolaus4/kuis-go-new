import { expect, test } from "./fixtures";

test("halaman awal tampil dan stack terhubung", async ({ page }) => {
  await page.goto("/");
  await expect(
    page.getByRole("heading", { level: 1, name: "Latihan Matematika SMP" }),
  ).toBeVisible();

  const status = page.getByTestId("system-status");
  await expect(status).toBeVisible();
  await expect(status).toHaveAttribute("data-ready", "true");

  // Tidak ada scroll horizontal (mobile-first).
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth > window.innerWidth,
  );
  expect(overflow).toBe(false);
});

test("rewrite /api/v1 diteruskan ke Go API (404 JSON)", async ({ request }) => {
  const res = await request.get("/api/v1/tidak-ada");
  expect(res.status()).toBe(404);
  expect(res.headers()["x-request-id"]).toBeTruthy();
  const body = await res.json();
  expect(body.error.code).toBe("NOT_FOUND");
});

test("cek Origin tetap berfungsi lewat proxy Next.js", async ({ request, baseURL }) => {
  const ok = await request.post("/api/v1/tidak-ada", { headers: { Origin: baseURL! } });
  expect(ok.status()).toBe(404);

  const evil = await request.post("/api/v1/tidak-ada", {
    headers: { Origin: "https://evil.example" },
  });
  expect(evil.status()).toBe(403);
  expect((await evil.json()).error.code).toBe("FORBIDDEN_ORIGIN");
});
