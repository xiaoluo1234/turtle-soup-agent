<script setup lang="ts">
import { computed, onUnmounted, ref, shallowRef } from "vue";
import {
  Pencil,
  Spade,
  Copy,
  LogOut,
  Eraser,
  Trash2,
  Users,
} from "lucide-vue-next";
import { useGame } from "../store";
const props = defineProps<{ game: "draw" | "cards" }>();
const draw = props.game === "draw";
const store = useGame();
type DrawLevel = { Name: string; Topic: string; Guess: number; Artist: number };
type State = {
  Levels?: DrawLevel[];
  Level?: DrawLevel;
  Phase: string;
  Me: number;
  Names: string[];
  Scores: number[];
  Counts: number[];
  Turn: number;
  Round: number;
  Lord: number;
  Code: string;
  Word: string;
  Letters: number;
  Result: string;
  Last: number[];
  By: number;
  Bottom: number[];
  Hand: number[];
  Hint: number[];
  Bid: number;
  Log: string[];
};
type Stroke = { Color: number; Width: number; Points: number[][] };
const room = shallowRef<State>();
const name = ref(store.name),
  code = ref(""),
  password = ref(""),
  joining = ref(false),
  busy = ref(false),
  notice = ref(""),
  guess = ref(""),
  selected = ref<number[]>([]);
const mine = computed(() => room.value?.Me === room.value?.Turn);
let socket: WebSocket | undefined;
function send(kind: string, fields: object = {}) {
  if (socket?.readyState === WebSocket.OPEN)
    socket.send(JSON.stringify({ kind, ...fields }));
}
function connect() {
  if (busy.value) return;
  busy.value = true;
  notice.value = "";
  const ws = (socket = new WebSocket(
    (location.protocol === "https:" ? "wss://" : "ws://") +
      location.host +
      "/ws?game=" +
      props.game,
  ));
  ws.onopen = () =>
    send(joining.value ? "join" : "create", {
      name: name.value,
      code: code.value,
      password: joining.value ? "" : password.value,
    });
  ws.onmessage = (e) => {
    if (socket !== ws) return;
    const data = JSON.parse(e.data);
    if (data.Error) {
      notice.value = data.Error;
      return;
    }
    if (data.Stroke) {
      paint(data.Stroke);
      return;
    }
    if (data.Clear) {
      canvas.value?.getContext("2d")?.clearRect(0, 0, 800, 450);
      return;
    }
    if (data.Round !== room.value?.Round) {
      guess.value = "";
      points = [];
    }
    room.value = data;
    busy.value = false;
    password.value = "";
    notice.value = "";
    selected.value = [];
  };
  ws.onclose = () => {
    if (socket !== ws) return;
    busy.value = false;
    room.value = undefined;
    notice.value ||= "连接已断开，请重新进入房间";
  };
}
function leave() {
  socket?.close();
  socket = undefined;
  room.value = undefined;
  busy.value = false;
  notice.value = "";
  points = [];
}
onUnmounted(leave);
async function copyCode() {
  if (!room.value) return;
  try {
    await navigator.clipboard.writeText(room.value.Code);
    notice.value = "房间码已复制";
  } catch {
    window.prompt("请复制房间码", room.value.Code);
  }
}
const palette = [
  "#252b39",
  "#ef5252",
  "#ffad1e",
  "#15ad76",
  "#3370ff",
  "#9155db",
  "#ffffff",
];
const canvas = ref<HTMLCanvasElement>(),
  color = ref(0),
  width = ref(5);
