import "./style.css";
import { controls } from "./ui/controls";
import {
  el,
  button,
  input,
  action,
  movie,
  post,
  notice,
  time,
  type Session,
} from "./ui/dom";
import { library } from "./ui/library";
import { Player, nativePlayback } from "./player/player";
import { Sync, type Wire } from "./sync/client";
import { people } from "./ui/people";
import { Call, type Members } from "./call/call";
import { Chat, type Message } from "./chat/chat";

let me = "";
let moved = false;
let cohost = false;
let token = new URLSearchParams(location.hash.slice(1)).get("t") || "";
if (token) history.replaceState(null, "", location.pathname + location.search);
let session: Session,
  sync: Sync | undefined,
  call: Call | undefined,
  loaded = -1,
  partner = "",
  signed = false,
  dragging = false,
  disconnected = false;
const player = new Player(),
  chat = new Chat((text) => sync?.send("chat", { text }));
const roots = library(refresh);
let copiedInvite = "";
let previousInvite = "";
let startingShare = false;
const screenBox = el("screen"),
  panel = el<HTMLDetailsElement>("host-panel");
const ui = controls();
let accepted = -1;
const quality = el<HTMLSelectElement>("quality");
quality.onchange = () => {
  if (!sync || !session.movie || !session.saver?.Reduced) return;
  sync.reload();
  player.load(
    session.movie,
    session.generation,
    false,
    sync.state?.mediaTime,
    quality.value === "lite",
  );
};
button("original-ok").onclick = () => {
  accepted = session.generation;
  render();
};
input("saver").onchange = () => {
  if (input("saver").checked) input("trial").checked = false;
  render();
};
let lastReady: boolean | undefined;
let lastStage = "";
let selectedGeneration = -1;
function iconState(id: string, on: boolean, label: string) {
  const b = button(id);
  b.dataset.state = on ? "on" : "off";
  b.title = label;
  b.setAttribute("aria-label", label);
}
const transport = ["play", "center-play", "back", "forward", "seek"];
const connection = (s: string) => {
  el("connection").textContent = el("header-status").textContent = s;
  screenBox.classList.toggle(
    "alert",
    /buffer|disconnect|reconnect|ended/i.test(s),
  );
};
function leaveRoom(status: string) {
  signed = false;
  cohost = false;
  el("people").hidden = true;
  el("chat").hidden = true;
  chat.clear();
  connection(status);
  sync?.close();
  sync = undefined;
  call?.close();
  call = undefined;
  player.unload();
  loaded = -1;
  partner = "";
  disconnected = false;
}
function onWire(m: Wire) {
  if (m.type === "superseded") {
    moved = true;
    leaveRoom("Seat moved");
    render();
    return;
  }
  if (m.type === "clear") chat.clear();
  if (m.type === "hello") {
    me = String(m.role);
    call?.reconnect();
    chat.clear();
    for (const msg of m.history as Message[]) chat.add(msg, false);
  }
  if (m.type === "chat") {
    const msg = m.message as Message;
    chat.add(msg, msg.role !== me);
  }
  if (m.type === "signal")
    call?.signal(String(m.from), m.signal as Parameters<Call["signal"]>[1]);
  if (m.type === "presence") {
    const peers = m.peers as Record<string, string>;
    const others = Object.keys(peers).filter((id) => id !== me);
    partner =
      others.length > 1 ? others.length + " others" : peers[others[0]] || "";
    disconnected = !partner && disconnected;
    const members = m.members as Members;
    cohost = me !== "host" && !!members[me]?.host;
    el("role").textContent =
      me === "host" ? "Owner" : cohost ? "Co-host" : "Guest";
    people(me, members, refresh);
    call?.sync(me, members);
    connection(
      partner
        ? partner + " connected"
        : disconnected
          ? "Partner disconnected"
          : "Waiting for partner",
    );
  }
  if (m.type === "disconnect") {
    disconnected = true;
    connection("Partner disconnected");
  }
  if (m.type === "offline") {
    partner = "";
    call?.sync("", {});
    el("people").hidden = true;
  }
  if (m.type === "unavailable")
    notice("That part is still preparing. Playback has not moved.");
  if (m.type === "media") void refresh();
  if (m.type === "state") {
    const waiting = sync?.state?.status === "waiting";
    const playing = sync?.state?.status === "playing";
    for (const id of ["play", "center-play"])
      iconState(id, playing, playing ? "Pause movie" : "Play movie");
    connection(
      waiting
        ? "Waiting for everyone to buffer…"
        : partner
          ? partner + " connected"
          : disconnected
            ? "Partner disconnected"
            : "Waiting for partner",
    );
  }
}
function enter(join: number) {
  moved = false;
  if (signed) return;
  signed = true;
  call = new Call(
    session.ice || [],
    (to, s) => sync?.send("signal", { to, signal: s }),
    (active) => sync?.send("call", { active }),
  );
  sync = new Sync(onWire, connection, join);
}
function render() {
  const s = session,
    host = s.role === "host",
    m = s.movie,
    blocked = !host && !!s.saver?.Warning && accepted !== s.generation,
    ready = !blocked && (s.delivery?.playable ?? s.stage === "ready"),
    prep = s.stage === "preparing";
  el("role").textContent = host ? "Owner" : cohost ? "Co-host" : "Guest";
  el("entry-title").textContent = host
    ? "Host a screening"
    : "Join the screening";
  document.body.classList.toggle("lobby", !signed);
  screenBox.classList.toggle("watching", signed && ready);
  const destination = el(signed ? "status" : "entry-notice");
  if (el("notice").parentElement !== destination)
    destination.append(el("notice"));
  el("welcome").textContent = moved
    ? "This seat is active in another tab. Enter again to move it here."
    : host
      ? "Choose a movie and invite up to four people."
      : "Enter your name to watch together.";
  el("quality-field").hidden = !s.saver?.Reduced;
  el("quality-warning").hidden = !signed || !blocked;
  el("quality-error").textContent = s.saver?.Warning || "";
  const storage = s.storage;
  el("returning").hidden = !(host && signed && ready && storage?.bookmark);
  if (storage?.bookmark)
    button("resume").textContent = "Resume from " + time(storage.bookmark);
  panel.hidden = !host || !signed;
  el("quick-share").hidden = !signed || !host || !ready;
  const first = button("start-movie");
  first.hidden = !host || !signed || ready || prep || s.stage === "inspecting";
  first.textContent =
    m?.Name && m.CopyVideo
      ? "Review options"
      : m?.Name
        ? "Review movie"
        : "Choose movie";
  if (
    ready !== lastReady ||
    (s.stage === "selected" &&
      (lastStage !== "selected" || selectedGeneration !== s.generation))
  ) {
    panel.open = !!m?.Name && (!ready || !!storage?.keep);
    lastReady = ready;
  }
  lastStage = s.stage;
  el("roster").hidden = !signed;
  button("gear").disabled = !signed;
  if (!signed && (pseudo() || document.fullscreenElement))
    void full().catch(() => {});
  if (!signed && !sheet.hidden) settings(false);
  el("entry").hidden = signed;
  el("pass-label").hidden = !s.passphrase;
  el("share").hidden = !host;
  el("browse").hidden = !host;
  el("preferences").hidden = !signed || !ready;
  el("call").hidden = !signed;
  button("chat-toggle").disabled = !signed;
  el("prepare").hidden = !host || !m?.Name;
  el("curtain").hidden = signed && ready;
  el("film").textContent = m?.Name || "No movie selected";
  el("top-title").textContent = m?.Name || "";
  el("screen-title").textContent = prep
    ? "Preparing the movie"
    : ready
      ? signed
        ? "Ready to watch"
        : "Your movie is ready"
      : s.stage === "inspecting"
        ? "Inspecting the movie"
        : s.stage === "error"
          ? "Preparation stopped"
          : m?.Name
            ? "Ready to prepare"
            : "Your private cinema";
  el("leader-icon").textContent = prep ? s.progress.Percent + "%" : "▶";
  el("screen-note").textContent = prep
    ? "Host is preparing the movie: " +
      s.progress.Percent +
      "%" +
      (s.progress.ETA > 0 ? " · " + time(s.progress.ETA) + " remaining" : "")
    : ready
      ? "Enter the room to watch together."
      : host
        ? m?.Name
          ? "Start preparation in Movie details."
          : "Choose a movie from your library."
        : "Waiting for the host to prepare the movie.";
  if (blocked)
    el("screen-note").textContent =
      "Confirm Original below before loading video.";
  const progress = el<HTMLProgressElement>("progress");
  progress.hidden = !prep;
  progress.value = s.progress.Percent;
  if (s.error) notice(s.error);
  const waitOwner = !host && !!s.delivery?.ownerStarts;
  const canControl = signed && ready && !waitOwner && !storage?.bookmark;
  for (const id of transport)
    (el(id) as HTMLButtonElement).disabled = !canControl;
  const d = s.delivery;
  el("job").hidden = !signed || (!prep && !waitOwner);
  el("job").textContent = waitOwner
    ? "Waiting for the host to start the screening."
    : d?.holding
      ? "Preparing more video…"
      : d?.trial
        ? "Prepared " +
          time(d.preparedUntil) +
          " of " +
          time(m?.Duration || 0) +
          " · " +
          d.speed.toFixed(2) +
          "× · " +
          s.progress.Percent +
          "%"
        : s.progress.Stage;
  input("seek").style.setProperty(
    "--available",
    (d && !d.complete ? (100 * d.preparedUntil) / (m?.Duration || 1) : 100) +
      "%",
  );
  button("forward").disabled =
    !canControl ||
    !!(d && !d.complete && movie.currentTime + 16 > d.preparedUntil);
  input("seek").max = String(m?.Duration || 1);
  el("duration").textContent = time(m?.Duration || 0);
  el("specs").textContent = m?.Name
    ? [
        m.Video.Width + " × " + m.Video.Height,
        m.Video.codec_name.toUpperCase(),
        time(m.Duration),
        (m.Audio?.length || 0) + " audio tracks",
      ].join("  ·  ")
    : "";
  if (host) {
    if (s.generation !== selectedGeneration) {
      selectedGeneration = s.generation;
      input("consent").checked = false;
      input("keep-copy").checked = false;
      input("trial").checked = false;
      input("saver").checked = false;
    }
    if (storage) {
      el("trial-label").hidden =
        input("saver").checked ||
        nativePlayback() ||
        !m?.CopyVideo ||
        m.Duration < 30;
      el("delivery").hidden = ready || prep;
      el("saver-label").hidden = !!s.saverReason;
      el("saver-cost").textContent =
        s.saverReason ||
        "Extra encoding may use high CPU and waits for full preparation. Approx. 1.81 Mbps per guest including one audio track. Mobile data charges may apply.";
      const t = s.traffic,
        q = s.saver;
      el("traffic").textContent = [
        q?.Warning,
        q?.Reduced
          ? "Data Saver uses " +
            Math.round((100 * q.Reduced) / q.Original) +
            "% of Original video bytes."
          : "",
        ready && t
          ? "Guest video requests in the last minute: " +
            t.original +
            " full, " +
            t.lite +
            " saver. Estimated " +
            t.mbps.toFixed(2) +
            " Mbps combined. " +
            (t.bytes / 1e6).toFixed(1) +
            " MB sent. Calls and overhead extra."
          : "",
      ]
        .filter(Boolean)
        .join(" ");

      el("storage-cost").textContent =
        "Allow " +
        (
          (storage.estimate +
            (input("saver").checked ? s.extraBytes || 0 : 0)) /
          1e9
        ).toFixed(2) +
        " GB including staging. Temporary by default. Saved copies remain after exit in " +
        storage.location +
        " (limit " +
        storage.quota / 2 ** 30 +
        " GiB, oldest inactive copies removed first).";
      el("saved-note").textContent = storage.note;
      el("finish-copy").hidden = !prep;
      el("save-copy").hidden = !prep;
      el("retained-actions").hidden = !storage.active;
    }
    roots(s.roots || [], !!s.canPickMovie);
    const invite = s.invite || "",
      sharing = !!invite,
      connecting = s.sharing === "Connecting" || s.sharing === "Reconnecting";
    if (sharing) {
      if (previousInvite && previousInvite !== invite) {
        notice("The invite changed. Copy it again and send it to your guests.");
        panel.open = true;
      }
      previousInvite = invite;
    } else if (!connecting) previousInvite = "";
    el("share-status").textContent =
      invite &&
      new URL(invite).protocol === "http:" &&
      !["127.0.0.1", "localhost", "[::1]"].includes(new URL(invite).hostname)
        ? "This HTTP link can prevent camera and microphone access. Use HTTPS for calls."
        : sharing
          ? copiedInvite && copiedInvite !== invite
            ? "Your link changed. Copy the new invite and send it again."
            : "Invite up to four guests. Stopping sharing or creating a new invite removes guests and clears chat."
          : s.sharing === "Off"
            ? "Share with up to four guests."
            : s.sharing || "";
    input("invite").value = invite;
    input("invite").hidden = !sharing;
    el("rotate").hidden = !sharing;
    el("stop-share").hidden = !sharing && !connecting;
    button("share-btn").disabled = connecting || startingShare;
    button("share-btn").textContent = sharing
      ? "Copy invite"
      : s.sharing === "Reconnecting"
        ? "Reconnecting…"
        : connecting || startingShare
          ? "Connecting…"
          : "Start sharing";
    button("quick-share").textContent = button("share-btn").textContent;
    button("quick-share").disabled = button("share-btn").disabled;
    if (m?.Name) {
      el("compat").textContent = [
        m.CopyVideo
          ? "Compatible H.264. Video will be copied."
          : m.Reason +
            " · " +
            s.encoder +
            (s.encoder === "libx264"
              ? " · Software encoding uses high CPU."
              : ""),
        m.VideoRate > 15000000
          ? "High bitrate (" +
            (m.EstimatedRate ? "estimated " : "") +
            (m.VideoRate / 1e6).toFixed(1) +
            " Mbps). Your partner needs enough download bandwidth."
          : "",
      ]
        .filter(Boolean)
        .join(" ");
      el("tracks").replaceChildren();
      for (const [kind, tracks] of [
        ["Audio", m.Audio || []],
        ["Subtitle", m.Subtitles || []],
      ] as const)
        for (const t of tracks) {
          const tr = document.createElement("tr");
          for (const value of [
            kind,
            t.Title === t.Language ? t.Language : t.Language + " · " + t.Title,
            t.codec_name +
              (kind === "Subtitle" && !t.Supported ? " · unsupported" : ""),
          ]) {
            const td = document.createElement("td");
            td.textContent = value;
            tr.append(td);
          }
          el("tracks").append(tr);
        }
      el("consent-label").hidden = m.CopyVideo || ready || prep;
      button("prepare-btn").hidden = ready || prep;
    }
  }
  if (signed && ready && m && loaded !== s.generation) {
    loaded = s.generation;
    quality.value = !host && s.saver?.Reduced ? "lite" : "original";
    player.load(
      m,
      loaded,
      prep,
      sync?.state?.mediaTime,
      quality.value === "lite",
    );
  }
  if (!ready && loaded !== -1) {
    loaded = -1;
    player.unload();
  }
}
let refreshing = false,
  again = false;
