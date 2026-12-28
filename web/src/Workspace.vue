<script setup lang="ts">
import MessageList from "./MessageList.vue";
import { nextTick, computed, ref, onMounted, onUnmounted, watch } from "vue";
import {
  MessageCircle,
  CalendarDays,
  Files,
  LayoutGrid,
  Users,
  Search,
  Plus,
  HelpCircle,
  LogOut,
  PanelLeft,
  Pin,
  ChevronDown,
  Megaphone,
  Send,
  Monitor,
  BriefcaseBusiness,
  Folder,
  StickyNote,
  CheckSquare,
  MessagesSquare,
} from "lucide-vue-next";
import Arcade from "./views/Arcade.vue";
import Wolf from "./views/Wolf.vue";
import { Pencil, Spade, Moon } from "lucide-vue-next";
import { useGame } from "./store";
const game = useGame();
const emit = defineEmits<{ dialog: [name: string]; cover: [value: boolean] }>();
const chats = [
  {
    title: "项目协作群",
    icon: Users,
    color: "#3370ff",
    time: "",
    lines: ["协作助手：海龟汤 · 点击进入"],
  },
  {
    title: "产品迭代周会",
    icon: BriefcaseBusiness,
    color: "#14b69c",
    time: "10:32",
    lines: [
      "今天下午三点过一下本周的迭代进度，大家提前更新一下文档。",
      "需求池已经整理好了，新增的两条反馈也放进去了。",
      "好的，我会在会前补上交互稿链接。",
      "会议室订好了，在 3 楼 302。",
    ],
  },
  {
    title: "设计协同小组",
    icon: LayoutGrid,
    color: "#8068ed",
    time: "10:16",
    lines: [
      "首页的几个状态我都补齐了。",
      "最新的设计稿已同步到共享目录，辛苦大家看一下。",
    ],
  },
  {
    title: "日程助手",
    icon: CalendarDays,
    color: "#378aff",
    time: "09:45",
    lines: ["今日会议提醒", "15:00 – 16:00　产品迭代周会"],
  },
  {
    title: "全员通知",
    icon: Megaphone,
    color: "#ff9141",
    time: "09:30",
    lines: ["请大家及时更新本周计划。", "本周五下午有内部分享，欢迎参加。"],
  },
  {
    title: "云文档助手",
    icon: Folder,
    color: "#4387ef",
    time: "昨天",
    lines: ["文档更新提醒", "《项目排期表》有新的评论"],
  },
  {
    title: "研发沟通群",
    icon: MessagesSquare,
    color: "#09acbf",
    time: "昨天",
    lines: ["今天的回归测试已完成。", "收到，明早安排上线。"],
  },
  {
    title: "任务助手",
    icon: CheckSquare,
    color: "#6d79df",
    time: "周一",
    lines: ["本周任务已更新", "你有 3 项待办任务"],
  },
  {
    title: "创意白板群",
    icon: Pencil,
    color: "#13ab87",
    time: "",
    lines: ["白板助手：你画我猜 · 点击进入"],
  },
  {
    title: "策略研讨群",
    icon: Spade,
    color: "#7965df",
    time: "",
    lines: ["策略助手：斗地主 · 点击进入"],
  },
  {
    title: "夜间值班群",
    icon: Moon,
    color: "#5654ac",
    time: "",
    lines: ["值班助手：狼人杀 · 七人联机"],
  },
];
const wolfIndex = chats.findIndex((c) => c.icon === Moon);
const nav = [
  { label: "消息", icon: MessageCircle, id: 0 },
  { label: "日历", icon: CalendarDays, id: 3 },
  { label: "云文档", icon: Files, id: 5 },
  { label: "任务", icon: CheckSquare, id: 7 },
  { label: "公告", icon: LayoutGrid, id: 4 },
  { label: "研发群", icon: Users, id: 6 },
];
const active = ref(location.hash.startsWith("#wolf=") ? wolfIndex : 0),
  section = ref(0),
  drawer = ref(false),
  query = ref("");
