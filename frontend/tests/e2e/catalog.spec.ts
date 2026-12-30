// Butuh stack berjalan + data `manage seed dev`.
import { expect, test } from "./fixtures";

test.beforeEach(async ({ page }) => {
  const res = await page.request.post("/api/v1/auth/login", {
    data: { email: "siswa8@mathsmp.test", password: "SiswaDev123" },
  });
  expect(res.status()).toBe(200);
});

test("pilih kelas lalu cari bab", async ({ page }) => {
  await page.goto("/belajar");
  const cards = page.getByRole("main").getByRole("listitem");
  await expect(cards).toHaveCount(3);
  await expect(cards.first()).toContainText("Kelas 8");
  await expect(cards.first()).toContainText("Kelasmu");

  await cards.filter({ hasText: "Kelas 7" }).getByRole("link").click();
  await expect(cards.first()).toContainText("Bilangan Bulat");
  await expect(cards.nth(1)).toContainText("Bentuk Aljabar");
  await expect(cards.first()).toContainText("Mudah 2 · Sedang 2 · HOTS 2");

  await page.getByRole("searchbox", { name: "Cari judul bab" }).fill("aljabar");
  await expect(cards).toHaveCount(1);
  await expect(cards.first()).toContainText("Bentuk Aljabar");

  // Hanya Bilangan Bulat yang punya video: gabungan dengan pencarian jadi kosong.
  await page.getByRole("checkbox", { name: "Punya video" }).check();
  await expect(page.getByText("Tidak ada bab yang cocok")).toBeVisible();
  await page.getByRole("searchbox", { name: "Cari judul bab" }).fill("");
  await expect(cards).toHaveCount(1);
  await expect(cards.first()).toContainText("Bilangan Bulat");
});

test("kelas tidak dikenal menampilkan 404", async ({ page }) => {
  await page.goto("/belajar/kelas/10");
  await expect(page.getByRole("heading", { name: "Halaman tidak ditemukan" })).toBeVisible();
});

test("360 px: satu kolom tanpa scroll horizontal", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/belajar/kelas/7");
  const cards = page.getByRole("main").getByRole("listitem");
  const first = await cards.first().boundingBox();
  const second = await cards.nth(1).boundingBox();
  expect(second!.y).toBeGreaterThanOrEqual(first!.y + first!.height);
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBe(
    true,
  );
});
