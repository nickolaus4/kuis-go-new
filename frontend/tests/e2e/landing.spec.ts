import { expect, test } from "./fixtures";

test("landing: tanpa scroll horizontal di 360 px dan CTA benar", async ({ page }) => {
  await page.setViewportSize({ width: 360, height: 800 });
  await page.goto("/");
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await expect(page.locator('a[href="/daftar"]').first()).toBeVisible();
  await expect(page.locator('a[href="/masuk"]').first()).toBeVisible();
});
