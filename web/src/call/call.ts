import { action, button, el, notice } from "../ui/dom";
type Signal = {
  description?: RTCSessionDescriptionInit;
  candidate?: RTCIceCandidateInit;
};
export type Members = Record<
  string,
  { name: string; online: boolean; host: boolean; calling: boolean }
>;
export class Call {
  private local?: MediaStream;
  private audioOnly = false;
  private closed = false;
  private links = new Map<string, Link>();
  constructor(
    private ice: RTCIceServer[],
    private send: (to: string, s: Signal) => void,
    private active: (on: boolean) => void,
  ) {
    action("call-btn", async () => {
      if (this.local) {
        this.leave();
        return;
      }
      if (!navigator.mediaDevices) {
        notice("Calling needs HTTPS or a localhost address.");
        return;
      }
      this.audioOnly = el<HTMLInputElement>("voice-first-check").checked;
      try {
        const stream = await navigator.mediaDevices.getUserMedia({
          audio: {
            echoCancellation: true,
            noiseSuppression: true,
            autoGainControl: true,
          },
          video: this.audioOnly
            ? false
            : {
                width: { ideal: 640 },
                height: { ideal: 360 },
                frameRate: { ideal: 24, max: 24 },
              },
        });
        if (this.closed) {
          stream.getTracks().forEach((t) => t.stop());
          return;
        }
        this.local = stream;
        this.active(true);
      } catch {
        notice(
          "Camera or microphone unavailable. You can still watch and chat, or choose audio only in Settings and retry.",
        );
        return;
      }
      await this.attach();
      this.labels();
    });
    action("mic", () => {
      const track = this.local?.getAudioTracks()[0];
      if (track) track.enabled = !track.enabled;
      this.labels();
    });
    action("cam", async () => {
      const track = this.local?.getVideoTracks()[0];
      if (track) {
        track.enabled = !track.enabled;
        await this.attach();
      }
      this.labels();
    });
    action("audio-only", async () => {
      this.audioOnly = !this.audioOnly;
      if (
        !this.audioOnly &&
        this.local &&
        !this.local.getVideoTracks().length
      ) {
        try {
          const cam = await navigator.mediaDevices.getUserMedia({
            video: {
              width: { ideal: 640 },
              height: { ideal: 360 },
              frameRate: { ideal: 24, max: 24 },
            },
          });
          if (!this.local || this.closed) {
            cam.getTracks().forEach((t) => t.stop());
            return;
          }
          for (const t of cam.getVideoTracks()) this.local.addTrack(t);
        } catch {
          this.audioOnly = true;
        }
      }
      await this.attach();
      this.labels();
    });
    this.labels();
  }
  private labels() {
    const mic = this.local?.getAudioTracks()[0],
      cam = this.local?.getVideoTracks()[0];
    const label = (id: string, title: string, on: boolean) => {
      const b = button(id);
      b.title = title;
      b.setAttribute("aria-label", title);
      b.dataset.state = on ? "on" : "off";
    };
    el("call").classList.toggle("joined", !!this.local);
    el("voice-first").hidden = !!this.local;
    label("call-btn", this.local ? "Leave call" : "Join call", !!this.local);
    button("mic").disabled = !mic;
    label("mic", mic?.enabled ? "Mute mic" : "Unmute mic", !mic?.enabled);
    button("cam").disabled = !cam || this.audioOnly;
    label(
      "cam",
      cam?.enabled && !this.audioOnly ? "Camera off" : "Camera on",
      !cam?.enabled || this.audioOnly,
    );
    button("audio-only").setAttribute("aria-pressed", String(this.audioOnly));
    label(
      "audio-only",
      this.audioOnly ? "Turn off audio only" : "Audio only",
      this.audioOnly,
    );
    el("call-status").textContent = this.local
      ? "Call enabled · " +
        (this.audioOnly ? "audio only" : "camera and microphone")
      : "Camera and microphone are off.";
  }

