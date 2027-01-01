// Butuh stack berjalan + data `manage seed dev`.
import { expect, test } from "./fixtures";
import { newStudent } from "./practice.helpers";

test("panel admin pas di 360 px & 1280 px tanpa error konsol", async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
  await page.request.post("/api/v1/auth/login", {
    data: { email: "admin@mathsmp.test", password: "AdminDev123!", portal: "admin" },
  });
  const chapters = (await (await page.request.get("/api/v1/admin/chapters")).json()).data;
  const questions = (await (await page.request.get("/api/v1/admin/questions")).json()).data;

  for (const width of [360, 1280]) {
    await page.setViewportSize({ width, height: 800 });
    for (const path of [
      "/admin",
      "/admin/bab",
      "/admin/bab/baru",
      `/admin/bab/${chapters[0].id}`,
      "/admin/subbab/baru",
      `/admin/subbab/${questions[0].subchapter_id}`,
      "/admin/siswa/baru",
      "/admin/soal",
      "/admin/soal/baru",
      `/admin/soal/${questions[0].id}`,
    ]) {
      await page.goto(path);
      await page.waitForLoadState("networkidle");
      const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - window.innerWidth,
      );
      expect(overflow, `${path} @ ${width}px`).toBeLessThanOrEqual(0);
    }
  }
  expect(errors).toEqual([]);
});
test("halaman publik & siswa pas di 360 px dengan target sentuh 44 px", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  const check = async (path: string) => {
    await page.goto(path);
    await page.waitForLoadState("networkidle");
    const result = await page.evaluate(() => ({
      overflow: document.documentElement.scrollWidth - window.innerWidth,
      small: [...document.querySelectorAll<HTMLElement>("a[href], button, select, summary")]
        .filter((el) => !el.closest("p, .markdown, nextjs-portal"))
        .map((el) => ({ el, box: el.getBoundingClientRect() }))
        .filter(({ box }) => box.width > 1 && (box.height < 43.5 || box.width < 43.5))
        .map(({ el, box }) => `${el.textContent?.trim()} ${box.width}x${box.height}`),
    }));
    expect.soft(result, path).toEqual({ overflow: expect.any(Number), small: [] });
    expect.soft(result.overflow, path).toBeLessThanOrEqual(0);
  };
  for (const path of ["/", "/masuk", "/daftar", "/premium", "/privasi", "/admin/masuk"]) {
    await check(path);
  }
  await newStudent(page);
  const attemptless = ["/belajar", "/belajar/kelas/7", "/progres", "/akun"];
  for (const path of attemptless) await check(path);
  await page.goto("/belajar/kelas/7");
  const chapter = await page
    .getByRole("main")
    .getByRole("listitem")
    .getByRole("link")
    .first()
    .getAttribute("href");
  await check(chapter!);
  const subchapter = await page
    .getByRole("main")
    .getByRole("listitem")
    .getByRole("link")
    .first()
    .getAttribute("href");
  await check(subchapter!);
  await page.getByRole("button", { name: "Mulai Latihan" }).click();
  await page.waitForURL(/\/latihan\//);
  const attempt = new URL(page.url()).pathname;
  await check(attempt);
  await page.getByRole("button", { name: "Kumpulkan", exact: true }).click();
  await page.getByRole("button", { name: "Ya, kumpulkan" }).click();
  await page.waitForURL(/\/hasil$/);
  await check(`${attempt}/hasil`);
});

test("sidebar siswa di desktop, laci di HP", async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 });
  await newStudent(page);
  await page.goto("/belajar");
  const sidebar = page.getByRole("complementary", { name: "Sidebar siswa" });
  await expect(sidebar.getByRole("link", { name: "Belajar" })).toHaveAttribute("aria-current", "page");
  await sidebar.getByRole("link", { name: "Progres" }).click();
  await expect(page).toHaveURL(/\/progres$/);
  for (const name of ["Progres", "Akun"]) {
    await sidebar.getByRole("link", { name }).click();
    await expect(sidebar.getByRole("link", { name })).toHaveAttribute("aria-current", "page");
  }
  await page.goto("/belajar/kelas/7");
  await page.getByRole("link", { name: /Kembali ke daftar kelas/ }).click();
  await expect(page).toHaveURL(/\/belajar$/);

  await page.setViewportSize({ width: 360, height: 800 });
  await expect(sidebar).toBeHidden();
  const menu = page.getByRole("button", { name: "Menu" });
  await menu.click();
  await page.keyboard.press("Escape");
  await expect(menu).toHaveAttribute("aria-expanded", "false");
  await menu.click();
  await page.getByRole("link", { name: "Akun" }).click();
  await expect(page).toHaveURL(/\/akun$/);
  await expect(menu).toHaveAttribute("aria-expanded", "false");

  await page.setViewportSize({ width: 1280, height: 800 });
  await page.getByRole("button", { name: "Keluar", exact: true }).click();
  await expect(page).toHaveURL(/\/masuk$/);
});
