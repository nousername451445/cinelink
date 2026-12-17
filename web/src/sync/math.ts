export interface State {
  window?: number;
  offset?: number;
  preparing?: boolean;
  status: "playing" | "waiting" | "paused";
  mediaTime: number;
  serverTime: number;
  version: number;
}
export const sample = (t0: number, t1: number, t2: number, t3: number) => ({
  rtt: t3 - t0 - (t2 - t1),
  offset: (t1 - t0 + (t2 - t3)) / 2,
});
export type Sample = ReturnType<typeof sample>;
export function addSample(window: Sample[], s: Sample) {
  return [...window, s].slice(-8);
}
export function offset(window: Sample[]) {
  return window.reduce((a, b) => (a.rtt < b.rtt ? a : b), {
    rtt: Infinity,
    offset: 0,
  }).offset;
}
export function expected(s: State, now: number) {
  return (
    s.mediaTime +
    (s.status === "playing" ? Math.max(0, now - s.serverTime) / 1000 : 0)
  );
}
export function correction(
  drift: number,
  nudging: boolean,
  playing: boolean,
): number | "seek" {
  if (!playing) return 1;
  const distance = Math.abs(drift);
  if (distance > 1.5) return "seek";
  if (distance < (nudging ? 0.1 : 0.3)) return 1;
  return drift > 0 ? 1.04 : 0.96;
}
export function bufferedAhead(ranges: TimeRanges, pos: number) {
  for (let i = 0; i < ranges.length; i++)
    if (
      ranges.start(i) <= pos + (pos < 0.12 ? 0.12 : 0.03) &&
      ranges.end(i) >= pos
    )
      return ranges.end(i) - pos;
  return 0;
}
export function canRelease(
  readyState: number,
  ahead: number,
  time: number,
  end: number,
) {
  return (
    Number.isFinite(end) &&
    ((end - time <= 0.08 && readyState >= 2) ||
      (readyState >= 3 && ahead + 0.06 >= Math.min(5, end - time)))
  );
}
