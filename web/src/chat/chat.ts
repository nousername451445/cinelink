import { button, el, input } from "../ui/dom";
export type Message = {
  name: string;
  text: string;
  time: number;
  role: string;
};
export class Chat {
  private unread = 0;
  constructor(send: (s: string) => void) {
    button("chat-toggle").onclick = () => this.toggle();
    button("chat-close").onclick = () => this.toggle();
    el("chat-form").onsubmit = (e) => {
      e.preventDefault();
      const msg = input("message");
      if (msg.value.trim()) {
        send(msg.value);
        msg.value = "";
      }
    };
  }
  toggle() {
    const drawer = el("chat");
    drawer.hidden = !drawer.hidden;
    button("chat-toggle").setAttribute("aria-expanded", String(!drawer.hidden));
    if (!drawer.hidden) {
      this.unread = 0;
      el("unread").hidden = true;
      input("message").focus();
    }
  }
  clear() {
    el("messages").replaceChildren();
    this.unread = 0;
    el("unread").hidden = true;
  }
  add(m: Message, unread: boolean) {
    const li = document.createElement("li"),
      b = document.createElement("b"),
      msg = document.createElement("span");
    b.textContent = m.name;
    msg.textContent = m.text;
    li.append(b, msg);
    const list = el("messages");
    list.append(li);
    while (list.children.length > 200) list.firstChild?.remove();
    list.scrollTop = list.scrollHeight;
    if (unread && el("chat").hidden) {
      el("unread").textContent = String(++this.unread);
      el("unread").hidden = false;
    }
  }
}