let points: number[][] = [];
function paint(s: Stroke) {
  const ctx = canvas.value?.getContext("2d");
  if (!ctx) return;
  ctx.lineWidth = s.Width;
  ctx.strokeStyle = palette[s.Color];
  ctx.lineCap = "round";
  ctx.lineJoin = "round";
  ctx.beginPath();
  const [x, y] = s.Points[0];
  ctx.moveTo(x, y);
  ctx.lineTo(x + 0.01, y);
  for (const [a, b] of s.Points) ctx.lineTo(a, b);
  ctx.stroke();
}
function flush() {
  if (!points.length) return;
  send("stroke", {
    Stroke: {
      Color: color.value,
      Width: color.value === 6 ? 28 : width.value,
      Points: points,
    },
  });
  points = [];
}
function move(e: PointerEvent) {
  const el = canvas.value;
  if (
    !el?.hasPointerCapture(e.pointerId) ||
    !mine.value ||
    room.value?.Phase !== "draw"
  )
    return;
  const r = el.getBoundingClientRect();
  points.push([
    Math.max(
      0,
      Math.min(800, Math.round(((e.clientX - r.left) * 800) / r.width)),
    ),
    Math.max(
      0,
      Math.min(450, Math.round(((e.clientY - r.top) * 450) / r.height)),
    ),
  ]);
  if (points.length === 1 || points.length >= 5) {
    const last = points.at(-1)!;
    flush();
    points = [last];
  }
}
function down(e: PointerEvent) {
  if (!mine.value || room.value?.Phase !== "draw" || !e.isPrimary) return;
  canvas.value?.setPointerCapture(e.pointerId);
  move(e);
}
const label = (c: number) =>
  c >= 52
    ? ["小王", "大王"][c - 52]
    : ["3", "4", "5", "6", "7", "8", "9", "10", "J", "Q", "K", "A", "2"][
        Math.floor(c / 4)
      ];
