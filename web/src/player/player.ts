import { preference } from "./preferences";
import Hls from "hls.js";
import { movie, select, notice, type Movie } from "../ui/dom";
type NativeAudio = { enabled: boolean; language: string; label: string };
type NativeVideo = HTMLVideoElement & {
  audioTracks?: ArrayLike<NativeAudio> & EventTarget;
};
const audio = select("audio"),
  subs = select("subs");
function label(lang: string, title: string) {
  let language = lang;
  try {
    language =
      new Intl.DisplayNames([navigator.language], { type: "language" }).of(
        lang,
      ) || lang;
  } catch {
    /* embedded tags can be arbitrary */
  }
  return title && title !== lang ? language + " · " + title : language;
}
export function nativePlayback() {
  return (
    !!movie.canPlayType("application/vnd.apple.mpegurl") &&
    (!Hls.isSupported() ||
      (/AppleWebKit/.test(navigator.userAgent) &&
        !/Chrome|Chromium|Edg|Android/.test(navigator.userAgent)))
  );
}
export class Player {
  private hls?: Hls;
  private generation?: number;
  private native = false;
  private nativeHandler?: () => void;
  unload() {
    this.hls?.destroy();
    this.hls = undefined;
    const native = (movie as NativeVideo).audioTracks;
    if (native && this.nativeHandler)
      native.removeEventListener("addtrack", this.nativeHandler);
    movie.onloadedmetadata = null;
    movie.pause();
    movie.removeAttribute("src");
    movie.replaceChildren();
    movie.load();
  }
  load(
    m: Movie,
    generation: number,
    growing = false,
    pos = 0,
    windowID = 0,
    offset = 0,
  ) {
    // Different tracks can share a language. Keep exact choices when switching
    // between the main playlist and a temporary section of the same film.
    const sameFilm = this.generation === generation;
    const selectedAudio = audio.value,
      selectedSubs = subs.value;
    this.generation = generation;
    this.unload();
    movie.dataset.window = String(windowID);
    movie.dataset.offset = String(offset);
    const base = "/hls/" + generation + (windowID ? "-" + windowID : "") + "/",
      source = base + "master.m3u8";
    this.native = nativePlayback();
    const languages = m.Audio || [],
      captions = m.Subtitles || [];
    audio.replaceChildren();
    subs.replaceChildren(new Option("Off", "off"));
    languages.forEach((t, i) =>
      audio.add(new Option(label(t.Language, t.Title), String(i))),
    );
    if (!languages.length) audio.add(new Option("No audio", "-1"));
    audio.disabled = !languages.length;
    captions.forEach((t, i) => {
      if (!t.Supported) return;
      subs.add(new Option(label(t.Language, t.Title), String(i)));
      if (!this.native) {
        const track = document.createElement("track");
        track.kind = "subtitles";
        track.srclang = t.Language;
        track.label = label(t.Language, t.Title);
        track.src = base + "sub" + i + ".vtt";
        movie.append(track);
      }
    });
    const savedAudio = preference(localStorage, "audio");
    const savedSubs = preference(localStorage, "subtitles");
    const ai = languages.findIndex((t) => t.Language === savedAudio);
    audio.value = sameFilm
      ? selectedAudio
      : String(ai < 0 ? (languages.length ? 0 : -1) : ai);
    const si = captions.findIndex(
      (t) => t.Supported && t.Language === savedSubs,
    );
    subs.value = sameFilm ? selectedSubs : si < 0 ? "off" : String(si);
    const applyAudio = () => {
      const n = Number(audio.value);
      if (n < 0) return;
      if (this.hls && this.hls.audioTracks.length && this.hls.audioTrack !== n)
        this.hls.audioTrack = n;
      const native = (movie as NativeVideo).audioTracks;
      if (this.native && native)
        Array.from(native).forEach((t, i) => (t.enabled = i === n));
    };
    const applySubs = () => {
      const supported = captions
        .map((t, i) => (t.Supported ? String(i) : ""))
        .filter(Boolean);
      Array.from(movie.textTracks)
        .filter((t) => t.kind === "subtitles" || t.kind === "captions")
        .forEach(
          (t, i) =>
            (t.mode = supported[i] === subs.value ? "showing" : "disabled"),
        );
    };
    audio.onchange = () => {
      localStorage.setItem(
        "film2gether.audio",
        languages[Number(audio.value)].Language,
      );
      applyAudio();
    };
    subs.onchange = () => {
      localStorage.setItem(
        "film2gether.subtitles",
        captions[Number(subs.value)]?.Language || "off",
      );
      applySubs();
    };
    movie.textTracks.onaddtrack = applySubs;
    movie.onloadedmetadata = () => {
      applyAudio();
      applySubs();
    };
    if (this.native) {
      const native = (movie as NativeVideo).audioTracks;
      this.nativeHandler = applyAudio;
      native?.addEventListener("addtrack", applyAudio);
      movie.src = source;
    } else if (Hls.isSupported()) {
      const h = (this.hls = new Hls({
        enableWorker: false,
        ...(growing
          ? {
              startPosition: pos,
              lowLatencyMode: false,
              liveSyncDurationCount: Math.ceil(m.Duration) + 1,
              liveMaxLatencyDurationCount: Infinity,
            }
          : {}),
        maxBufferLength: 30,
        backBufferLength: 12,
        capLevelToPlayerSize: true,
      }));
      h.on(Hls.Events.MANIFEST_PARSED, applyAudio);
      h.on(Hls.Events.AUDIO_TRACKS_UPDATED, applyAudio);
      h.on(Hls.Events.ERROR, (_, e) => {
        if (e.fatal)
          notice(
            "Movie playback stopped (" +
              e.details +
              "). Reopen the room to retry.",
          );
      });
      h.loadSource(source);
      h.attachMedia(movie);
    } else {
      notice("This browser needs native HLS or Media Source Extensions.");
    }
    applySubs();
  }
}
