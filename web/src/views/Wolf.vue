<script setup lang="ts">
import { computed, ref, onUnmounted, nextTick, onActivated } from "vue";
import { Moon, Sun, Copy, Send, Users } from "lucide-vue-next";
import { useGame } from "../store";
const store = useGame();
type Seat = {
  ID: number;
  Name: string;
  Role: string;
  Bot: boolean;
  Dead: boolean;
};
type State = {
  Me: number;
  Host: number;
  Turn: number;
  Round: number;
  Seconds: number;
  Phase: string;
  Winner: string;
  Action: string;
  Save: number;
  Targets: number[] | null;
  Seats: Seat[];
  Messages: { From: number; Text: string; Private: boolean }[] | null;
};
const invited = new URLSearchParams(location.hash.slice(1)).get("wolf");
const code = ref(invited || sessionStorage.getItem("wolf-last") || "");
const joining = ref(!!invited);
const name = ref(""),
  password = ref(""),
  draft = ref(""),
  notice = ref(""),
  offline = ref(false);
const state = ref<State>(),
  feed = ref<HTMLElement>(),
  busy = ref(false);
const me = computed(() =>
  state.value?.Seats.find((p) => p.ID === state.value?.Me),
);
const lobby = computed(() => state.value?.Phase === "等待开局");
const night = computed(() => state.value?.Phase === "夜晚");
const chat = computed(
  () =>
    !me.value?.Dead &&
    (state.value?.Phase === "白天" ||
      (night.value &&
        me.value?.Role === "狼人" &&
        state.value?.Action === "袭击")),
);
let token = sessionStorage.getItem("wolf-" + code.value) || "";
let polling = false,
  version = 0;
