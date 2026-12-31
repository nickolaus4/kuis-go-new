// Butuh stack berjalan + data `manage seed dev`. Jalankan dengan --workers=1.
import AxeBuilder from "@axe-core/playwright";
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";
import { admin, answer, newStudent, seedChapter, start, submit } from "./practice.helpers";

async function check(page: Page, path?: string) {
  if (path) await page.goto(path);
  await expect(page.locator("h1").first()).toBeVisible();
  const { violations } = await new AxeBuilder({ page }).analyze();
  const bad = violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
  expect.soft(bad, page.url()).toEqual([]);
}

test("halaman utama: axe bersih dan tanpa pelanggaran CSP", async ({ page, browser }) => {
  test.setTimeout(120_000);
  const csp: string[] = [];
  page.on("console", (m) => {
    if (m.text().includes("Content Security Policy")) csp.push(m.text());
  });
  const staff = await (await browser.newContext()).newPage();
  const chapterId = await seedChapter(staff, `Bab A11y ${Date.now()}`);

  for (const path of ["/", "/masuk", "/daftar"]) await check(page, path);
  await newStudent(page);
  await check(page, "/belajar/kelas/9");
  await check(page, `/belajar/bab/${chapterId}`);
  await start(page, chapterId, 5);
  await check(page);
  await answer(page, 1);
  await submit(page);
  await check(page);
  await check(page, "/progres");
  await admin(staff);
  await check(staff, "/admin/soal/baru");
  expect(csp).toEqual([]);
});
