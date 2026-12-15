import { readdir, readFile } from "node:fs/promises";
import { gzipSync } from "node:zlib";
let size = gzipSync(await readFile("dist/index.html")).length;
for (const name of await readdir("dist/assets")) {
  if (!name.startsWith("hls-"))
    size += gzipSync(await readFile("dist/assets/" + name)).length;
}
console.log("Application assets, gzip:", size, "bytes");
if (size > 150000) throw Error("Frontend size budget exceeded");
