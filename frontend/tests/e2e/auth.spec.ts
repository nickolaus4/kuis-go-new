// T-105 & T-106. Butuh stack berjalan + data `manage seed dev`.
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";

const password = "SiswaDev123";

async function login(page: Page, email: string, pass = password) {
  await page.getByLabel("Email", { exact: true }).fill(email);
  await page.getByLabel("Kata sandi", { exact: true }).fill(pass);
  await page.getByRole("button", { name: "Masuk", exact: true }).click();
}

async function fillRegister(page: Page, email: string) {
  await page.goto("/daftar");
  await page.getByLabel("Nama lengkap").fill("Siswa Uji");
  await page.getByLabel("Email", { exact: true }).fill(email);
  await page.getByText("Kelas 8", { exact: true }).click();
  await page.getByLabel("Kata sandi", { exact: true }).fill(password);
  await page.getByLabel("Ulangi kata sandi", { exact: true }).fill(password);
  await page.getByRole("checkbox").check();
}

test("daftar, masuk, dan error form (360 px)", async ({ page, context }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const email = `uji${Date.now()}${Math.floor(Math.random() * 1000)}@contoh.id`;
  let posts = 0;
  page.on("request", (r) => {
    if (r.url().endsWith("/auth/register")) posts++;
  });
  await fillRegister(page, email);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await page.getByRole("button", { name: "Buat akun" }).dblclick();
  await expect(page).toHaveURL(/\/belajar$/);
  await expect(page.getByRole("main")).toContainText("Halo, Siswa");
  expect(posts).toBe(1);

  await context.clearCookies();
  await fillRegister(page, email);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await page.getByRole("button", { name: "Buat akun" }).click();
  await expect(page.getByText("Email sudah terdaftar.")).toBeVisible();

  await page.goto("/masuk");
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await login(page, email, "salahsekali");
  await expect(page.getByText("Email atau kata sandi salah.")).toBeVisible();
  await expect(page).toHaveURL(/\/masuk/);
  await login(page, email);
  await expect(page).toHaveURL(/\/belajar$/);
});

test("guard tamu, siswa, dan next", async ({ page, context, baseURL }) => {
  await page.goto("/admin/bab");
  await expect(page).toHaveURL(/\/admin\/masuk\?next=%2Fadmin%2Fbab/);

  await page.goto("/belajar");
  await expect(page).toHaveURL(/\/masuk\?next=%2Fbelajar/);
  await login(page, "siswa8@mathsmp.test");
  await expect(page).toHaveURL(/\/belajar$/);

  const html = await (await page.request.get("/admin")).text();
  expect(html).not.toContain("Panel admin");
  await page.goto("/admin");
  await expect(page).toHaveURL(/\/belajar$/);
  await page.goto("/masuk");
  await expect(page).toHaveURL(/\/belajar$/);

  await context.clearCookies();
  await context.addCookies([{ name: "msmp_session", value: "acak", url: baseURL! }]);
  await page.goto("/belajar");
  await expect(page).toHaveURL(/\/masuk/);

  await context.clearCookies();
  await page.goto("/masuk?next=//evil.com");
  await login(page, "siswa8@mathsmp.test");
  await expect(page).toHaveURL(/localhost:3000\/belajar$/);
});

test("portal admin, logout, Back, dan sesi dicabut", async ({ page }) => {
  await page.goto("/admin/masuk");
  await login(page, "siswa8@mathsmp.test");
  await expect(page.getByText("Akun ini bukan akun admin.")).toBeVisible();
  await expect(page).toHaveURL(/\/admin\/masuk/);

  await login(page, "admin@mathsmp.test", "AdminDev123!");
  await expect(page).toHaveURL(/\/admin$/);
  await expect(page.getByTestId("user-menu")).toContainText("Admin Dev");
  await page.getByRole("button", { name: "Keluar" }).click();
  await expect(page).toHaveURL(/\/admin\/masuk/);
  await page.goBack();
  await expect(page).toHaveURL(/\/admin\/masuk/);

  await login(page, "admin@mathsmp.test", "AdminDev123!");
  await expect(page).toHaveURL(/\/admin$/);
  await page.goto("/admin/bab");
  await page.waitForLoadState("networkidle");
  // Cabut sesi di server; aksi berikutnya yang memanggil API harus ke login.
  await page.request.post("/api/v1/auth/logout");
  await page.getByRole("button", { name: "Kelas 8" }).click();
  await expect(page).toHaveURL(/\/admin\/masuk\?next=/);
});
