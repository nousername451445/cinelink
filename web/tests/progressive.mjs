import { chromium } from "@playwright/test";
import assert from "node:assert/strict";
const browser = await chromium.launch({
  executablePath: process.env.FILM2GETHER_BROWSER || undefined,
});
try {
  const [admin, remote] = process.argv.slice(2);
  const host = await browser.newPage(),
    guest = await browser.newPage();
  async function join(page, url, name) {
    await page.goto(url);
    await page.locator("#name").fill(name);
    await page.locator("#join button").click();
    await page.locator("#entry").waitFor({ state: "hidden" });
  }
  await join(host, admin, "Host");
  await join(guest, remote + "/#t=" + process.env.TRIAL_KEY, "Guest");
  const session = () =>
    host.evaluate(() => fetch("/api/session").then((r) => r.json()));
  if (!(await host.locator("#trial").isVisible())) {
    const s = await session();
    console.log(
      "Trial controls",
      s.stage,
      s.movie?.Duration,
      s.movie?.CopyVideo,
      await host.evaluate(() =>
        ["host-panel", "delivery", "trial-label", "prepare"].map((id) => {
          const el = document.getElementById(id);
          return [id, el.hidden, el.open];
        }),
      ),
    );
  }
  assert.equal(await host.locator("#saver, #quality").count(), 0);
  await host.locator("#trial").check();
  const duration = Number(process.env.TRIAL_LENGTH || 84);
  const started = performance.now();
  await host.locator("#prepare-btn").click();
  const wait = (p, f, timeout = 25000) =>
    p.waitForFunction(f, null, { timeout });
  const status = (p) =>
    p.evaluate(() => {
      const v = document.querySelector("#movie");
      return [
        v.currentTime,
        v.paused,
        v.readyState,
        document.querySelector("#notice").textContent,
      ];
    });
  try {
    await wait(
      host,
      () => document.querySelector("#movie").readyState >= 3,
      90000,
    );
    await wait(guest, () => document.querySelector("#movie").readyState >= 3);
    await host.locator("#play").evaluate((b) => b.click());
    await wait(guest, () => document.querySelector("#movie").currentTime > 1);
    const info = await session();
    console.log(
      "first playback",
      info.delivery,
      await status(host),
      await status(guest),
    );
    console.log(
      "Prepare click to playback sample (ms)",
      Math.round(performance.now() - started),
    );
    assert(!info.delivery.complete && info.delivery.playable);
    if (duration > 240) {
      assert(info.delivery.preparedUntil >= 120);
      assert(info.delivery.preparedUntil < duration / 2);
    }
    assert((await status(guest))[0] < 8);
    const base = remote + "/hls/" + info.generation + "/";
    assert.equal((await fetch(base + "master.m3u8")).status, 401);
    const get = (file) =>
      guest.request.get(base + file, { headers: { Range: "bytes=0-15" } });
    for (const f of [
      "manifest.json",
      "lite.m3u8",
      "saver-0.m4s",
      "source.m3u8",
      "video-9999.m4s",
      "../999/video.mp4",
    ])
      assert.equal((await get(f)).status(), 404);
    assert.equal((await get("video-0.m4s")).status(), 206);
    await guest.locator("#play").evaluate((b) => b.click());
    await wait(host, () => document.querySelector("#movie").paused);
    await host.locator("#forward").evaluate((b) => b.click());
    await wait(guest, () => document.querySelector("#movie").currentTime > 10);
    await host.locator("#play").evaluate((b) => b.click());
    await wait(guest, () => !document.querySelector("#movie").paused);
    await host.evaluate(
      () => (window.streamURL = document.querySelector("#movie").currentSrc),
    );
    await join(guest, remote, "Guest");
    await wait(guest, () => !document.querySelector("#movie").paused);
    await host.locator("#job").waitFor({ state: "hidden", timeout: 150000 });
    assert((await session()).delivery.complete);
    assert(
      await host.evaluate(
        () => window.streamURL === document.querySelector("#movie").currentSrc,
      ),
    );
    await new Promise((r) => setTimeout(r, 2000));
    const [a, b] = await Promise.all([status(host), status(guest)]);
    console.log("rejoined", a, b);
    assert(Math.abs(a[0] - b[0]) < 0.3);
    await host.locator("#seek").evaluate((s, at) => {
      s.value = String(at);
      s.dispatchEvent(new Event("change"));
    }, duration - 7);
    await Promise.all(
      [host, guest].map((p) =>
        p.waitForFunction(
          (at) => document.querySelector("#movie").currentTime >= at,
          duration - 1,
          { timeout: 25000 },
        ),
      ),
    );
    await host.locator("#rotate").evaluate((b) => {
      window.confirm = () => true;
      b.click();
    });
    await wait(guest, () => !document.querySelector("#entry").hidden);
    assert.equal((await get("video.mp4")).status(), 401);
  } catch (e) {
    const s = await session();
    console.log(
      s.stage,
      s.delivery,
      s.error,
      await status(host),
      await status(guest),
    );
    throw e;
  }
} finally {
  await browser.close();
}