function reset() {
  sessionStorage.removeItem("wolf-" + code.value);
  sessionStorage.removeItem("wolf-last");
  if (location.hash.startsWith("#wolf="))
    history.replaceState(null, "", location.pathname);
  token = "";
  state.value = undefined;
  code.value = "";
  joining.value = false;
  draft.value = "";
}
async function bottom() {
  await nextTick();
  if (feed.value) feed.value.scrollTop = feed.value.scrollHeight;
}
onActivated(bottom);
async function send(kind: string, target = 0) {
  const sync = kind === "sync";
  if (busy.value || (sync && polling)) return;
  if (sync) polling = true;
  else {
    busy.value = true;
    notice.value = "";
  }
  const seq = ++version;
  try {
    const res = await fetch("/api/wolf", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      signal: AbortSignal.timeout(10000),
      body: JSON.stringify({
        kind,
        token,
        code: code.value.trim().toUpperCase(),
        name: name.value,
        password: kind === "create" ? password.value : undefined,
        turn: state.value?.Turn,
        target,
        text: kind === "chat" ? draft.value : undefined,
      }),
    });
    const raw = await res.text();
    if (seq !== version) return;
    offline.value = false;
    if (!res.ok) {
      if (token && [401, 404].includes(res.status)) reset();
      notice.value = res.status >= 500 ? "服务暂时不可用" : raw.trim();
      return;
    }
    if (kind === "leave") {
      reset();
      return;
    }
    const data = JSON.parse(raw);
    if (!token) {
      code.value = data.Code;
      token = data.Token;
      password.value = "";
      sessionStorage.setItem("wolf-" + code.value, token);
      sessionStorage.setItem("wolf-last", code.value);
    }
    const changed =
      JSON.stringify(state.value?.Messages) !==
      JSON.stringify(data.State.Messages);
    if (kind === "chat" || state.value?.Turn !== data.State.Turn)
      draft.value = "";
    state.value = data.State;
    if (changed) bottom();
  } catch {
    if (seq === version) {
      if (token) offline.value = true;
      else notice.value = "连接失败，请稍后重试";
    }
  } finally {
    if (sync) polling = false;
    else busy.value = false;
  }
}
if (token) send("sync");
const timer = setInterval(() => {
  if (token) send("sync");
}, 1500);
onUnmounted(() => clearInterval(timer));
async function invite() {
  const url = location.origin + "/#wolf=" + code.value;
  try {
    await navigator.clipboard.writeText(url);
    notice.value = "邀请链接已复制";
  } catch {
    window.prompt("复制邀请链接", url);
  }
}
function leave() {
  if (
    lobby.value ||
    state.value?.Winner ||
    window.confirm("退出后由电脑接管，无法回到本局。确定退出？")
  )
    send("leave");
}
</script>
<template>
  <section class="wolves">
    <form
      v-if="!state"
      class="welcome"
      @submit.prevent="send(joining ? 'join' : 'create')"
    >
      <div class="art"><Moon /><span>七人局　/　1–7 人联机</span></div>
      <h2>狼人杀</h2>
      <p>2 狼人 · 1 预言家 · 1 女巫 · 3 平民</p>
      <div class="tabs">
        <button
          v-for="(title, i) in ['创建房间', '加入房间']"
          type="button"
          :class="{ chosen: joining === !!i }"
          @click="
            joining = !!i;
            notice = '';
          "
        >
          {{ title }}
        </button>
      </div>
      <label
        >你的昵称<input
          required
          v-model.trim="name"
          maxlength="12"
          placeholder="输入昵称"
      /></label>
      <label v-if="joining"
        >房间码<input
          required
          v-model.trim="code"
          maxlength="10"
          placeholder="输入 10 位房间码"
      /></label>
      <label v-else-if="store.cloud"
        >房主密码<input
          required
          type="password"
          autocomplete="current-password"
          v-model="password"
          placeholder="与海龟汤房主密码相同"
      /></label>
      <button class="go" :disabled="busy">
        <Users />{{ joining ? "加入房间" : "创建房间" }}
      </button>
      <p>开局时由电脑补齐空位。单人也可以直接开始。</p>
    </form>
    <template v-else>
      <div class="bar">
        <b>狼人杀 · {{ code }}</b
        ><button v-if="lobby" @click="invite"><Copy />复制邀请</button
        ><button class="exit" :disabled="busy" @click="leave">退出</button>
      </div>
      <div class="phase" :class="{ night }">
        <component :is="night ? Moon : Sun" />
        <strong>{{
          state.Winner
            ? state.Winner + "阵营获胜"
            : lobby
              ? "等待开局 · " + state.Seats.length + "/7"
              : "第 " + state.Round + " " + state.Phase
        }}</strong>
        <span v-if="me?.Role"
          >你是{{ me.Role }}{{ me.Dead ? " · 已出局" : "" }}</span
        >
        <span class="exit" v-if="!state.Winner && !lobby"
          >{{ state.Seconds }} 秒</span
        >
      </div>
      <div class="seats">
        <div
          v-for="p in state.Seats"
          :key="p.ID"
          :class="{ dead: p.Dead, mine: p.ID === state.Me }"
        >
          <b>{{ p.ID }} · {{ p.Name }}</b>
          <small
            >{{ p.Dead ? "出局 " : ""
            }}{{
              p.Role || (p.ID === state.Host ? "房主" : p.Bot ? "电脑" : "玩家")
            }}</small
          >
        </div>
      </div>
      <div v-if="lobby" class="rules">
        <h2>等待好友入座</h2>
        <p>
          分享邀请链接或房间码。房主开始后，电脑将补齐剩余
          {{ 7 - state.Seats.length }} 个座位。
        </p>
      </div>
      <div v-else class="log" ref="feed">
        <p
          v-for="(m, i) in state.Messages"
          :key="i"
          :class="{ secret: m.Private, system: !m.From }"
        >
          <b v-if="m.From"
            >{{ m.From }} 号 ·
            {{ state.Seats.find((p) => p.ID === m.From)?.Name }}　</b
          >{{ m.Private ? "[私密] " : "" }}{{ m.Text }}
        </p>
      </div>
      <div class="controls">
        <template v-if="lobby || state.Winner">
          <button
            v-if="state.Host === state.Me"
            class="go"
            :disabled="busy"
            @click="send('start')"
          >
            {{ lobby ? "开始游戏" : "再来一局" }}
          </button>
          <p v-else>等待房主开局</p>
        </template>
        <template v-else>
          <form v-if="chat" @submit.prevent="send('chat')">
            <input
              maxlength="180"
              v-model="draft"
              :placeholder="night ? '仅狼队可见' : '参与讨论，投票后仍可发言'"
            /><button :disabled="busy || !draft.trim()" aria-label="发送">
              <Send />
            </button>
          </form>
          <div v-if="state.Action" class="choices">
            <b
              >{{ state.Action
              }}{{ state.Save ? " · " + state.Save + " 号遇袭" : "" }}</b
            >
            <button
              v-for="t in state.Targets"
              :key="t"
              :disabled="busy"
              @click="send('act', t)"
            >
              {{
                t === -1
                  ? "救人"
                  : t === 0
                    ? night
                      ? "不用药"
                      : "弃票"
                    : (state.Action === "用药" ? "毒 " : "") + t + " 号"
              }}
            </button>
          </div>
          <p v-else>
            {{
              me?.Dead
                ? "已出局，可继续观战"
                : night
                  ? "夜间行动中，请等待天亮"
                  : "已投票，等待其他玩家"
            }}
          </p>
        </template>
      </div>
    </template>
    <p v-if="offline || notice" role="alert">
      {{ offline ? "连接中断，正在重连…" : notice }}
    </p>
    <details>
      <summary>玩法说明</summary>
      <p>
        好人投出所有狼人获胜。存活狼人达到存活人数的一半时狼队获胜。白天讨论后点击号码投票，提交后不可更改，平票无人出局。
      </p>
      <p>
        夜里狼人选择袭击目标，两名真人狼人意见不同时随机取一票，电脑狼跟随真人。预言家每夜查验一人。女巫有解药和毒药各一瓶，每晚限用一瓶，可自救。夜间超时自动袭击或查验，默认不用药，白天超时弃票。切换会话后计时继续。
      </p>
    </details>
  </section>
