import { test, expect, type Page } from "@playwright/test";

test("five people watch, delegate and remove one viewer", async ({
  browser,
  page: owner,
}) => {
  test.skip(
    !!process.env.FILM2GETHER_TEST_TUNNEL,
    "Group fixture uses local listeners",
  );
  test.setTimeout(180000);
  const join = async (p: Page, name: string) => {
    await p.getByLabel("Your name").fill(name);
    await p.getByRole("button", { name: "Enter screening room" }).click();
  };
  const approve = async (p: Page, label: string) => {
    if (label !== "New invite") {
      await p.locator("#gear").click();
      if (await p.locator("#roster:not([open])").count())
        await p.locator("#roster summary").click();
    }
    p.once("dialog", (d) => d.accept());
    await p.getByRole("button", { name: label, exact: true }).click();
    if (label !== "New invite") await p.locator("#settings-close").click();
  };
  await owner.goto("/");
  await join(owner, "Owner");
  await expect(owner.locator("#count")).toHaveText("1 / 5");
  await owner.locator("#host-panel summary").first().click();
  if (await owner.locator("#invite").isHidden())
    await owner.locator("#share-btn").click();
  await expect(owner.locator("#invite")).toBeVisible();
  const invite = await owner.locator("#invite").inputValue();
  const guests: Page[] = [];
  const open = async (name: string) => {
    const p = await browser.newPage({
      ignoreHTTPSErrors: process.env.FILM2GETHER_TEST_TLS === "1",
      permissions: ["microphone", "camera"],
      viewport: { width: 390, height: 820 },
    });
    guests.push(p);
    await p.goto(invite);
    await join(p, name);
    return p;
  };
  try {
    for (const name of ["Asha", "Dev", "Raj", "Sam"]) {
      const p = await open(name);
      await expect(p.locator("#members")).toContainText(name + " (you)");
    }
    const viewers = [owner, ...guests];
    const [asha, dev] = guests;
    await expect(owner.locator("#count")).toHaveText("5 / 5");
    const extra = await open("Extra");
    await expect(extra.locator("#notice")).toContainText(
      "all four guest seats",
    );
    await expect(asha.locator("#members button")).toHaveCount(0);
    await approve(owner, "Make co-host Asha");
    await expect(asha.locator("#members .remove")).toHaveCount(3);
    await expect(asha.locator("#browse")).toBeHidden();
    await approve(owner, "Revoke co-host Asha");
    await expect(asha.locator("#members button")).toHaveCount(0);
    await approve(owner, "Make co-host Asha");
    await asha.locator("#play").click();
    await expect
      .poll(
        async () =>
          Promise.all(
            viewers.map((p) =>
              p
                .locator("#movie")
                .evaluate(
                  (v: HTMLVideoElement) => !v.paused && v.currentTime > 1,
                ),
            ),
          ),
        { timeout: 20000 },
      )
      .toEqual(viewers.map(() => true));
    await owner.mouse.move(45, 90);
    await owner.locator("#play").click();
    await dev.locator("#chat-toggle").click();
    await dev.locator("#message").fill("Hello everyone");
    await dev.locator("#chat-form button").click();
    for (const p of viewers)
      await expect(p.locator("#messages")).toContainText("Hello everyone");
    await dev.locator("#chat-close").click();
    for (const p of viewers) await p.locator("#call-btn").click();
    const videos = async (p: Page) =>
      p
        .locator("#videos video")
        .evaluateAll(
          (nodes) =>
            nodes.filter(
              (v) =>
                (v as HTMLVideoElement).videoWidth > 0 &&
                !(v as HTMLVideoElement).hidden,
            ).length,
        );
    await expect
      .poll(() => Promise.all(viewers.map(videos)), { timeout: 40000 })
      .toEqual([4, 4, 4, 4, 4]);
    await approve(asha, "Remove Dev");
    await expect(dev.locator("#entry")).toBeVisible({ timeout: 8000 });
    await expect(owner.locator("#count")).toHaveText("4 / 5");
    await expect.poll(() => videos(owner)).toBe(3);
    await join(extra, "Extra");
    await expect(extra.locator("#notice")).toContainText("check the invite");
    await expect
      .poll(
        async () => (await owner.locator("#invite").inputValue()) !== invite,
      )
      .toBeTruthy();
    const fresh = await owner.locator("#invite").inputValue();
    await extra.goto("about:blank");
    await extra.goto(fresh);
    await join(extra, "Extra");
    await expect(owner.locator("#count")).toHaveText("5 / 5");
    await approve(owner, "New invite");
    await expect(owner.locator("#count")).toHaveText("1 / 5");
  } finally {
    await Promise.all(guests.map((p) => p.close()));
  }
});
