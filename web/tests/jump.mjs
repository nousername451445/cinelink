import { chromium } from "@playwright/test";
import assert from "node:assert/strict";
const browser = await chromium.launch({
  executablePath: process.env.FILM2GETHER_BROWSER || undefined,
});
const [admin, remote] = process.argv.slice(2);
const host = await browser.newPage(),
  guest = await browser.newPage();
const pages = [host, guest];
const session = () =>
  host.evaluate(() => fetch("/api/session").then((r) => r.json()));
const read = (p) =>
  p.evaluate(() => {
    const v = document.querySelector("#movie");
    return {
      t: v.currentTime + Number(v.dataset.offset || 0),
      id: v.dataset.window,
      paused: v.paused,
      ready: v.readyState,
      notice: document.querySelector("#notice").textContent,
    };
  });
async function jump(p, t) {
  await p.locator("#seek").evaluate((el, x) => {
    el.value = String(x);
    el.dispatchEvent(new Event("change"));
  }, t);
}
async function sample(at, alternate) {
  await Promise.all(
    pages.map((p) =>
      p.waitForFunction(
        ({ at, alternate }) => {
          const v = document.querySelector("#movie");
          const t = v.currentTime + Number(v.dataset.offset || 0);
          return (
            !v.paused &&
            v.readyState >= 3 &&
            t >= at &&
            !!Number(v.dataset.window) === alternate
          );
        },
        { at, alternate },
        { timeout: 65000 },
      ),
    ),
  );
  const [a, b] = await Promise.all(pages.map(read));
  console.log("movie positions", a.t, b.t, "window", a.id);
  assert.equal(a.id, b.id);
  assert(Math.abs(a.t - b.t) < 0.3);
  assert(a.t < at + 5);
}
try {
  for (const [page, url, name] of [
    [host, admin, "Host"],
    [guest, remote + "/#t=" + process.env.TRIAL_KEY, "Guest"],
  ]) {
    await page.goto(url);
    await page.locator("#name").fill(name);
    await page.locator("#join button").click();
    await page.locator("#entry").waitFor({ state: "hidden" });
  }
  await host.locator("#trial").check();
  await host.locator("#priority").check();
  await host.locator("#prepare-btn").click();
  await Promise.all(
    pages.map((p) =>
      p.waitForFunction(
        () => document.querySelector("#movie").readyState >= 3,
        null,
        { timeout: 155000 },
      ),
    ),
  );
  await guest.locator("#audio").evaluate((el) => {
    el.value = "1";
    el.dispatchEvent(new Event("change"));
  });
  await guest.locator("#subs").evaluate((el) => {
    el.value = "0";
    el.dispatchEvent(new Event("change"));
  });
  await host.locator("#play").evaluate((b) => b.click());
  await sample(1, false);
  const before = await session();
  assert(before.delivery.priority && before.delivery.preparedUntil < 300);
  const now = performance.now();
  await jump(guest, 302);
  await host
    .getByRole("button", { name: "Cancel jump" })
    .first()
    .waitFor({ state: "attached" });
  await jump(host, 343);
  await sample(344, true);
  const after = await session();
  console.log(
    "seek elapsed ms",
    Math.round(performance.now() - now),
    after.delivery,
  );
  assert(after.delivery.preparedUntil < 343);
  assert.equal(await guest.locator("#audio").inputValue(), "1");
  assert.equal(await guest.locator("#subs").inputValue(), "0");
  const path =
    remote + "/hls/" + after.generation + "-" + after.delivery.window.ID + "/";
  assert.equal((await fetch(path + "master.m3u8")).status, 401);
  for (const file of ["source.m3u8", "check.m3u8", "video-9999.m4s", "owner"]) {
    assert.equal((await guest.request.get(path + file)).status(), 404);
  }
  assert.equal(
    (
      await guest.request.get(path + "video-0.m4s", {
        headers: { Range: "bytes=0-7" },
      })
    ).status(),
    206,
  );
  // Cancel a replacement while the older section is playing.
  await jump(guest, 265);
  await host.waitForFunction(
    () =>
      document.querySelector("#play").getAttribute("aria-label") ===
      "Cancel jump",
  );
  await host.locator("#play").evaluate((b) => b.click());
  await guest.waitForFunction(
    () =>
      document.querySelector("#play").getAttribute("aria-label") ===
      "Play movie",
  );
  assert.equal((await session()).delivery.pending, 0);
  const paused = await read(guest);
  assert(paused.paused && paused.t >= 343 && paused.t < 365);
  await jump(host, 12);
  await host.waitForFunction(() => {
    const v = document.querySelector("#movie");
    return (
      v.dataset.window === "0" &&
      v.paused &&
      Math.abs(v.currentTime - 12) < 0.15
    );
  });
  await host.locator("#play").evaluate((b) => b.click());
  await sample(13, false);
  assert.equal((await guest.request.get(path + "master.m3u8")).status(), 404);
} catch (e) {
  console.log((await session()).delivery, await Promise.all(pages.map(read)));
  throw e;
} finally {
  await browser.close();
}