const suit = (c: number) => (c < 52 ? "♠♥♣♦"[c % 4] : "");
function select(c: number) {
  selected.value = selected.value.includes(c)
    ? selected.value.filter((x) => x !== c)
    : [...selected.value, c];
}
</script>
<template>
  <main class="arcade" :class="{ drawing: draw }">
    <div v-if="!room" class="launch">
      <div class="sender">
        <component :is="draw ? Pencil : Spade" />
        {{ draw ? "白板" : "策略" }}助手 <small>机器人</small>
      </div>
      <form class="panel" @submit.prevent="connect">
        <div class="intro-card">
          <h2>{{ draw ? "你画我猜" : "斗地主" }}</h2>
          <p>
            <Users /> {{ draw ? "2–8 人 · 轮流作画" : "1–3 人 · 电脑补位" }}
          </p>
          <component :is="draw ? Pencil : Spade" />
        </div>
        <div class="fields">
          <div class="switch">
            <button
              type="button"
              :class="{ current: !joining }"
              @click="joining = false"
            >
              创建房间</button
            ><button
              type="button"
              :class="{ current: joining }"
              @click="joining = true"
            >
              加入房间
            </button>
          </div>
          <label
            >你的昵称<input
              v-model.trim="name"
              maxlength="12"
              placeholder="请输入群昵称"
              required
          /></label>
          <label v-if="joining"
            >房间码<input
              v-model.trim="code"
              placeholder="输入好友分享的房间码"
              required
          /></label>
          <label v-else
            >房主口令<input type="password" v-model="password" required
          /></label>
          <button class="primary w-full" :disabled="busy">
            {{ busy ? "连接中…" : joining ? "加入房间" : "创建房间" }}
          </button>
        </div>
      </form>
      <p>
        {{
          draw
            ? "每轮画师自选难度，其他人抢答。难度越高，首位猜中者和画师得分越高。"
            : "每人叫分一次，最高分成为地主。地主先出完牌获胜，任一农民先出完则农民方获胜。"
        }}
      </p>
    </div>
    <template v-else>
      <div class="bar">
        <button title="复制房间码" @click="copyCode">
          房间码 <b>{{ room.Code }}</b
          ><Copy /></button
        ><button @click="leave"><LogOut />离开</button>
      </div>
      <div class="players-row">
        <div
          v-for="(n, i) in room.Names"
          :key="i"
          :class="{
            turn:
              room.Phase !== 'wait' && room.Phase !== 'end' && i === room.Turn,
          }"
        >
          <strong>{{ n }}{{ room.Me === i ? "（我）" : "" }}</strong>
          <small
            >{{ i === 0 ? "房主 · " : ""
            }}{{
              draw
                ? (room.Phase !== "wait" && i === room.Turn ? "画师 · " : "") +
                  room.Scores[i] +
                  " 分"
                : room.Phase === "wait"
                  ? "已就位"
                  : (room.Lord === i
                      ? "地主 · "
                      : room.Lord >= 0
                        ? "农民 · "
                        : "") +
                    room.Counts[i] +
                    " 张"
            }}</small
          >
        </div>
      </div>
      <div v-if="room.Phase === 'wait'" class="waiting">
        <Users />
        <h2>等待开局</h2>
        <p>将房间码分享给好友，在同一个群聊入口加入。</p>
        <p>
          {{
            draw ? "至少 2 人才能开始。" : "空位由电脑补齐，可直接开局。"
          }}中途离开或刷新会结束本局。
        </p>
        <button
          v-if="!room.Me"
          class="primary"
          :disabled="draw && room.Names.length < 2"
          @click="send('start')"
        >
          开始游戏
        </button>
        <p v-else>等待房主开始游戏</p>
      </div>
      <div v-else-if="room.Phase === 'choosing'" class="level-picker">
        <h2>第 {{ room.Round }} 局 · {{ mine ? "选择出题难度" : room.Names[room.Turn] + " 正在选择难度" }}</h2>
        <p>{{ mine ? "选好后立即出题，本局不能改选。" : "等待画师选题，准备抢答。" }}跳过不计分。</p>
        <button
          v-for="level in room.Levels"
          :key="level.Name"
          :disabled="!mine"
          @click="send('choose', { difficulty: level.Name })"
        >
          <strong>{{ level.Name }}</strong>
          <span>{{ level.Topic }}</span>
          <small>猜中 +{{ level.Guess }} · 画师 +{{ level.Artist }}</small>
        </button>
      </div>
      <div v-else-if="room.Phase === 'generating'" class="waiting" role="status">
        <Pencil />
        <h2>{{ room.Level?.Name }} · 正在出题…</h2>
        <p>第 {{ room.Round }} 局由 {{ room.Names[room.Turn] }} 作画</p>
      </div>
      <template v-else>
        <div class="status">
          <strong>第 {{ room.Round }} 局</strong>
          <span v-if="room.Level" class="level-badge">
            {{ room.Level.Name }} · {{ room.Level.Topic }}
          </span>
          <small v-if="room.Level && room.Phase === 'draw'">
            猜中 +{{ room.Level.Guess }} · 画师 +{{ room.Level.Artist }}
          </small>
          <template v-if="room.Phase === 'end'"
            >{{ room.Result }} {{ draw ? "答案 · " + room.Word : ""
            }}<button v-if="!room.Me" class="smallbtn" @click="send('start')">
              再来一局</button
            ><span v-else>等待房主开局</span></template
          >
          <template v-else-if="draw">{{
            mine
              ? "请画 · " + room.Word
              : room.Names[room.Turn] + " 正在画 · " + room.Letters + " 个字"
          }}</template>
          <template v-else
            >{{ mine ? "轮到你" : room.Names[room.Turn]
            }}{{ room.Phase === "bid" ? "叫分" : "出牌" }}</template
          >
        </div>
        <template v-if="draw">
          <div class="paper">
            <canvas
              width="800"
              height="450"
              ref="canvas"
              :class="{ pen: mine && room.Phase === 'draw' }"
              @pointerdown="down"
              @pointermove="move"
              @lostpointercapture="flush"
            />
          </div>
          <div v-if="mine && room.Phase === 'draw'" class="tools">
            <button
              v-for="(c, i) in palette"
              :key="c"
              :style="{ background: c }"
              :class="{ chosen: color === i }"
              :title="['黑', '红', '黄', '绿', '蓝', '紫', '橡皮擦'][i]"
              @click="color = i"
            >
              <Eraser v-if="i === 6" />
            </button>
            <input
              type="range"
              min="2"
              max="18"
              v-model.number="width"
              aria-label="笔宽"
            />
            <button title="清空" @click="send('clear')"><Trash2 /></button
            ><button @click="send('skip')">跳过</button>
          </div>
          <form
            v-else-if="room.Phase === 'draw'"
            class="guess"
            @submit.prevent="
              send('guess', { Text: guess });
              guess = '';
            "
          >
            <input
              v-model.trim="guess"
              placeholder="输入你的猜测"
              maxlength="32"
            /><button class="primary" :disabled="!guess">抢答</button>
          </form>
        </template>
        <div v-else class="desk">
          <p>
            底牌
            <b v-for="c in room.Bottom" :key="c">{{ label(c) }}{{ suit(c) }} </b
            >{{ room.Bottom ? "" : " · 叫分后揭晓" }}
          </p>
          <div v-if="room.Last" class="pile">
            {{ room.Names[room.By] }} 出牌
            <b v-for="c in room.Last" :key="c" :class="{ red: c % 2 }"
              >{{ label(c) }}{{ suit(c) }}</b
            >
          </div>
          <div class="hand">
            <button
              v-for="c in room.Hand"
              :key="c"
              :class="{ red: c % 2, picked: selected.includes(c) }"
              :aria-pressed="selected.includes(c)"
              @click="select(c)"
            >
              {{ label(c) }}<span>{{ suit(c) }}</span>
            </button>
          </div>
          <div v-if="mine && room.Phase === 'bid'" class="tools">
            <button
              v-for="i in [0, 1, 2, 3]"
              :key="i"
              :disabled="!!i && i <= room.Bid"
              class="smallbtn"
              @click="send('bid', { Bid: i })"
            >
              {{ i ? i + " 分" : "不叫" }}
            </button>
          </div>
          <div v-if="mine && room.Phase === 'play'" class="tools">
            <button
              class="smallbtn"
              :disabled="!room.Last"
              @click="send('pass')"
            >
              不出
            </button>
            <button
              class="smallbtn"
              @click="
                selected = room.Hint || [];
                notice = room.Hint ? '' : '暂无建议，可选择不出';
              "
            >
              提示
            </button>
            <button
              class="primary"
              :disabled="!selected.length"
              @click="send('play', { Cards: selected })"
            >
              出牌
            </button>
          </div>
        </div>
      </template>
      <ol>
        <li v-for="(line, i) in [...(room.Log || [])].reverse()" :key="i">
          {{ line }}
        </li>
      </ol>
    </template>
    <p role="status" v-if="notice">{{ notice }}</p>
  </main>
