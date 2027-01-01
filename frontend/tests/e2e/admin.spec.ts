// Butuh stack berjalan + data `manage seed dev`. Jalankan dengan --workers=1.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";

const noScrollX = (page: Page) =>
  page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth);

const box = (page: Page, name: string) => page.getByRole("textbox", { name, exact: true });

test.beforeEach(async ({ page }) => {
  const res = await page.request.post("/api/v1/auth/login", {
    data: { email: "admin@mathsmp.test", password: "AdminDev123!", portal: "admin" },
  });
  expect(res.status()).toBe(200);
});

test("persamaan panjang tidak melebarkan halaman", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const res = await page.goto("/dev/math");
  test.skip(res?.status() === 404, "/dev/math hanya ada di build development");
  await expect(page.locator(".katex-display")).toBeVisible();
  expect(await noScrollX(page)).toBe(true);
});

test("kelola bab dan subbab: buat, urutkan, terbitkan, arsip, pulihkan", async ({ page }) => {
  const title = `Uji Bab ${Date.now()}`;
  await page.goto("/admin/bab/baru?kelas=9");
  await box(page, "Judul").fill(title);
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page).toHaveURL(/\/admin\/bab\/[0-9a-f-]{36}$/);
  await expect(page.getByRole("heading", { name: "Subbab di bab ini" })).toBeVisible();
  await expect(page.getByText("Tidak ada subbab")).toBeVisible();
  await expect(page.getByRole("link", { name: "Tambah Subbab" })).toBeVisible();
  const chapterId = page.url().split("/").pop()!;

  for (const n of [1, 2, 3]) {
    const res = await page.request.post("/api/v1/admin/subchapters", {
      data: { chapter_id: chapterId, title: `Sub ${n}`, summary_md: "Ringkasan uji yang cukup panjang." },
    });
    expect(res.status()).toBe(201);
  }
  await page.reload();
  const row = page.getByRole("listitem").filter({ hasText: "Sub 3" });
  const up = page.getByRole("button", { name: "Naikkan Sub 3", exact: true });
  await up.click();
  await up.click();
  await page.getByRole("button", { name: "Simpan urutan" }).click();
  await expect(page.getByText("Urutan disimpan")).toBeVisible();
  await page.reload();
  await expect(page.getByRole("listitem").filter({ hasText: /Sub \d/ }).first()).toContainText("Sub 3");

  await page.getByRole("button", { name: "Simpan & terbitkan" }).click();
  const warning = page.getByText("Bab ini belum tampil ke siswa");
  await expect(warning).toBeVisible();
  await row.getByRole("button", { name: "Terbitkan" }).click();
  await expect(warning).toBeHidden();
  expect(await noScrollX(page)).toBe(true);

  await row.getByRole("button", { name: "Arsipkan" }).click();
  await page.getByRole("button", { name: "Ya, arsipkan" }).click();
  await expect(row).toHaveCount(0);
  await page.getByRole("combobox", { name: "Status subbab" }).selectOption("archived");
  await row.getByRole("button", { name: "Pulihkan" }).click();
  await expect(row).toHaveCount(0);

  expect((await page.request.delete(`/api/v1/admin/chapters/${chapterId}`)).status()).toBe(204);
});