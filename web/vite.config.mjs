import { defineConfig } from "vite";
import { fileURLToPath } from "node:url";
import { readFileSync } from "node:fs";

const version = readFileSync(
  new URL("../cmd/film2gether/VERSION", import.meta.url),
  "utf8",
).trim();

// Start from HLS.js's optional-feature switches. Enable alternate audio, and
// present WebVTT through the browser's track API. fMP4 needs no TS worker.
const flags = Object.fromEntries(
  [
    "ALT_AUDIO",
    "EME_DRM",
    "SUBTITLES",
    "CMCD",
    "CONTENT_STEERING",
    "VARIABLE_SUBSTITUTION",
    "M2TS_ADVANCED_CODECS",
    "MEDIA_CAPABILITIES",
    "INTERSTITIALS",
    "IFRAMES",
  ].map((k) => ["__USE_" + k + "__", k === "ALT_AUDIO"]),
);
export default defineConfig({
  plugins: [
    {
      name: "film2gether-version",
      transformIndexHtml: (html) => html.replaceAll("{{version}}", version),
    },
  ],
  define: {
    ...flags,
    __VERSION__: JSON.stringify("1.7.5"),
    __IN_WORKER__: false,
    __HLS_WORKER_BUNDLE__: "undefined",
  },
  resolve: {
    alias: [
      {
        find: /^hls\.js$/,
        replacement: fileURLToPath(
          new URL("./node_modules/hls.js/src/hls.ts", import.meta.url),
        ),
      },
    ],
  },
  build: {
    target: "es2022",
    rollupOptions: {
      output: {
        manualChunks(id) {
          if (id.includes("/node_modules/")) return "hls";
        },
      },
    },
  },
});
