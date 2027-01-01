// Butuh stack berjalan + data `manage seed dev`.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";

async function login(page: Page, email: string, password: string, portal?: string) {
  const res = await page.request.post("/api/v1/auth/login", {
    data: { email, password, portal },
  });
  expect(res.status()).toBe(200);
}
const student = (page: Page) => login(page, "siswa7@mathsmp.test", "SiswaDev123");
const admin = (page: Page) => login(page, "admin@mathsmp.test", "AdminDev123!", "admin");

async function openChapter(page: Page, title: string) {
  await page.goto("/belajar/kelas/7");
  await page.getByRole("link").filter({ hasText: new RegExp(title) }).click(); // peka huruf besar/kecil
  await expect(page.getByRole("heading", { level: 1, name: title })).toBeVisible();
}

test("ringkasan, video, dan navigasi bab", async ({ page }) => {
  await student(page);
  await openChapter(page, "Bilangan Bulat");
  const main = page.getByRole("main");
  await expect(main.locator(".katex").first()).toBeVisible();
  await expect(main.locator("iframe")).toHaveCount(0);
  await main.getByRole("button", { name: /Putar video/ }).click();
  await expect(main.locator("iframe")).toHaveAttribute("src", /youtube-nocookie\.com\/embed\//);

  await main.getByRole("link", { name: "Bentuk Aljabar →" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bentuk Aljabar" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Video Singkat" })).toHaveCount(0);
  await page.getByRole("link", { name: "← Bilangan Bulat" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bilangan Bulat" })).toBeVisible();
});

test("bab draf menampilkan 404", async ({ page }) => {
  await admin(page);
  const res = await page.request.get("/api/v1/admin/chapters?grade_id=7");
  const { data } = (await res.json()) as { data: { id: string; title: string }[] };
  const draft = data.find((c) => c.title === "Himpunan");
  expect(draft).toBeDefined();

  await student(page);
  await page.goto(`/belajar/bab/${draft!.id}`);
  await expect(page.getByRole("heading", { name: "Halaman tidak ditemukan" })).toBeVisible();
});

test("360 px: persamaan panjang di-scroll di dalam kontainernya", async ({ page }) => {
  await admin(page);
  const long = Array.from({ length: 30 }, (_, i) => `x_{${i}}^2`).join("+");
  const created = await page.request.post("/api/v1/admin/chapters", {
    data: { grade_id: 9, title: `Uji Rumus ${Date.now()}`, summary_md: `Rumus:\n\n$$${long}=0$$` },
  });
  expect(created.status()).toBe(201);
  const { id } = ((await created.json()) as { data: { id: string } }).data;
  try {
    const published = await page.request.patch(`/api/v1/admin/chapters/${id}/publish`, {
      data: { is_published: true },
    });
    expect(published.status()).toBe(200);

    await student(page);
    await page.setViewportSize({ width: 360, height: 800 });
    await page.goto(`/belajar/bab/${id}`);
    const equation = page.locator(".katex-display");
    await expect(equation).toBeVisible();
    expect(await equation.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(true);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBe(true);
  } finally {
    await admin(page);
    await page.request.delete(`/api/v1/admin/chapters/${id}`);
  }
});
