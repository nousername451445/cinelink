import { observePlayback } from "./observe";
import { test, expect, type Page } from "@playwright/test";
test("two seats watch, switch tracks, chat, call, reconnect and revoke", async ({
  browser,
  page: host,
}) => {
  const localTLS = process.env.FILM2GETHER_TEST_TLS === "1";
  if (process.env.FILM2GETHER_TEST_TUNNEL) test.setTimeout(210000);
  const guestContext = await browser.newContext({
    ignoreHTTPSErrors: localTLS,
    permissions: ["camera", "microphone"],
  });
  const guest = await guestContext.newPage();
  const network = await guestContext.newCDPSession(guest);
  await network.send("Network.enable");
  await network.send("Network.emulateNetworkConditions", {
    offline: false,
    latency: 90,
    downloadThroughput: 2000000,
    uploadThroughput: 500000,
  });
  const errors: string[] = [];
  for (const p of [host, guest])
    p.on("pageerror", (e) => errors.push(e.message));
  const join = async (p: Page, name: string) => {
    await p.getByLabel("Your name").fill(name);
    await p.getByRole("button", { name: "Enter screening room" }).click();
  };
  const media = (p: Page) =>
    p.locator("#movie").evaluate((v: HTMLVideoElement) => ({
      playing: !v.paused,
      t: v.currentTime,
      ready: v.readyState,
      duration: v.duration,
      seeking: v.seeking,
      buffer: Array.from({ length: v.buffered.length }, (_, i) => [
        v.buffered.start(i),
        v.buffered.end(i),
      ]),
      subs: Array.from(v.textTracks).filter((t) => t.mode === "showing").length,
    }));
  const events: string[] = [];
  for (const [i, p] of [host, guest].entries())
    p.on("websocket", (ws) => {
      for (const direction of ["framesent", "framereceived"] as const)
        ws.on(direction, (frame) => {
          const m = JSON.parse(String(frame.payload));
          if (["state", "ready", "stall", "command"].includes(m.type))
            events.push(i + " " + direction + " " + JSON.stringify(m));
        });
    });
  await host.goto("/");
  await join(host, "Alex");
  const [sharing] = await Promise.all([
    host.waitForResponse(
      (r) =>
        new URL(r.url()).pathname === "/api/tunnel" &&
        r.request().method() === "POST",
      { timeout: process.env.FILM2GETHER_TEST_TUNNEL ? 135000 : 45000 },
    ),
    host.locator("#quick-share").click(),
  ]);
  if (!sharing.ok()) throw Error("Sharing failed: " + (await sharing.text()));
  await expect(host.locator("#invite")).toBeVisible();
  const invite = await host.locator("#invite").inputValue();
  const { origin, protocol } = new URL(invite);
  if (localTLS)
    expect(origin).toBe(
      "https://127.0.0.1:" +
        (Number(process.env.FILM2GETHER_TEST_PORT || 17890) + 1),
    );
  if (protocol === "https:") {
    // Browser DNS and the tunnel route may lag the provider's URL announcement.
    // A proxy error page can produce a successful navigation. Check the actual room.
    await expect(async () => {
      const response = await guest.goto(origin + "/api/session", {
        timeout: 8000,
      });
      expect(response?.status()).toBe(200);
      const session = await response!.json();
      expect(session.role).toBe("guest");
      expect(session.stage).toBe("ready");
    }).toPass({ timeout: 60000, intervals: [500, 1000, 2000, 4000] });
    await guest.goto("about:blank");
  }
  try {
    await guest.goto(invite);
  } catch {
    throw Error("Guest navigation failed at " + new URL(invite).origin);
  }
  await join(guest, "Sam");
  for (const p of [host, guest]) await p.locator("#gear").click();
  await expect(guest.locator("#preferences")).toBeVisible({ timeout: 20000 });
  if (protocol === "https:") {
    const cookie = (await guestContext.cookies(origin)).find(
      (c) => c.name === "film2gether_guest",
    );
    expect(cookie?.secure).toBe(true);
    expect(cookie?.httpOnly).toBe(true);
    expect(cookie?.sameSite).toBe("Strict");
  }
  await expect
    .poll(async () => (await media(host)).ready)
    .toBeGreaterThanOrEqual(3);
  await expect
    .poll(async () => (await media(guest)).ready)
    .toBeGreaterThanOrEqual(3);
  await guest.getByLabel("Audio language").selectOption("1");
  await host
    .getByRole("combobox", { name: "Subtitles", exact: true })
    .selectOption("0");
  await expect(host.getByLabel("Audio language")).toHaveValue("0");
  await expect(
    guest.getByRole("combobox", { name: "Subtitles", exact: true }),
  ).toHaveValue("off");
  for (const p of [host, guest]) await p.locator("#settings-close").click();
  await host.locator("#full").click();
  await expect(host.locator("#full")).toHaveAttribute("data-state", "on");
  await host.locator("#play").click();
  await expect
    .poll(async () => (await media(guest)).t, { timeout: 15000 })
    .toBeGreaterThan(1)
    .catch(async (e) => {
      console.log(
        "Playback readiness",
        await media(host),
        await media(guest),
        events,
        errors,
      );
      throw e;
    });
  await observePlayback(host, guest);
  for (const id of ["controls", "call"])
    await expect(host.locator("#" + id)).toHaveCSS("opacity", "0");
  await host.mouse.move(230, 180);
  await expect(host.locator("#controls")).toHaveCSS("opacity", "1");
  await host.locator("#full").click();
  await expect(host.locator("#full")).toHaveAttribute("data-state", "off");
  await guest.locator("#movie").evaluate((v: HTMLVideoElement) => {
    v.currentTime -= 0.5;
  });
  await expect
    .poll(() =>
      guest.locator("#movie").evaluate((v: HTMLVideoElement) => v.playbackRate),
    )
    .toBe(1.04);
  await guest.locator("#movie").evaluate((v: HTMLVideoElement) => {
    v.currentTime -= 2;
  });
  await expect
    .poll(
      async () => Math.abs((await media(host)).t - (await media(guest)).t),
      { timeout: 10000 },
    )
    .toBeLessThan(0.3);
  await guest.mouse.move(45, 90);
  await guest.getByRole("button", { name: "Forward ten seconds" }).click();
  await expect.poll(async () => (await media(host)).t).toBeGreaterThan(10);
  await expect.poll(async () => (await media(host)).playing).toBe(true);
  await guest.getByRole("button", { name: "Pause movie" }).click();
  await expect.poll(async () => (await media(host)).playing).toBe(false);
  await guest.locator("#chat-toggle").click();
  await guest
    .getByLabel("Message", { exact: true })
    .fill("Ready for the second reel?");
  await guest.getByRole("button", { name: "Send", exact: true }).click();
  await expect(host.locator("#unread")).toHaveText("1");
  await host.locator("#chat-toggle").click();
  await expect(host.locator("#messages")).toContainText(
    "Ready for the second reel?",
  );
  await host.locator("#chat-close").click();
  await guest.locator("#chat-close").click();
  await host.getByRole("button", { name: "Join call" }).click();
  await guest.getByRole("button", { name: "Join call" }).click();
  await expect
    .poll(
      async () =>
        guest
          .locator("#remote")
          .evaluate((v: HTMLVideoElement) => v.videoWidth),
      { timeout: 15000 },
    )
    .toBeGreaterThan(0);
  await guest.locator("#gear").click();
  await guest.locator("#movie-volume").fill("0.35");
  await guest.locator("#voice-volume").fill("0.65");
  await expect(guest.locator("#movie")).toHaveJSProperty("volume", 0.35);
  await expect(guest.locator("#remote")).toHaveJSProperty("volume", 0.65);
  await expect(host.locator("#movie")).toHaveJSProperty("volume", 0.8);
  await expect(host.locator("#remote")).toHaveJSProperty("volume", 1);
  if (process.env.FILM2GETHER_TEST_RELAY === "1") {
    for (const page of [host, guest])
      await expect(page.locator("#call-title")).toContainText("relayed");
  }
  await guest.locator("#settings-close").click();
  await guest.getByRole("button", { name: "Audio only", exact: true }).click();
  await expect(guest.locator("#audio-only")).toHaveAttribute(
    "aria-pressed",
    "true",
  );
  await guest.reload();
  await join(guest, "Sam");
  await expect(host.locator("#connection")).toContainText("Sam connected");
  host.once("dialog", (d) => d.accept());
  await host.getByRole("button", { name: "New invite" }).click();
  await expect(guest.locator("#entry")).toBeVisible({ timeout: 6000 });
  expect(errors).toEqual([]);
  await guestContext.close();
});