async function refresh() {
  if (refreshing) {
    again = true;
    return;
  }
  refreshing = true;
  try {
    do {
      again = false;
      const res = await fetch("/api/session");
      if (!res.ok) throw Error("Room unavailable");
      session = await res.json();
      if (!session.joined && signed) {
        leaveRoom("Screening ended");
        notice("Your access ended. Ask the owner for a new invite.");
      }
      render();
    } while (again);
  } catch (e) {
    if (!session) {
      el("entry-notice").append(el("notice"));
      notice(String(e));
    }
  } finally {
    refreshing = false;
  }
}
el("join").onsubmit = async (e) => {
  e.preventDefault();
  const b = el<HTMLButtonElement>("join").querySelector("button")!;
  if (signed || b.disabled) return;
  b.disabled = true;
  // The gesture applies to the same media elements used for the entire session.
  void movie.play().catch(() => {});
  movie.pause();
  void el<HTMLVideoElement>("remote")
    .play()
    .catch(() => {});
  try {
    const response = await post("join", {
      name: input("name").value,
      native: nativePlayback(),
      token,
      passphrase: input("pass").value,
    });
    const { join } = await response.json();
    token = "";
    input("pass").value = "";
    await refresh();
    enter(join);
    render();
    window.scrollTo(0, 0);
    notice("");
  } catch (err) {
    notice(String(err));
  } finally {
    b.disabled = false;
  }
};
action("start-movie", async () => {
  if (document.fullscreenElement || pseudo()) await full();
  if (!session.movie?.Name) button("browse").click();
  else {
    panel.open = true;
    panel.scrollIntoView({ block: "nearest" });
  }
});
action("quick-share", () => {
  panel.open = true;
  button("share-btn").click();
});
action("prepare-btn", async () => {
  await post("prepare", {
    keep: input("keep-copy").checked,
    saver: input("saver").checked,
    progressive: input("trial").checked,
    transcode: input("consent").checked,
  });
  await refresh();
});
for (const [id, op] of [
  ["resume", "resume"],
  ["restart", "restart"],
  ["delete-copy", "delete"],
  ["save-copy", "save"],
  ["finish-copy", "finish"],
  ["clear-position", "clear"],
]) {
  action(id, async () => {
    if (
      op === "delete" &&
      !confirm(
        "End sharing and delete only the prepared files? Your original and bookmark will remain.",
      )
    )
      return;
    if (
      op === "save" &&
      !confirm(
        "End the room and stop preparation? Unfinished encodes will restart from the beginning.",
      )
    )
      return;
    if (
      op === "finish" &&
      !confirm("End sharing now and keep preparing while the app is open?")
    )
      return;
    await post("storage", { action: op, generation: session.generation });
    await refresh();
  });
}
action("share-btn", async () => {
  if (session.invite) {
    try {
      await navigator.clipboard.writeText(session.invite);
      copiedInvite = session.invite;
      notice("Invite copied.");
    } catch {
      input("invite").select();
      notice("Copy the selected link.");
    }
  } else {
    startingShare = true;
    button("quick-share").disabled = true;
    button("share-btn").disabled = true;
    button("share-btn").textContent = "Connecting…";
    try {
      await post("tunnel", { start: true });
    } finally {
      startingShare = false;
      await refresh();
    }
  }
});
action("stop-share", async () => {
  await post("tunnel", { start: false });
  await refresh();
});
action("rotate", async () => {
  if (!confirm("Remove all guests, clear chat and create a new invite?"))
    return;
  await post("invite", {});
  await refresh();
});
const seek = (pos: number) => {
  const d = session.delivery;
  if (d && !d.complete && pos > d.preparedUntil - 6) {
    // A background tab can have a throttled session timer. Check the current
    // window once before rejecting the release of a scrub.
    const generation = session.generation;
    void fetch("/api/session")
      .then((r) => r.json())
      .then((latest: Session) => {
        if (
          latest.generation !== generation ||
          session.generation !== generation
        )
          return;
        if (
          latest.delivery?.complete ||
          (latest.delivery && pos <= latest.delivery.preparedUntil - 6)
        ) {
          sync?.command("seek", pos);
          void refresh();
          return;
        }
        notice("That part is still preparing.");
        input("seek").value = String(movie.currentTime);
        paintSeek();
      })
      .catch(() => notice("Unable to check preparation."));
    return;
  }
  sync?.command(
    "seek",
    Math.max(0, Math.min(session.movie?.Duration || 0, pos)),
  );
};
action("play", () => sync?.toggle());
action("center-play", () => sync?.toggle());
action("back", () => seek(movie.currentTime - 10));
action("forward", () => seek(movie.currentTime + 10));
function paintSeek() {
  const slider = input("seek");
  slider.style.setProperty(
    "--played",
    (100 * Number(slider.value)) / Math.max(1, Number(slider.max)) + "%",
  );
}
input("seek").oninput = () => {
  paintSeek();
  dragging = true;
  el("elapsed").textContent = time(+input("seek").value);
};
input("seek").onchange = () => {
  dragging = false;
  seek(+input("seek").value);
};
input("seek").onpointercancel = () => {
  dragging = false;
};
movie.ontimeupdate = () => {
  if (!dragging) {
    input("seek").value = String(movie.currentTime);
    paintSeek();
    el("elapsed").textContent = time(movie.currentTime);
  }
};
movie.onended = () => sync?.command("ended");
action("sound", () => {
  movie.muted = !movie.muted;
});
movie.addEventListener("volumechange", () =>
  iconState("sound", movie.muted, movie.muted ? "Unmute movie" : "Mute movie"),
);
movie.volume = +input("movie-volume").value;
input("movie-volume").oninput = () => {
  movie.volume = +input("movie-volume").value;
  if (movie.volume) movie.muted = false;
};
input("voice-volume").oninput = () =>
  document
    .querySelectorAll<HTMLVideoElement>("#videos video")
    .forEach((v) => (v.volume = +input("voice-volume").value));
