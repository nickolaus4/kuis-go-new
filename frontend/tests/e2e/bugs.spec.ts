// Regresi docs/BUGS.md. Butuh stack berjalan + data `manage seed dev`.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";

async function login(page: Page, email: string, password: string, portal?: string) {
  const res = await page.request.post("/api/v1/auth/login", {
    data: { email, password, portal },
    headers: { Origin: new URL(test.info().project.use.baseURL!).origin },
  });
  expect(res.status()).toBe(200);
}

test("BUG-001: cari soal admin menyaring daftar saat mengetik", async ({ page }) => {
  await login(page, "admin@mathsmp.test", "AdminDev123!", "admin");
  await page.goto("/admin/soal");
  const rows = page.locator("tbody tr");
  await expect(rows.first()).toBeVisible();
  const search = page.getByRole("textbox", { name: "Cari soal" });

  await search.pressSequentially("zzz-tidak-ada");
  await expect(page.getByText("Tidak ada soal")).toBeVisible();
  await expect(page).toHaveURL(/q=zzz-tidak-ada/);

  await search.fill("");
  await expect(rows.first()).toBeVisible();
  await expect(page).not.toHaveURL(/q=/);
});

test("BUG-002: video berhenti saat pindah bab", async ({ page }) => {
  await login(page, "siswa7@mathsmp.test", "SiswaDev123");
  await page.goto("/belajar/kelas/7");
  await page.getByRole("link").filter({ hasText: "Bilangan dan Aljabar" }).click();
  await page.getByRole("main").getByRole("link", { name: /1\.1 Bilangan Bulat/ }).click();
  await page.getByRole("button", { name: /Putar video/ }).click();
  await expect(page.locator("iframe")).toHaveCount(1);

  // Navigasi klien: halaman lama disembunyikan (bukan di-unmount), iframe harus tetap hilang.
  await page.getByRole("link", { name: "Bentuk Aljabar →" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Bentuk Aljabar" })).toBeVisible();
  await expect(page.locator("iframe")).toHaveCount(0);

  await page.goBack();
  await expect(page.getByRole("button", { name: /Putar video/ })).toBeVisible();
  await expect(page.locator("iframe")).toHaveCount(0);
});
