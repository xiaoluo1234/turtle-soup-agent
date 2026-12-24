import { useGame } from "./store";
export async function copy(text: string) {
  const game = useGame();
  try {
    if (navigator.clipboard) await navigator.clipboard.writeText(text);
    else {
      const el = document.createElement("textarea");
      el.value = text;
      document.body.append(el);
      el.select();
      const ok = document.execCommand("copy");
      el.remove();
      if (!ok) throw Error();
    }
    game.notify("已复制");
  } catch {
    window.prompt("长按复制", text);
  }
}
