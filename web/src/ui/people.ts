import { el, notice, post } from "./dom";
import type { Members } from "../call/call";

export function people(
  me: string,
  members: Members,
  refresh: () => Promise<void>,
) {
  const list = el("members");
  list.replaceChildren();
  const owner = me === "host";
  const manager = members[me]?.host;
  el("people").hidden = !members[me];
  el("count").textContent = Object.keys(members).length + " / 5";
  el("authority").textContent = owner
    ? "Co-hosts can remove guests. Removing someone changes the invite for future joins."
    : manager
      ? "You can remove guests. The owner manages the movie and invites."
      : "";
  for (const [id, person] of Object.entries(members)) {
    const row = document.createElement("div");
    const name = document.createElement("strong");
    name.textContent = person.name + (id === me ? " (you)" : "");
    const info = document.createElement("small");
    info.textContent =
      (id === "host" ? " · " : " · #" + id.slice(5) + " · ") +
      (id === "host" ? "Owner" : person.host ? "Co-host" : "Guest") +
      (!person.online ? " · Offline" : person.calling ? " · In call" : "");
    row.append(name, info);
    const actions = document.createElement("div");
    actions.className = "actions";
    const control = (label: string, action: string) => {
      const button = document.createElement("button");
      button.textContent = label;
      button.className = action;
      button.setAttribute("aria-label", label + " " + person.name);
      button.onclick = async () => {
        const detail =
          action === "remove"
            ? " They will lose access and the invite link will change. Everyone else stays."
            : action === "promote"
              ? " They will be able to remove guests."
              : "";
        if (!confirm(label + " " + person.name + "?" + detail)) return;
        button.disabled = true;
        try {
          await post("participants", { action, target: id });
          await refresh();
          notice(
            action === "remove"
              ? "Removed " +
                  person.name +
                  ". Use the new invite for future guests."
              : "Updated " + person.name + "’s role.",
          );
        } catch (e) {
          notice(String(e));
        } finally {
          button.disabled = false;
        }
      };
      actions.append(button);
    };
    if (owner && id !== "host")
      control(
        person.host ? "Revoke co-host" : "Make co-host",
        person.host ? "demote" : "promote",
      );
    if (manager && id !== "host" && (owner || !person.host))
      control("Remove", "remove");
    if (actions.childElementCount) row.append(actions);
    list.append(row);
  }
}