const sheet = el("settings");
function settings(open: boolean) {
  if (open && !el("chat").hidden) chat.toggle();
  sheet.hidden = !open;
  el("shade").hidden = !open;
  if (open) sheet.scrollTop = 0;
  else ui.wake();
  button("gear").setAttribute("aria-expanded", String(open));
  if (open) button("settings-close").focus({ preventScroll: true });
}
action("gear", () => settings(sheet.hidden));
el("shade").onclick = () => settings(false);
action("settings-close", () => {
  settings(false);
  button("gear").focus({ preventScroll: true });
});
let dismissed = false,
  startedIdle = false;
document.addEventListener(
  "pointerdown",
  (e) => {
    const target = e.target as Element;
    startedIdle = ui.idle();
    dismissed = !sheet.hidden && !target.closest("#settings,#gear");
    if (dismissed && !target.closest("#shade")) settings(false);
  },
  { capture: true, passive: true },
);
const small = matchMedia(
  "(max-width:639px), (pointer:coarse) and (max-height:500px)",
);
let side = 0,
  previous = 0,
  tapTimer = 0,
  hintTimer = 0;
movie.addEventListener(
  "click",
  (e) => {
    if (!el("chat").hidden) {
      chat.toggle();
      return;
    }
    if (dismissed || !signed) return;
    const rect = movie.getBoundingClientRect(),
      x = (e.clientX - rect.left) / rect.width;
    const zone = x < 1 / 3 ? -1 : x > 2 / 3 ? 1 : 0;
    clearTimeout(tapTimer);
    if (
      small.matches &&
      zone &&
      zone === side &&
      e.timeStamp - previous < 330
    ) {
      previous = side = 0;
      seek(movie.currentTime + zone * 10);
      const hint = el("jump");
      hint.textContent = zone < 0 ? "−10s" : "+10s";
      hint.classList.toggle("left", zone < 0);
      hint.hidden = false;
      clearTimeout(hintTimer);
      hintTimer = window.setTimeout(() => (hint.hidden = true), 600);
      return;
    }
    side = zone;
    previous = e.timeStamp;
    if (!small.matches) {
      if (!startedIdle) sync?.toggle();
      return;
    }
    if (!startedIdle) tapTimer = window.setTimeout(ui.hide, 330);
  },
  { passive: true },
);
const pseudo = () => screenBox.classList.contains("pseudo-fs");
function updateFull() {
  const active = pseudo() || document.fullscreenElement === screenBox;
  document.documentElement.classList.toggle("locked", pseudo());
  iconState(
    "full",
    active,
    active ? "Exit fullscreen" : "Fullscreen screening room",
  );
  if (!active) {
    try {
      window.screen.orientation?.unlock();
    } catch {}
  }
  ui.wake();
}
document.addEventListener("fullscreenchange", updateFull);
async function full() {
  if (pseudo()) {
    screenBox.classList.remove("pseudo-fs");
    updateFull();
    return;
  }
  if (document.fullscreenElement) {
    await document.exitFullscreen();
    return;
  }
  try {
    await screenBox.requestFullscreen();
  } catch {
    screenBox.classList.add("pseudo-fs");
  }
  updateFull();
  if (small.matches || matchMedia("(pointer:coarse)").matches) {
    const orientation = window.screen.orientation as ScreenOrientation & {
      lock?: (mode: string) => Promise<void>;
    };
    try {
      await orientation?.lock?.("landscape");
    } catch {}
  }
}
action("full", full);
action("collapse", () => {
  const collapsed = el("pip").classList.toggle("collapsed");
  iconState(
    "collapse",
    collapsed,
    collapsed ? "Expand partner video" : "Collapse partner video",
  );
});
const bar = el("pipbar"),
  pip = el("pip");