</template>
<style scoped>
.arcade {
  --accent: #7051d8;
  --tint: #f1edff;
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 20px clamp(12px, 3vw, 36px);
  overflow-wrap: anywhere;
}
.drawing {
  --accent: #008967;
  --tint: #e2f8f0;
}
.launch {
  max-width: 450px;
}
.sender,
.bar,
.bar button,
.intro-card p,
.status,
.tools,
.guess,
.pile,
.hand,
.players-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}
.sender,
.launch > p,
.waiting p,
ol,
.desk p {
  color: #646a73;
  margin: 12px 0;
  font-size: 13px;
}
.sender svg,
.sender small,
.status,
.chosen {
  color: var(--accent);
}
.panel {
  overflow: hidden;
}
.intro-card {
  background: var(--tint);
  color: var(--accent);
  padding: 18px 22px;
  position: relative;
}
.intro-card h2 {
  font-size: 21px;
}
.intro-card p {
  margin-top: 4px;
}
.intro-card > svg {
  position: absolute;
  width: 68px;
  height: 68px;
  right: 28px;
  top: 15px;
  transform: rotate(12deg);
  opacity: 0.45;
}
input:not([type="range"]) {
  display: block;
  border: 1px solid #d4d7de;
  border-radius: 7px;
  padding: 9px;
  margin-top: 6px;
}
input:focus {
  border-color: var(--accent);
}
.bar {
  justify-content: space-between;
  font-size: 13px;
  margin-bottom: 16px;
}
.bar button {
  min-width: 0;
  gap: 5px;
}
.bar b {
  color: var(--teal);
  word-break: break-all;
}
.players-row > div {
  flex: 1;
  background: #f6f7fa;
  padding: 10px;
  border-radius: 8px;
  text-align: center;
  min-width: 76px;
}
.players-row .turn {
  background: var(--tint);
  color: var(--accent);
  box-shadow: inset 0 0 0 1px var(--accent);
}
.players-row small {
  display: block;
}
.level-picker {
  max-width: 460px;
  margin: 5vh auto;
  text-align: center;
}
.level-picker p {
  margin: 8px 0 20px;
  color: #646a73;
  font-size: 13px;
}
.level-picker button {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 16px 12px;
  margin: 10px 0;
  border: 1px solid #dce4e1;
  border-radius: 12px;
  background: white;
  font-size: 14px;
}
.level-picker button:disabled {
  opacity: 1;
  cursor: default;
}
.level-picker button:enabled:hover,
.level-picker button:focus-visible {
  border-color: var(--accent);
  background: var(--tint);
}
.level-picker strong,
.level-badge {
  padding: 4px 8px;
  border-radius: 6px;
  background: var(--tint);
  color: var(--accent);
}
.level-picker button:nth-of-type(2) strong {
  background: #e7efff;
  color: #2551a6;
}
.level-picker button:nth-of-type(3) strong {
  background: #ffeddb;
  color: #a34509;
}
.level-picker small {
  margin-left: auto;
  font-variant-numeric: tabular-nums;
}
.waiting {
  text-align: center;
  padding: 8vh 0;
}
.waiting svg {
  margin: 0 auto 16px;
  width: 44px;
  height: 44px;
  color: var(--accent);
}
.waiting button {
  margin: 22px auto;
  padding-inline: 36px;
}
.status,
.tools,
.pile,
.hand {
  justify-content: center;
  margin: 16px auto;
}
.paper,
.desk {
  max-width: 840px;
  margin: auto;
}
canvas {
  display: block;
  width: 100%;
  box-shadow: 0 0 0 1px #d4d7de;
  border-radius: 8px;
}
.pen {
  touch-action: none;
  cursor: crosshair;
}
.drawing .tools button {
  min-width: 24px;
  height: 24px;
  border-radius: 20px;
}
.chosen {
  outline: 2px solid #28395d;
  outline-offset: 2px;
}
.tools input {
  width: 86px;
}
.guess {
  margin: 12px auto;
  max-width: 620px;
}
.guess input {
  flex: 1;
  margin: 0;
}
.tools .primary,
.guess .primary {
  margin: 0;
}
.desk {
  text-align: center;
  background: #f6f8fc;
  padding: 6px 10px;
  border-radius: 12px;
}
.pile {
  gap: 5px;
}
.hand {
  gap: 5px;
  padding: 12px 0;
}
.hand button,
.pile b {
  background: white;
  box-shadow: 0 2px 4px #212a4317;
  border: 1px solid #dce1ea;
  padding: 4px;
  border-radius: 5px;
}
.hand button {
  flex-direction: column;
  width: clamp(34px, 3.4vw, 52px);
  height: 68px;
  font-size: 16px;
  font-weight: 600;
  gap: 1px;
}
.red {
  color: #de4242;
}
.hand .picked {
  transform: translateY(-9px);
  background: #e0eaff;
  color: #245bdb;
  border-color: #3370ff;
}
ol {
  max-width: 840px;
  margin: 14px auto;
  line-height: 2;
}
ol li:first-child {
  color: #252b39;
  font-weight: 600;
}
[role="status"] {
  position: sticky;
  bottom: 0;
  padding: 8px;
  text-align: center;
  background: #fff2da;
  color: #8b5100;
}
@media (max-width: 520px) {
  .arcade {
    padding: 12px;
  }
  .hand {
    gap: 4px;
  }
  .hand button {
    width: 32px;
    height: 54px;
    font-size: 14px;
  }
  .players-row {
    gap: 5px;
    font-size: 12px;
  }
  .players-row > div {
    padding: 6px;
  }
  .desk {
    padding: 4px;
  }
  .bar {
    gap: 6px;
  }
  .tools {
    gap: 8px;
  }
}
</style>
