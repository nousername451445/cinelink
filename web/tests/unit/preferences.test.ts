import { expect, it } from "vitest";
import { preference } from "../../src/player/preferences";
it("migrates each same-origin preference once and respects newer choices", () => {
  const data = new Map([
    ["cinelink.audio", "hin"],
    ["cinelink.subtitles", "off"],
  ]);
  const store = {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => data.set(k, v),
    removeItem: (k: string) => data.delete(k),
  } as unknown as Storage;
  expect(preference(store, "audio")).toBe("hin");
  expect(data.has("cinelink.audio")).toBe(false);
  expect(preference(store, "subtitles")).toBe("off");
  expect(data.get("film2gether.subtitles")).toBe("off");
  data.set("cinelink.audio", "eng");
  expect(preference(store, "audio")).toBe("hin");
});