bar.onpointerdown = (e) => {
  if ((e.target as HTMLElement).closest("button")) return;
  bar.setPointerCapture(e.pointerId);
};
let lastDrag = -100;
function snap(e: PointerEvent) {
  const r = screenBox.getBoundingClientRect();
  pip.classList.toggle("left", e.clientX < r.left + r.width / 2);
}
bar.addEventListener(
  "pointermove",
  (e) => {
    if (!bar.hasPointerCapture(e.pointerId) || e.timeStamp - lastDrag < 100)
      return;
    lastDrag = e.timeStamp;
    snap(e);
  },
  { passive: true },
);
bar.onpointerup = (e) => {
  if (!bar.hasPointerCapture(e.pointerId)) return;
  bar.releasePointerCapture(e.pointerId);
  snap(e);
};
document.onkeydown = (e) => {
  if (e.key === "Escape") {
    if (!sheet.hidden) settings(false);
    else if (!el("chat").hidden) chat.toggle();
    else if (pseudo()) void full();
    return;
  }

  if (
    !signed ||
    e.ctrlKey ||
    e.metaKey ||
    e.altKey ||
    (e.target as HTMLElement).closest("input,select,textarea,dialog") ||
    (e.key === " " && (e.target as HTMLElement).closest("button,summary"))
  )
    return;
  switch (e.key.toLowerCase()) {
    case " ":
      sync?.toggle();
      break;
    case "arrowleft":
      seek(movie.currentTime - 10);
      break;
    case "arrowright":
      seek(movie.currentTime + 10);
      break;
    case "f":
      void full().catch((e) => notice(String(e)));
      break;
    case "m":
      movie.muted = !movie.muted;
      break;
    case "c":
      settings(false);
      chat.toggle();
      break;
    default:
      return;
  }
  e.preventDefault();
};
void refresh();
setInterval(() => void refresh(), 2000);
window.addEventListener("pagehide", () => {
  sync?.close();
  call?.close();
});
