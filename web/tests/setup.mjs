import { execFileSync, spawn } from "node:child_process";
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { resolve, join } from "node:path";
import { setTimeout as wait } from "node:timers/promises";
export default async function setup() {
  const port = Number(process.env.FILM2GETHER_TEST_PORT || 17890);
  const tunnel = process.env.FILM2GETHER_TEST_TUNNEL || "none";
  const tls = process.env.FILM2GETHER_TEST_TLS === "1";
  if (tls && tunnel !== "none")
    throw Error("Local TLS and external tunnel tests must run separately");
  const parent = resolve("../.local/e2e");
  mkdirSync(parent, { recursive: true });
  const stage = mkdtempSync(join(parent, "screening-"));
  const tlsArgs = [];
  const movie = join(stage, "feature.mkv");
  try {
    if (tls) {
      const cert = join(stage, "localhost.pem");
      const key = join(stage, "localhost.key");
      execFileSync(
        "openssl",
        [
          "req",
          "-x509",
          "-newkey",
          "rsa:2048",
          "-nodes",
          "-days",
          "1",
          "-subj",
          "/CN=127.0.0.1",
          "-addext",
          "subjectAltName=IP:127.0.0.1",
          "-keyout",
          key,
          "-out",
          cert,
        ],
        { stdio: "pipe" },
      );
      tlsArgs.push("--tls-cert", cert, "--tls-key", key);
    }
    execFileSync(
      process.env.PYTHON ||
        (process.platform === "win32" ? "python" : "python3"),
      ["../testdata/generate.py", movie, "--seconds", "48"],
    );
  } catch (error) {
    rmSync(stage, { recursive: true, force: true });
    throw error;
  }
  const bin = resolve(
    "../bin/film2gether" + (process.platform === "win32" ? ".exe" : ""),
  );
  const server = spawn(
    bin,
    [
      "--open=false",
      "--port",
      String(port),
      "--guest-port",
      String(port + 1),
      "--cache-dir",
      stage,
      "--library",
      stage,
      "--tunnel",
      tunnel,
      ...tlsArgs,
      movie,
    ],
    { stdio: ["ignore", "ignore", "inherit"], windowsHide: true },
  );
  const exited = new Promise((resolve) => {
    server.once("exit", resolve);
    server.once("error", resolve);
  });
  process.env.FILM2GETHER_TEST_PID = String(server.pid);
  const cleanup = async () => {
    if (server.exitCode === null) server.kill();
    await exited;
    rmSync(stage, {
      recursive: true,
      force: true,
      maxRetries: 30,
      retryDelay: 250,
    });
  };
  try {
    for (let i = 0; i < 600; i++) {
      if (server.exitCode !== null) throw Error("Test server exited");
      const res = await fetch(
        "http://127.0.0.1:" + port + "/api/session",
      ).catch(() => null);
      if (res?.ok) {
        const s = await res.json();
        if (s.stage === "ready") return cleanup;
        if (s.error) throw Error(s.error);
      }
      await wait(250);
    }
    throw Error("Test fixture preparation timed out");
  } catch (e) {
    console.error(e);
    await cleanup();
    throw e;
  }
}
