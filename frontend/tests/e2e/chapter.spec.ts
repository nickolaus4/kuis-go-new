// Butuh stack berjalan + data `manage seed dev`.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";
import { data, seedSubchapter } from "./practice.helpers";

async function login(page: Page, email: string, password: string, portal?: string) {
  const res = await page.request.post("/api/v1/auth/login", {
    data: { email, password, portal },
  });
  expect(res.status()).toBe(200);
}
const student = (page: Page) => login(page, "siswa7@mathsmp.test", "SiswaDev123");
const admin = (page: Page) => login(page, "admin@mathsmp.test", "AdminDev123!", "admin");

test("bab, subbab, video, dan navigasi", async ({ page }) => {
  await student(page);
  await page.goto("/belajar/kelas/7");
  await page.getByRole("link").filter({ hasText: "Bilangan dan Aljabar" }).click();
  const main = page.getByRole("main");
  await expect(main.getByRole("listitem")).toHaveCount(2);
  await main.getByRole("link", { name: /1\.1 Bilangan Bulat/ }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bilangan Bulat" })).toBeVisible();
  await expect(main.getByText("Subbab 1 dari 2")).toBeVisible();
  await expect(main.locator(".katex").first()).toBeVisible();
  await main.getByRole("button", { name: /Putar video/ }).click();
  await expect(main.locator("iframe")).toHaveAttribute("src", /youtube-nocookie\.com\/embed\//);

  await main.getByRole("link", { name: "Bentuk Aljabar →" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bentuk Aljabar" })).toBeVisible();
  await expect(page.getByRole("link", { name: "← Bilangan Bulat" })).toBeVisible();
  await page.getByRole("link", { name: "Selesai bab ✓" }).click();
  await expect(page).toHaveURL(/\/belajar\/kelas\/7$/);
});

test("tautan lama dialihkan, subbab draf 404", async ({ page }) => {
  await admin(page);
  const res = await page.request.get("/api/v1/admin/subchapters?grade_id=7");
  const { data } = (await res.json()) as { data: { id: string; title: string }[] };
  const id = (title: string) => data.find((s) => s.title === title)!.id;

  await student(page);
  await page.goto(`/belajar/bab/${id("Bilangan Bulat")}`);
  await expect(page).toHaveURL(new RegExp(`/belajar/subbab/${id("Bilangan Bulat")}$`));
  await page.goto(`/belajar/subbab/${id("Himpunan")}`);
  await expect(page.getByRole("heading", { name: "Halaman tidak ditemukan" })).toBeVisible();
});
test("360 px: persamaan panjang di-scroll di dalam kontainernya", async ({ page }) => {
  await admin(page);
  const long = Array.from({ length: 30 }, (_, i) => `x_{${i}}^2`).join("+");
  const { chapterId, id } = await seedSubchapter(page, `Uji Rumus ${Date.now()}`);
  try {
    const { title, chapter } = await data<{ title: string; chapter: { id: string } }>(
      await page.request.get(`/api/v1/subchapters/${id}`),
    );
    const updated = await page.request.put(`/api/v1/admin/subchapters/${id}`, {
      data: { chapter_id: chapter.id, title, summary_md: `Rumus yang panjang:\n\n$$${long}=0$$` },
    });
    expect(updated.status()).toBe(200);
    await student(page);
    await page.setViewportSize({ width: 360, height: 800 });
    await page.goto(`/belajar/subbab/${id}`);
    const equation = page.locator(".katex-display");
    await expect(equation).toBeVisible();
    expect(await equation.evaluate((el) => el.scrollWidth > el.clientWidth)).toBe(true);
    expect(
      await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth),
    ).toBe(true);
  } finally {
    await admin(page);
    await page.request.delete(`/api/v1/admin/chapters/${chapterId}`);
  }
});