  private async attach() {
    await Promise.all([...this.links.values()].map((link) => link.attach()));
  }
  private leave() {
    this.local?.getTracks().forEach((t) => t.stop());
    this.local = undefined;
    this.active(false);
    this.sync("", {});
    this.labels();
  }
  close() {
    this.closed = true;
    this.leave();
  }
  reconnect() {
    if (this.local) this.active(true);
  }
  signal(from: string, s: Signal) {
    this.links.get(from)?.signal(s);
  }
  private title() {
    el("call-title").textContent = [...this.links.values()].some(
      (l) => l.relayed,
    )
      ? "Call · relayed"
      : "Call controls";
  }
  sync(me: string, members: Members) {
    const others = Object.keys(members).filter(
      (id) =>
        id !== me && members[id].calling && this.local && members[me]?.calling,
    );
    const first = el<HTMLVideoElement>("remote");
    for (const [id, link] of this.links) {
      if (others.includes(id)) continue;
      link.close();
      if (link.remote === first) first.hidden = true;
      else link.remote.remove();
      this.links.delete(id);
    }
    for (const id of others) {
      if (this.links.has(id)) continue;
      const video = [...this.links.values()].some((l) => l.remote === first)
        ? document.createElement("video")
        : first;
      video.autoplay = true;
      video.playsInline = true;
      video.hidden = false;
      video.volume = first.volume;
      video.setAttribute("aria-label", members[id].name + " video");
      el("videos").append(video);
      const link = new Link(
        me > id,
        this.ice,
        (s) => this.send(id, s),
        video,
        () => this.local,
        () => this.audioOnly,
        () => this.title(),
      );
      this.links.set(id, link);
      link.start();
    }
    el("pip").hidden = !others.length;
    el("videos").classList.toggle("group", others.length > 1);
    el("partner").textContent =
      others.length > 1
        ? others.length + " in call with you"
        : members[others[0]]?.name || "";
    this.title();
  }
}
class Link {
  relayed = false;
  constructor(
    private polite: boolean,
    private ice: RTCIceServer[],
    private send: (s: Signal) => void,
    readonly remote: HTMLVideoElement,
    private local: () => MediaStream | undefined,
    private audioOnly: () => boolean,
    private update: () => void,
  ) {}
  private pc?: RTCPeerConnection;
  private makingOffer = false;
  private ignoreOffer = false;
  private settingAnswer = false;
  private pending: RTCIceCandidateInit[] = [];
  private chain = Promise.resolve();
  private stats?: number;
  async attach() {
    for (const t of this.pc?.getTransceivers() || []) {
      const kind = t.receiver.track.kind;
      const track = this.local()
        ?.getTracks()
        .find((tr) => tr.kind === kind);
      await t.sender.replaceTrack(
        track && (kind === "audio" || (!this.audioOnly() && track.enabled))
          ? track
          : null,
      );
      if (!track || !t.sender.track) continue;
      const p = t.sender.getParameters();
      if (p.encodings?.length) {
        for (const encoding of p.encodings)
          encoding.maxBitrate = kind === "video" ? 600000 : 32000;
        await t.sender.setParameters(p).catch(() => {
          /* Safari may defer parameters until negotiation finishes. */
        });
      }
    }
  }
  close() {
    clearInterval(this.stats);
    this.pc?.close();
    this.pc = undefined;
    this.remote.srcObject = null;
  }
  start() {
    const pc = (this.pc = new RTCPeerConnection({ iceServers: this.ice }));
    const stream = new MediaStream();
    this.remote.srcObject = stream;
    pc.ontrack = (e) => {
      stream.addTrack(e.track);
      if (this.pc !== pc) return;
      void this.remote.play().catch(() => {});
    };
    pc.onicecandidate = (e) => {
      if (e.candidate && this.pc === pc)
        this.send({ candidate: e.candidate.toJSON() });
    };
    pc.onnegotiationneeded = async () => {
      try {
        this.makingOffer = true;
        await pc.setLocalDescription();
        if (this.pc === pc)
          this.send({ description: pc.localDescription!.toJSON() });
      } catch {
        if (this.pc === pc)
          notice("Call negotiation interrupted. Reconnecting to your partner.");
      } finally {
        this.makingOffer = false;
      }
    };
    pc.onconnectionstatechange = () => {
      if (pc.connectionState === "failed" && !this.polite) pc.restartIce();
    };
    if (!this.polite) {
      pc.addTransceiver("audio", { direction: "sendrecv" });
      pc.addTransceiver("video", { direction: "sendrecv" });
    }
    this.stats = window.setInterval(async () => {
      if (pc.connectionState !== "connected") return;
      const stats = await pc.getStats().catch(() => null);
      if (!stats || this.pc !== pc) return;
      let pair: RTCStats | undefined;
      stats.forEach((v) => {
        if (v.type === "transport" && v.selectedCandidatePairId)
          pair = stats.get(v.selectedCandidatePairId);
        else if (
          !pair &&
          v.type === "candidate-pair" &&
          v.nominated &&
          v.state === "succeeded"
        )
          pair = v;
      });
      const p = pair as
        { localCandidateId?: string; remoteCandidateId?: string } | undefined;
      const relayed = [p?.localCandidateId, p?.remoteCandidateId].some(
        (id) => id && stats.get(id)?.candidateType === "relay",
      );
      this.relayed = relayed;
      this.update();
    }, 2500);
  }
  signal(s: Signal) {
    const pc = this.pc;
    if (!pc) return;
    this.chain = this.chain
      .then(async () => {
        if (pc !== this.pc) return;
        if (s.description) {
          const offer = s.description.type === "offer";
          const ready =
            !this.makingOffer &&
            (pc.signalingState === "stable" || this.settingAnswer);
          this.ignoreOffer = !this.polite && offer && !ready;
          if (this.ignoreOffer) return;
          this.settingAnswer = s.description.type === "answer";
          await pc.setRemoteDescription(s.description);
          this.settingAnswer = false;
          for (const c of this.pending.splice(0)) await pc.addIceCandidate(c);
          if (offer) {
            for (const t of pc.getTransceivers()) t.direction = "sendrecv";
            await pc.setLocalDescription();
            if (this.pc === pc)
              this.send({ description: pc.localDescription!.toJSON() });
          }
          await this.attach();
        } else if (s.candidate && !this.ignoreOffer) {
          if (pc.remoteDescription) await pc.addIceCandidate(s.candidate);
          else this.pending.push(s.candidate);
        }
      })
      .catch(() => {
        if (pc === this.pc && !this.ignoreOffer)
          el("call-status").textContent =
            "Call interrupted. Waiting for a connection.";
      });
  }
}
