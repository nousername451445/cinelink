import { movie, notice } from "../ui/dom";
import {
  addSample,
  bufferedAhead,
  canRelease,
  correction,
  expected,
  offset,
  sample,
  type Sample,
  type State,
} from "./math";
export type Wire = { type: string; v: number; [key: string]: unknown };
const clock = () => performance.timeOrigin + performance.now();
export class Sync {
  state: State | null = null;
  private socket?: WebSocket;
  private samples: Sample[] = [];
  private ack = -1;
  private sought = -1;
  private stallVersion = -1;
  private stalledSince = 0;
  private failures = 0;
  private stopped = false;
  private pendingPlay = false;
  private tickID: number;
  private startID = 0;
  private timers: number[] = [];
  constructor(
    private event: (msg: Wire) => void,
    private status: (s: string) => void,
    private join: number,
  ) {
    this.connect();
    this.tickID = window.setInterval(() => this.tick(), 500);
  }
  send(type: string, fields: Record<string, unknown> = {}) {
    if (this.socket?.readyState === WebSocket.OPEN)
      this.socket.send(JSON.stringify({ v: 1, type, ...fields }));
  }
  private connect() {
    if (this.stopped) return;
    const sock = new WebSocket(
      (location.protocol === "https:" ? "wss://" : "ws://") +
        location.host +
        "/ws?join=" +
        this.join,
    );
    this.socket = sock;
    sock.onopen = () => {
      this.samples = [];
      // A socket can briefly open then drop. Reset backoff only once stable.
      this.timers.push(
        window.setTimeout(() => {
          this.failures = 0;
        }, 10000),
      );
      for (let i = 0; i < 5; i++)
        this.timers.push(
          window.setTimeout(() => this.send("ping", { t0: clock() }), 200 * i),
        );
      this.timers.push(
        window.setInterval(() => this.send("ping", { t0: clock() }), 2000),
      );
    };
    sock.onmessage = ({ data }) => {
      if (this.stopped || this.socket !== sock) return;
      const m: Wire = JSON.parse(data);
      if (m.v !== 1) return;
      if (m.type === "pong") {
        this.samples = addSample(
          this.samples,
          sample(Number(m.t0), Number(m.t1), Number(m.t2), clock()),
        );
        return;
      }
      if (m.type === "state") {
        this.apply(m.state as State);
      }
      this.event(m);
    };
    sock.onclose = ({ code }) => {
      if (this.stopped || this.socket !== sock) return;
      this.clearTimers();
      this.state = null;
      movie.pause();
      movie.playbackRate = 1;
      if (code === 4001) {
        this.close();
        this.event({ type: "superseded", v: 1 });
        return;
      }
      this.status("Reconnecting…");
      this.event({ type: "offline", v: 1 });
      this.timers.push(
        window.setTimeout(
          () => this.connect(),
          Math.min(10000, 500 * 2 ** Math.min(6, this.failures++)) *
            (0.8 + Math.random() * 0.2),
        ),
      );
    };
  }
  private clearTimers() {
    clearTimeout(this.startID);
    for (const id of this.timers) clearTimeout(id);
    this.timers = [];
  }
  close() {
    this.stopped = true;
    clearInterval(this.tickID);
    this.clearTimers();
    this.socket?.close();
  }
  command(action: string, mediaTime?: number) {
    this.send("command", { action, mediaTime });
  }
  toggle() {
    this.command(
      this.state?.preparing || this.state?.status === "playing"
        ? "pause"
        : "play",
    );
  }
  private apply(s: State) {
    this.state = s;
    clearTimeout(this.startID);
    this.ack = -1;
    this.sought = -1;
    this.stalledSince = 0;
    movie.playbackRate = 1;
    if (s.status !== "playing") {
      movie.pause();
      this.tick();
      return;
    }
    this.startID = window.setTimeout(
      () => {
        if (this.state === s) this.play();
      },
      Math.max(0, s.serverTime - this.now()),
    );
  }
  private now() {
    return clock() + offset(this.samples);
  }
  private play() {
    if (this.pendingPlay || !movie.paused || !movie.currentSrc) return;
    this.pendingPlay = true;
    void movie
      .play()
      .catch((e) => {
        if (e.name === "NotAllowedError") {
          this.command("pause");
          notice("Click Play to enable movie audio in this browser.");
        }
      })
      .finally(() => {
        this.pendingPlay = false;
      });
  }
  private tick() {
    const s = this.state;
    if (
      !s ||
      s.preparing ||
      !movie.currentSrc ||
      movie.readyState < 1 ||
      (s.window ?? 0) !== Number(movie.dataset.window ?? 0)
    )
      return;
    const offset = s.offset ?? 0;
    // Do not acknowledge a seek at a stale EVENT playlist edge.
    if (s.status === "waiting" && s.mediaTime - offset > movie.duration + 0.12)
      return;
    const dest = Math.max(
      0,
      Math.min(movie.duration, expected(s, this.now()) - offset),
    );
    if (!Number.isFinite(dest)) return;
    if (s.status !== "playing") {
      if (this.sought !== s.version && !movie.seeking) {
        this.sought = s.version;
        if (Math.abs(movie.currentTime - dest) > 0.04) movie.currentTime = dest;
      }
      if (
        s.status === "waiting" &&
        this.samples.length &&
        this.ack !== s.version &&
        !movie.seeking &&
        Math.abs(movie.currentTime - dest) < 0.12 &&
        canRelease(
          movie.readyState,
          bufferedAhead(movie.buffered, movie.currentTime),
          dest,
          movie.duration,
        )
      ) {
        this.ack = s.version;
        this.send("ready", { version: s.version });
      }
      return;
    }
    if (this.now() < s.serverTime) return;
    const buffering = movie.seeking || movie.readyState < 3;
    if (buffering) {
      movie.playbackRate = 1;
      if (!this.stalledSince) this.stalledSince = clock();
      if (clock() - this.stalledSince >= 1000) this.stall();
      return;
    }
    this.stalledSince = 0;
    this.play();
    const rate = correction(
      dest - movie.currentTime,
      movie.playbackRate !== 1,
      true,
    );
    if (rate === "seek") this.stall();
    else movie.playbackRate = rate;
  }
  private stall() {
    if (this.state && this.stallVersion !== this.state.version) {
      this.stallVersion = this.state.version;
      this.send("stall", { version: this.state.version });
    }
  }
}