const chat = computed(() => chats[active.value]);
const threads = computed(() =>
  chats
    .map((c, i) => ({ ...c, i }))
    .sort((a, b) => Number(!!a.time) - Number(!!b.time))
    .filter((c) =>
      [c.title, ...c.lines].some((s) => s.includes(query.value.trim())),
    ),
);
let previous = active.value;
function open(i: number, tab = 0) {
  if (!chats[i].time) previous = i;
  active.value = i;
  emit("cover", !!i);
  section.value = tab;
  drawer.value = false;
  query.value = "";
  emit("dialog", "");
}
function toggle() {
  open(chat.value.time ? previous : 1);
}
function key(e: KeyboardEvent) {
  if (e.key === "F8" && !e.repeat) {
    e.preventDefault();
    toggle();
  }
  if (e.key === "Escape") {
    drawer.value = false;
    emit("dialog", "");
  }
}
onMounted(() => {
  window.addEventListener("keydown", key);
  if (active.value === wolfIndex) emit("cover", true);
});
onUnmounted(() => window.removeEventListener("keydown", key));
watch(
  () => game.room?.Code,
  () => {
    drawer.value = false;
  },
);
const drafts = ref<Record<number, string>>({});
const notes = ref<Record<number, string[]>>({});
const feed = ref<HTMLElement>();
async function save() {
  const i = active.value,
    s = drafts.value[i]?.trim();
  if (!s) return;
  (notes.value[i] ||= []).push(s);
  drafts.value[i] = "";
  if (i) return;
  await nextTick();
  const list = feed.value?.querySelector(".game .lobby");
  if (list) list.scrollTop = list.scrollHeight;
}
</script>
<template>
  <div class="workspace">
    <nav class="rail">
      <div class="profile">我</div>
      <button
        v-for="n in nav"
        :key="n.id"
        :class="{ selected: section === n.id }"
        @click="open(n.id, n.id)"
      >
        <component :is="n.icon" />{{ n.label }}
      </button>
      <button class="bottom" title="切换会话 (F8)" @click="toggle">
        <Monitor />切换
      </button>
    </nav>
    <div v-if="drawer" class="veil" @click="drawer = false"></div>
    <section class="threads" :class="{ drawer }">
      <div class="searchbar">
        <label
          ><Search /><input
            v-model="query"
            type="search"
            placeholder="搜索"
            aria-label="搜索会话"
        /></label>
        <button title="打开项目协作群" @click="open(0)"><Plus /></button>
      </div>
      <h3><ChevronDown />消息</h3>
      <button
        v-for="c in threads"
        :key="c.i"
        class="thread"
        :class="{ current: active === c.i }"
        @click="open(c.i)"
      >
        <span class="avatar" :style="{ background: c.color }"
          ><component :is="c.icon"
        /></span>
        <span class="preview"
          ><span
            >{{ c.title }}<time v-if="c.time">{{ c.time }}</time
            ><Pin v-else
          /></span>
          <small>{{
            chat.time && !c.time ? "点击查看项目入口" : c.lines.at(-1)
          }}</small></span
        >
      </button>
      <p v-if="!threads.length" class="date">没有匹配的会话</p>
    </section>
    <section class="conversation" ref="feed">
      <header class="heading">
        <button class="mobile" aria-label="会话列表" @click="drawer = true">
          <PanelLeft />
        </button>
        <strong>{{ chat.title }}</strong
        ><span class="badge">{{
          chat.title.endsWith("助手") ? "应用" : "群聊"
        }}</span>
        <div class="actions">
          <template v-if="!active">
            <button title="玩法说明" @click="emit('dialog', 'help')">
              <HelpCircle /><span>玩法说明</span>
            </button>
            <button
              v-if="game.room"
              title="退出"
              @click="emit('dialog', 'leave')"
            >
              <LogOut />退出
            </button>
          </template>
          <button title="切换会话 (F8)" @click="toggle">
            <Monitor /><kbd>F8</kbd>
          </button>
        </div>
      </header>
      <div v-show="!active" class="game"><slot :notes="notes[0]" /></div>
      <KeepAlive
        ><Arcade
          v-if="active === 8 || active === 9"
          :key="active"
          :game="active === 8 ? 'draw' : 'cards'"
      /></KeepAlive>
      <KeepAlive><Wolf v-if="active === wolfIndex" /></KeepAlive>
      <template v-if="chat.time">
        <MessageList :key="active">
          <div class="date">{{ chat.time }}</div>
          <div class="entry" v-for="(line, i) in chat.lines" :key="line">
            <span
              class="avatar"
              :style="{
                background: ['#5782ea', '#12ac91', '#9b75e9', '#ed9053'][i],
              }"
              >{{ ["周", "林", "陈", "周"][i] }}</span
            >
            <div>
              <b>{{ ["周明", "林晓", "陈一", "周明"][i] }}</b>
              <p>{{ line }}</p>
            </div>
          </div>
          <div v-for="(note, i) in notes[active]" :key="i" class="entry">
            <span class="avatar">我</span>
            <div>
              <b>个人备注</b>
              <p>{{ note }}</p>
            </div>
          </div>
        </MessageList>
      </template>
      <form
        v-if="chat.time || (!active && !game.room)"
        class="memo"
        @submit.prevent="save"
      >
        <label><StickyNote />个人备注</label>
        <textarea
          v-model="drafts[active]"
          placeholder="仅自己可见，刷新后清空"
          maxlength="500"
          @keydown.enter.exact="
            (e) => {
              if (!e.isComposing) {
                e.preventDefault();
                save();
              }
            }
          "
        ></textarea>
        <button :disabled="!drafts[active]?.trim()" title="添加备注">
          <Send />
        </button>
      </form>
    </section>
  </div>
</template>
