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

test("kelola bab: buat, terbitkan, urutkan, arsip, pulihkan", async ({ page }) => {
  const title = `Uji Bab ${Date.now()}`;
  const row = page.getByRole("listitem").filter({ hasText: title });
  // Dua bab pembantu agar bab uji bisa naik dua kali.
  for (const n of [1, 2]) {
    await page.request.post("/api/v1/admin/chapters", {
      data: { grade_id: 9, title: `Pembantu ${n} ${Date.now()}`, summary_md: "" },
    });
  }

  await page.goto("/admin/bab/baru?kelas=9");
  await page.getByLabel("Judul").fill(title);
  const video = page.getByLabel("Link atau ID video YouTube").filter({ visible: true });
  await video.fill("https://vimeo.com/1");
  await expect(page.getByText("Link atau ID video YouTube tidak valid")).toBeVisible();
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page).toHaveURL(/\/admin\/bab\/baru/);
  await video.fill("https://youtu.be/dQw4w9WgXcQ");
  await expect(page.getByText("ID terdeteksi: dQw4w9WgXcQ")).toBeVisible();
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await expect(page).toHaveURL(/kelas=9/);
  await expect(row).toContainText("Draf");
  await expect(page.getByRole("listitem").last()).toContainText(title);

  // Ringkasan pendek tidak bisa terbit.
  await row.getByRole("button", { name: "Terbitkan" }).click();
  await expect(page.getByRole("alert").filter({ hasText: "Syarat terbit" })).toBeVisible();

  await row.getByRole("link", { name: "Edit" }).click();
  await expect(video).toHaveValue("dQw4w9WgXcQ");
  await box(page, "Ringkasan konsep").fill("Ringkasan uji yang cukup panjang.");
  await page.getByRole("button", { name: "Simpan draf" }).click();
  await row.getByRole("button", { name: "Terbitkan" }).click();
  await expect(row.getByText("Terbit", { exact: true })).toBeVisible();
  await row.getByRole("button", { name: "Batalkan terbit" }).click();
  await expect(row.getByText("Draf", { exact: true })).toBeVisible();

  const position = async () =>
    (await page.getByRole("listitem").allInnerTexts()).findIndex((t) => t.includes(title));
  const before = await position();
  const up = page.getByRole("button", { name: `Naikkan ${title}`, exact: true });
  await up.click();
  await up.click();
  await page.getByRole("button", { name: "Simpan urutan" }).click();
  await expect(page.getByText("Urutan disimpan")).toBeVisible();
  await page.reload();
  await expect(row.first()).toBeVisible();
  expect(await position()).toBe(before - 2);
  expect(await noScrollX(page)).toBe(true);

  const own = row;
  await own.getByRole("button", { name: "Arsipkan" }).click();
  await page.getByRole("button", { name: "Ya, arsipkan" }).click();
  await expect(own).toHaveCount(0);
  await page.getByRole("combobox", { name: "Status" }).selectOption("archived");
  await own.getByRole("button", { name: "Pulihkan" }).click();
  await expect(own).toHaveCount(0);
});
