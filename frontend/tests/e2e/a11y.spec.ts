// Butuh stack berjalan + data `manage seed dev`. Jalankan dengan --workers=1.
import AxeBuilder from "@axe-core/playwright";
import type { Page } from "@playwright/test";

import { expect, test } from "./fixtures";
import { admin, answer, newStudent, seedSubchapter, start, submit } from "./practice.helpers";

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
  const sub = await seedSubchapter(staff, `Bab A11y ${Date.now()}`);

  for (const path of ["/", "/masuk", "/daftar"]) await check(page, path);
  await newStudent(page);
  await check(page, "/belajar");
  await check(page, "/belajar/kelas/9");
  await check(page, `/belajar/bab/${sub.chapterId}`);
  await check(page, `/belajar/subbab/${sub.id}`);
  await start(page, sub.id, 5);
  await check(page);
  await answer(page, 1);
  await submit(page);
  await check(page);
  await check(page, "/progres");
  await admin(staff);
  staff.on("console", (m) => {
    if (m.text().includes("Content Security Policy")) csp.push(m.text());
  });
  for (const path of ["/admin/soal/baru", `/admin/bab/${sub.chapterId}`, `/admin/subbab/${sub.id}`, "/admin/siswa/baru"]) {
    await check(staff, path);
  }
  expect(csp).toEqual([]);
});
