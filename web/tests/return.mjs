import { chromium } from "@playwright/test";
import assert from "node:assert/strict";
const browser = await chromium.launch({
  executablePath: process.env.FILM2GETHER_BROWSER || undefined,
});
try {
  const [admin] = process.argv.slice(2);
  const page = await browser.newPage();
  page.setDefaultTimeout(60000);
  await page.goto(admin);
  await page.locator("#name").fill("Host");
  await page.locator("#join button").click();
  const video = page.locator("#movie");
  const prepare = async () => {
    await page.locator("#keep-copy").check();
    await page.locator("#prepare-btn").click();
    await page.waitForFunction(
      () => document.querySelector("#movie").readyState >= 3,
    );
  };
  const session = () =>
    page.evaluate(async () => await (await fetch("/api/session")).json());
  await prepare();
  const first = await session();
  await page.locator("#seek").evaluate((s) => {
    s.value = "13";
    s.dispatchEvent(new Event("change"));
  });
  await page.waitForFunction(
    () =>
      Math.abs(document.querySelector("#movie").currentTime - 13) < 0.12 &&
      !document.querySelector("#movie").seeking,
  );
  await page.waitForFunction(
    () =>
      document.querySelector("#connection").textContent.indexOf("buffer") ===
      -1,
  );
  const selected = await page.evaluate(
    async () =>
      (
        await fetch("/api/select", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ root: 0, path: "feature.mkv" }),
        })
      ).ok,
  );
  assert(selected);
  await page
    .locator("#prepare-btn")
    .waitFor({ state: "visible", timeout: 15000 });
  await prepare();
  const second = await session();
  assert.notEqual(first.generation, second.generation);
  assert.match(second.storage.note, /Verified saved copy/);
  assert.equal(second.storage.bookmark, 13);
  assert(second.delivery.ownerStarts);
  await page.locator("#resume").click();
  await page.waitForFunction(
    () => Math.abs(document.querySelector("#movie").currentTime - 13) < 0.12,
  );
  assert(await video.evaluate((v) => v.paused));
  await page.locator("#play").evaluate((b) => b.click());
  await page.waitForFunction(
    () => document.querySelector("#movie").currentTime > 14,
  );
  console.log("Resumed the validated copy paused at 13 s and played past 14 s");
} finally {
  await browser.close();
}
