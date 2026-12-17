export function el<T extends HTMLElement = HTMLElement>(id: string): T {
  return document.getElementById(id) as T;
}
export const button = (id: string) => el<HTMLButtonElement>(id);
export const input = (id: string) => el<HTMLInputElement>(id);
export const select = (id: string) => el<HTMLSelectElement>(id);
let noticeTimer = 0;
export function notice(message: string) {
  clearTimeout(noticeTimer);
  if (message)
    noticeTimer = window.setTimeout(
      () => {
        el("notice").hidden = true;
      },
      message === "Invite copied." ? 2400 : 9000,
    );
  el("notice").textContent = message;
  el("notice").hidden = !message;
}
export async function post(path: string, data: unknown) {
  const res = await fetch("/api/" + path, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  if (!res.ok) throw Error((await res.text()).trim());
  return res;
}
export function action(id: string, fn: () => void | Promise<void>) {
  button(id).onclick = async () => {
    try {
      await fn();
    } catch (e) {
      notice(e instanceof Error ? e.message : String(e));
    }
  };
}
export function time(seconds: number) {
  const s = Math.max(0, Math.floor(seconds) || 0);
  return (
    (s >= 3600 ? Math.floor(s / 3600) + ":" : "") +
    (s >= 3600
      ? String(Math.floor(s / 60) % 60).padStart(2, "0")
      : Math.floor(s / 60)) +
    ":" +
    String(s % 60).padStart(2, "0")
  );
}
export type Track = {
  Index: number;
  codec_name: string;
  Language: string;
  Title: string;
  Supported: boolean;
  Profile: string;
  pix_fmt: string;
  Width: number;
  Height: number;
  avg_frame_rate: string;
};
export type Movie = {
  Name: string;
  Duration: number;
  Video: Track;
  Audio: Track[] | null;
  Subtitles: Track[] | null;
  VideoRate: number;
  EstimatedRate: boolean;
  CopyVideo: boolean;
  Reason: string;
};
export type Session = {
  role: "host" | "guest";
  joined: boolean;
  passphrase: boolean;
  stage: string;
  delivery?: {
    playable: boolean;
    complete: boolean;
    preparedUntil: number;
    speed: number;
    holding: boolean;
    trial: boolean;
    ownerStarts: boolean;
  };
  progress: { Percent: number; ETA: number; Stage: string };
  generation: number;
  movie?: Movie;
  ice?: RTCIceServer[];
  error?: string;
  saver?: {
    Original: number;
    Reduced: number;
    Warning: string;
    Encoder: string;
  };
  saverReason?: string;
  extraBytes?: number;
  traffic?: { original: number; lite: number; mbps: number; bytes: number };
  storage?: {
    location: string;
    keep: boolean;
    active: boolean;
    estimate: number;
    quota: number;
    bookmark: number;
    note: string;
  };
  encoder?: string;
  roots?: string[];
  canPickMovie?: boolean;
  sharing?: string;
  invite?: string;
};
export const movie = el<HTMLVideoElement>("movie");
