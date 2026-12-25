import { defineStore } from "pinia";
import { ref } from "vue";

export type EventItem = {
  Kind: string;
  Name: string;
  Text: string;
  At: number;
};
export type View = {
  Code: string;
  Host: string;
  Title: string;
  Surface: string;
  Busy: string;
  Phase: string;
  Winner: string;
  Ranking?: {
    ID: string;
    Name: string;
    Rank: number;
    Total: number;
    Value: number;
    Best: number;
    Precision: number;
    Hits: number;
    Questions: number;
    Attempts: number;
  }[];
  Players: { ID: string; Name: string; Online: boolean }[];
  Clues: { Question: string; Name: string }[] | null;
  Events: EventItem[];
  Limit: number;
  Hints: number;
  Questions: number;
  Attempts: number;
  Round: number;
  Started: number;
  Ended: number;
};

export const useGame = defineStore("game", () => {
  const cloud = import.meta.env.VITE_PUBLIC_GAME === "true";
  const password = ref("");
  const invite = ref(
    new URLSearchParams(location.hash.slice(1)).get("invite") || "",
  );
  const draft = ref("");
  let sent = "";
  const room = ref<View>(),
    id = ref(""),
    notice = ref(""),
    status = ref("idle");
  const name = ref(localStorage.getItem("soup-name") || "");
  const code = ref(location.pathname.match(/^\/room\/(\d{6})$/)?.[1] || "");
  const joining = ref(!!code.value);
  let ws: WebSocket | undefined,
    retry = 0,
    timer = 0,
    alert = 0;
  function notify(text: string) {
    notice.value = text;
    clearTimeout(alert);
    alert = window.setTimeout(() => (notice.value = ""), 3500);
  }
  function connect(resume = false) {
    if (status.value === "connecting" || status.value === "online") return;
    const token = resume ? sessionStorage.getItem("soup-" + code.value) : "";
    if (!token && !name.value.trim()) {
      notify("先给自己取个昵称吧");
      return;
    }
    if (joining.value && !/^\d{6}$/.test(code.value)) {
      notify("请输入 6 位房间号");
      return;
    }
    clearTimeout(timer);
    status.value = "connecting";
    const socket = new WebSocket(
      (location.protocol === "https:" ? "wss://" : "ws://") +
        location.host +
        "/ws",
    );
    ws = socket;
    socket.onopen = () =>
      socket.send(
        JSON.stringify({
          kind: joining.value ? "join" : "create",
          name: name.value.trim(),
          code: code.value,
          token: token || "",
          password: joining.value ? "" : password.value,
          invite: joining.value ? invite.value : "",
        }),
      );
    socket.onmessage = (e) => {
      if (ws !== socket) return;
      const data = JSON.parse(e.data);
      if (data.replaced) {
        ws = undefined;
        status.value = "idle";
        room.value = undefined;
        sessionStorage.removeItem("soup-" + code.value);
        notify("此座位已在其他页面打开");
        return;
      }
      if (data.accepted) {
        if (sent === draft.value) draft.value = "";
        sent = "";
        return;
      }
      if (data.error) {
        notify(data.error);
        if (status.value !== "online") {
          if (resume) sessionStorage.removeItem("soup-" + code.value);
          room.value = undefined;
          status.value = "idle";
          ws = undefined;
          socket.close();
        }
        return;
      }
      if (data.token) {
        password.value = "";
        invite.value = data.invite || "";
        code.value = data.code;
        id.value = data.id;
        joining.value = true;
        localStorage.setItem("soup-name", name.value.trim());
        sessionStorage.setItem("soup-" + code.value, data.token);
        history.replaceState(
          null,
          "",
          "/room/" +
            code.value +
            (invite.value ? "#invite=" + invite.value : ""),
        );
        status.value = "online";
        retry = 0;
      }
      if (data.state) room.value = data.state;
    };
    socket.onclose = () => {
      if (ws !== socket) return;
      if (!room.value && !resume) {
        status.value = "idle";
        notify("连接失败，请检查游戏服务");
        return;
      }
      status.value = "retry";
      if (retry++ >= 8) {
        notify("连接已断开，请刷新页面重试");
        return;
      }
      timer = window.setTimeout(
        () => connect(true),
        Math.min(1000 * retry, 5000),
      );
    };
  }
  function send(
    kind: string,
    text = "",
    options: Record<string, string | boolean> = {},
  ) {
    if (ws?.readyState !== WebSocket.OPEN) {
      notify("正在重新连接");
      return false;
    }
    if (text) sent = draft.value;
    ws.send(JSON.stringify({ kind, text, ...options }));
    return true;
  }
  function leave() {
    clearTimeout(timer);
    if (ws?.readyState === WebSocket.OPEN) send("leave");
    ws?.close();
    ws = undefined;
    sessionStorage.removeItem("soup-" + code.value);
    status.value = "idle";
    room.value = undefined;
    id.value = "";
    code.value = "";
    invite.value = "";
    joining.value = false;
    retry = 0;
    history.replaceState(null, "", "/");
  }
  if (code.value && sessionStorage.getItem("soup-" + code.value)) connect(true);
  return {
    cloud,
    password,
    invite,
    draft,
    room,
    code,
    id,
    joining,
    name,
    notice,
    status,
    connect,
    send,
    notify,
    leave,
  };
});
