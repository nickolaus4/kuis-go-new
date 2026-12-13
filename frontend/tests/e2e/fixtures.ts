import { test as base, expect } from "@playwright/test";

const YOUTUBE_HOSTS = /https:\/\/(i\.ytimg\.com|(www\.)?youtube-nocookie\.com)\//;

/**
 * Fixture dasar untuk semua test E2E.
 *
 * `page` dibungkus agar request ke YouTube (thumbnail & embed) dialihkan ke placeholder
 * lokal, sehingga test tidak bergantung pada internet dan tidak flaky. Test yang hanya
 * memakai `request` (API) tidak meluncurkan browser sama sekali.
 */
export const test = base.extend({
  page: async ({ page }, use) => {
    await page.route(YOUTUBE_HOSTS, (route) => {
      const isImage = route.request().resourceType() === "image";
      return route.fulfill({
        status: 200,
        contentType: isImage ? "image/svg+xml" : "text/html",
        body: isImage
          ? '<svg xmlns="http://www.w3.org/2000/svg" width="480" height="360"><rect width="100%" height="100%" fill="#cbd5e1"/></svg>'
          : "<!doctype html><title>video placeholder</title><p>video placeholder</p>",
      });
    });
    await use(page);
  },
});

export { expect };
