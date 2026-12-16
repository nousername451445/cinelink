export function preference(storage: Storage, track: "audio" | "subtitles") {
  const current = "film2gether." + track;
  const legacy = "cinelink." + track;
  try {
    const value = storage.getItem(current);
    if (value !== null) return value;
    const old = storage.getItem(legacy);
    if (old !== null) {
      storage.setItem(current, old);
      storage.removeItem(legacy);
    }
    return old;
  } catch {
    return null;
  }
}
