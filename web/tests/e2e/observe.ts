import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { setTimeout as wait } from "node:timers/promises";
import { expect, type Page } from "@playwright/test";
const ticks =
  process.platform === "linux"
    ? Number(execFileSync("getconf", ["CLK_TCK"]))
    : 0;
function processSample() {
  if (process.platform !== "win32" && process.platform !== "linux") return null;
  const pid = Number(process.env.FILM2GETHER_TEST_PID);
  if (!Number.isInteger(pid) || pid <= 0)
    throw Error("Missing fixture server process");
  if (process.platform === "linux") {
    const stat = readFileSync(`/proc/${pid}/stat`, "utf8");
    // The command name in parentheses can contain spaces. Field 3 follows it.
    const fields = stat.slice(stat.lastIndexOf(")") + 2).split(" ");
    const status = readFileSync(`/proc/${pid}/status`, "utf8");
    const rss = status.match(/^VmRSS:\s+(\d+) kB/m);
    if (!rss || !ticks) throw Error("Cannot sample FILM2GETHER resource use");
    return {
      cpu: (Number(fields[11]) + Number(fields[12])) / ticks,
      rss: Number(rss[1]) * 1024,
      time: Date.now(),
    };
  }
  const value = execFileSync(
    "powershell.exe",
    [
      "-NoProfile",
      "-Command",
      `$p=Get-Process -Id ${pid}; [pscustomobject]@{cpu=$p.CPU;rss=$p.WorkingSet64} | ConvertTo-Json -Compress`,
    ],
    { encoding: "utf8", windowsHide: true },
  );
  return {
    ...(JSON.parse(value) as { cpu: number; rss: number }),
    time: Date.now(),
  };
}
export async function observePlayback(host: Page, guest: Page) {
  const before = processSample(),
    drift: number[] = [];
  const position = (p: Page) =>
    p.locator("#movie").evaluate((v: HTMLVideoElement) => v.currentTime);
  for (let i = 0; i < 12; i++) {
    await wait(500);
    const [a, b] = await Promise.all([position(host), position(guest)]);
    drift.push(Math.abs(a - b));
  }
  const after = processSample();
  const sorted = [...drift].sort((a, b) => a - b);
  console.log("Steady playback at nominal 500 ms intervals", {
    samples: drift.length,
    p95ms: Math.round(1000 * sorted[Math.ceil(0.95 * sorted.length) - 1]),
    maxMs: Math.round(1000 * sorted[sorted.length - 1]),
    samplesAtOrOver300ms: drift.filter((d) => d >= 0.3).length,
  });
  if (before && after)
    console.log(
      "FILM2GETHER playback sample:",
      (
        ((after.cpu - before.cpu) * 100000) /
        (after.time - before.time)
      ).toFixed(2),
      "% of one core;",
      Math.round(after.rss / 1048576),
      "MiB working set over",
      ((after.time - before.time) / 1000).toFixed(1),
      "s",
    );
  expect(Math.max(...drift)).toBeLessThan(0.3);
}