</template>
<style scoped>
.wolves {
  flex: 1;
  min-height: 0;
  overflow: auto;
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px clamp(12px, 3vw, 42px);
  color: #30374b;
}
.welcome,
.rules {
  width: min(100%, 420px);
  margin: auto;
  display: grid;
  gap: 14px;
}
.art,
.bar,
.phase,
.controls form,
.choices,
.tabs {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.art {
  color: #6256ae;
  font-weight: 600;
}
.art svg {
  width: 36px;
  height: 36px;
  fill: #e6e3ff;
}
h2 {
  font-size: 24px;
}
p,
details,
small {
  color: #687187;
}
button {
  padding: 7px 11px;
}
.tabs,
.seats > div,
.phase {
  background: #f3f5fa;
  border-radius: 10px;
  padding: 5px;
}
.tabs button {
  flex: 1;
}
.chosen,
.choices button {
  background: white;
  color: #5147ab;
  box-shadow: 0 1px 5px #27396420;
}
input {
  border: 1px solid #d9deeb;
  padding: 10px;
  border-radius: 8px;
  margin-top: 5px;
}
input:focus {
  border-color: #7165d2;
}
.go,
.go:hover:not(:disabled) {
  background: #5449b6;
  color: white;
  padding: 11px;
  width: 100%;
}
.exit {
  margin-left: auto;
}
.phase {
  padding: 12px;
  background: #fff4de;
  color: #815914;
}
.night {
  color: white;
  background: #303258;
}
.seats {
  display: grid;
  grid-template-columns: repeat(7, minmax(0, 1fr));
  gap: 6px;
}
.seats > div {
  padding: 8px;
}
.seats b {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.seats .mine {
  box-shadow: inset 0 0 0 1px #7062ca;
  color: #5147ab;
}
.dead {
  opacity: 0.55;
  text-decoration: line-through;
}
.log {
  flex: 1;
  overflow: auto;
  min-height: 116px;
  overflow-wrap: anywhere;
}
.log p {
  padding: 6px 0;
  color: #333c51;
}
.log .system {
  color: #637087;
  font-size: 13px;
}
.log .secret,
[role="alert"] {
  color: #6551c0;
  background: #f4f0ff;
  padding: 7px;
}
.controls {
  display: grid;
  gap: 10px;
  border-top: 1px solid #edf0f6;
  padding-top: 10px;
}
.controls input {
  flex: 1;
  margin: 0;
}
.choices button {
  border: 1px solid #dedaf8;
}
summary {
  cursor: pointer;
}
@media (max-width: 700px) {
  .seats {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
  .wolves {
    gap: 9px;
    padding: 10px;
    font-size: 13px;
  }
  .bar,
  .choices {
    gap: 5px;
  }
  .choices button {
    padding: 6px 9px;
  }
}
</style>
