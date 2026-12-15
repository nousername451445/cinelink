import { el, movie } from "./dom";

export function controls() {
  const screen = el("screen");
  const passive = { passive: true };
  let timer = 0,
    last = -100,
    keyboard = false;
  const idle = () => screen.classList.contains("idle");
  function hide() {
    if (
      movie.paused ||
      movie.seeking ||
      movie.readyState < 3 ||
      !el("settings").hidden ||
      !el("chat").hidden ||
      screen.querySelector("button:active, input:active") ||
      (keyboard &&
        document.activeElement?.closest("#controls,#call,#center-play,#pipbar"))
    )
      return;
    screen.classList.add("idle");
  }
  function wake() {
    screen.classList.remove("idle");
    clearTimeout(timer);
    timer = window.setTimeout(hide, 3000);
  }
  screen.addEventListener(
    "pointermove",
    (e) => {
      if (!idle() && e.timeStamp - last < 100) return;
      last = e.timeStamp;
      wake();
    },
    passive,
  );
  document.addEventListener(
    "pointerdown",
    () => {
      keyboard = false;
      wake();
    },
    passive,
  );
  document.addEventListener(
    "keydown",
    () => {
      keyboard = true;
      wake();
    },
    passive,
  );
  for (const name of [
    "touchstart",
    "pointerup",
    "pointercancel",
    "focusin",
    "focusout",
  ])
    document.addEventListener(name, wake, passive);
  for (const name of [
    "playing",
    "pause",
    "waiting",
    "seeking",
    "seeked",
    "canplay",
  ])
    movie.addEventListener(name, wake, passive);
  return { wake, hide, idle };
}
