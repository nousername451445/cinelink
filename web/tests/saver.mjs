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
  await host.locator("#saver").check();
  await host.locator("#prepare-btn").click();
  const ready = async (p) =>
    p.waitForFunction(
      () => document.querySelector("#movie").readyState >= 3,
      null,
      { timeout: 100000 },
    );
  const value = (p, id) => p.locator("#" + id).inputValue();
  const pos = (p) => p.locator("#movie").evaluate((v) => v.currentTime);
  await Promise.all([ready(host), ready(guest)]);
  console.log((await session()).saver);
  assert.equal(await value(host, "quality"), "original");
  assert.equal(await value(guest, "quality"), "lite");
  await guest.locator("#gear").click();
  await guest.locator("#audio").selectOption("1");
  await guest.locator("#subs").selectOption("0");
  await guest.locator("#settings-close").click();
  await host.locator("#play").evaluate((b) => b.click());
  try {
    await guest.waitForFunction(
      () => document.querySelector("#movie").currentTime > 1,
    );
  } catch (err) {
    for (const p of [host, guest])
      console.log(
        await p.evaluate(() => {
          const m = document.querySelector("#movie");
          return {
            time: m.currentTime,
            duration: m.duration,
            paused: m.paused,
            ready: m.readyState,
            seeking: m.seeking,
            buffered: Array.from({ length: m.buffered.length }, (_, i) => [
              m.buffered.start(i),
              m.buffered.end(i),
            ]),
            status: document.querySelector("#connection").textContent,
            notice: document.querySelector("#notice").textContent,
            disabled: document.querySelector("#play").disabled,
          };
        }),
      );
    throw err;
  }
  for (const target of [12, 4]) {
    await host.locator("#seek").evaluate((s, t) => {
      s.value = String(t);
      s.dispatchEvent(new Event("change"));
    }, target);
    await guest.waitForFunction((t) => {
      const m = document.querySelector("#movie");
      return !m.paused && Math.abs(m.currentTime - t) < 2;
    }, target);
    await new Promise((r) => setTimeout(r, 900));
    const [a, b] = await Promise.all([pos(host), pos(guest)]);
    console.log("mixed seek", a, b);
    assert(Math.abs(a - b) < 0.3);
  }
  assert.equal(await value(host, "audio"), "0");
  assert.equal(await value(host, "subs"), "off");
  await guest.locator("#gear").click();
  await guest.locator("#quality").selectOption("original");
  await ready(guest);
  await guest.waitForFunction(() => !document.querySelector("#movie").paused);
  assert.equal(await value(guest, "audio"), "1");
  assert.equal(await value(guest, "subs"), "0");
  console.log("guest payload", (await session()).traffic);
} finally {
  await browser.close();
}
