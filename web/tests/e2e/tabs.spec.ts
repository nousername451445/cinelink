import { test, expect, type Page } from "@playwright/test";

test("only the latest tab reconnects, and a real socket loss still recovers", async ({
  context,
  page: first,
}) => {
  const enter = async (page: Page) => {
    await page.goto("/");
    await page.locator("#name").fill("Alex");
    await page.locator("#join button").click();
    await expect(page.locator("#screen.watching")).toBeVisible();
  };
  const position = (page: Page) =>
    page.locator("#movie").evaluate((v: HTMLVideoElement) => v.currentTime);
  await enter(first);
  await first.locator("#call-btn").click();
  await expect(first.locator("#call")).toHaveClass(/joined/);
  await first.locator("#play").click();
  await expect
    .poll(() => position(first), { timeout: 15000 })
    .toBeGreaterThan(0.3);

  const current = await context.newPage();
  let connections = 0;
  current.on("websocket", () => connections++);
  await current.addInitScript(() => {
    // Close the actual socket once, without navigating or joining again.
    window.WebSocket = class extends WebSocket {
      constructor(url: string | URL, protocols?: string | string[]) {
        super(url, protocols);
        window.addEventListener("drop-socket", () => this.close(), {
          once: true,
        });
      }
    };
  });
  await enter(current);
  await expect(first.locator("#entry")).toBeVisible({ timeout: 10000 });
  await expect(first.locator("#welcome")).toContainText("another tab");
  await expect(first.locator("#call")).not.toHaveClass(/joined/);
  const start = await position(current);
  await expect
    .poll(() => position(current), { timeout: 15000 })
    .toBeGreaterThan(start + 2);
  expect(connections).toBe(1);

  const before = await position(current);
  await current.evaluate(() => window.dispatchEvent(new Event("drop-socket")));
  await expect.poll(() => connections).toBe(2);
  await expect
    .poll(() => position(current), { timeout: 15000 })
    .toBeGreaterThan(before + 2);
  await expect(first.locator("#entry")).toBeVisible();
  expect(connections).toBe(2);
});
