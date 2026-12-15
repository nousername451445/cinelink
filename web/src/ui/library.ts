import { button, action, el, select, post, notice } from "./dom";
export function library(updated: () => Promise<void>) {
  const dlg = el<HTMLDialogElement>("library"),
    roots = select("roots");
  let parts: string[] = [];
  async function list() {
    const path = parts.join("/") || ".";
    el("folder").textContent = path;
    el("up").hidden = !parts.length;
    const res = await fetch(
      "/api/library?" + new URLSearchParams({ root: roots.value, path }),
    );
    if (!res.ok) throw Error(await res.text());
    const files: { Name: string; Dir: boolean }[] = await res.json();
    const ul = el("files");
    ul.replaceChildren();
    files.sort(
      (a, b) => Number(b.Dir) - Number(a.Dir) || a.Name.localeCompare(b.Name),
    );
    for (const f of files) {
      const li = document.createElement("li"),
        b = document.createElement("button");
      b.textContent = (f.Dir ? "▸  " : "") + f.Name;
      b.onclick = async () => {
        try {
          if (f.Dir) {
            parts.push(f.Name);
            await list();
          } else {
            b.disabled = true;
            await post("select", {
              root: Number(roots.value),
              path: [...parts, f.Name].join("/"),
            });
            dlg.close();
            await updated();
          }
        } catch (e) {
          notice(String(e));
          b.disabled = false;
        }
      };
      li.append(b);
      ul.append(li);
    }
    if (!files.length) ul.textContent = "This folder has no supported movies.";
  }
  roots.onchange = () => {
    parts = [];
    void list().catch((e) => notice(String(e)));
  };
  action("up", async () => {
    parts.pop();
    await list();
  });
  const pick = button("pick-movie"),
    note = el("picker-note");
  const help =
    "Choose a video from any folder or connected drive. The file stays in place.";
  action("pick-movie", async () => {
    pick.disabled = true;
    note.textContent =
      "Choose a file in the Windows dialog. Check the taskbar if it opens behind the browser.";
    try {
      const res = await fetch("/api/pick-movie", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: "{}",
      });
      if (!res.ok) throw Error(await res.text());
      note.textContent = help;
      if (res.status !== 204) {
        dlg.close();
        await updated();
      }
    } catch (e) {
      note.textContent = String(e);
    } finally {
      pick.disabled = false;
    }
  });
  action("close-library", () => dlg.close());
  action("browse", async () => {
    parts = [];
    if (!pick.disabled) note.textContent = help;
    dlg.showModal();
    await list();
  });
  return (dirs: string[], enabled: boolean) => {
    pick.hidden = note.hidden = !enabled;
    if (!roots.length)
      dirs.forEach((dir, i) => roots.add(new Option(dir, String(i))));
  };
}
