<script setup lang="ts">
import { answerKey, useClues } from "../useClues";
import MessageList from "../MessageList.vue";
import { ref, computed, onUnmounted, watch } from "vue";
import {
  ArrowRight,
  Lightbulb,
  Pin,
  X,
  ChevronDown,
  Send,
  MessageCircle,
  Search,
  KeyRound,
  Crown,
  Trophy,
  Clock3,
  Link2,
} from "lucide-vue-next";
import Picker from "./Picker.vue";
import { useGame } from "../store";
import { storeToRefs } from "pinia";

const game = useGame();
const { room: r, id, draft: input } = storeToRefs(game);
const emit = defineEmits<{ dialog: [name: string] }>();
const collapsed = ref(false);
const { clues, open: cluesOpen, toggleAnswer, remove } = useClues(r, id);
const visibleClues = computed(() => Array.from(clues.value.values()).reverse());

const mode = ref("ask"),
  clock = ref(Date.now());
const tick = setInterval(() => (clock.value = Date.now()), 1000);
onUnmounted(() => clearInterval(tick));
const selection = ref<Record<string, string | boolean>>({});
watch(() => r.value?.Round, () => {
  selection.value = {};
});
const online = computed(() => r.value?.Players.filter((p) => p.Online).length);
const playing = computed(() => r.value?.Phase === "playing");
const busy = computed(() => !!r.value?.Busy);
const waitingSince = ref(Date.now());
watch(busy, () => {
  waitingSince.value = Date.now();
});
const waited = computed(() =>
  Math.max(0, Math.floor((clock.value - waitingSince.value) / 1000)),
);
const elapsed = computed(() => {
  const s = Math.max(
    0,
    Math.floor(
      (r.value?.Ended || clock.value / 1000) - (r.value?.Started || 0),
    ),
  );
  return [Math.floor(s / 60), s % 60]
    .map((v) => String(v).padStart(2, "0"))
    .join(":");
});
const kinds = [
  { k: "ask", label: "提问", icon: Search },
  { k: "chat", label: "讨论", icon: MessageCircle },
  { k: "solve", label: "还原", icon: KeyRound },
];
const placeholder = computed(() =>
  mode.value === "ask"
    ? "问一个能用「是」或「否」回答的问题…"
    : mode.value === "solve"
      ? "写下完整推理，包括关键因果…"
      : "发送消息至项目协作群…",
);
function submit() {
  if (input.value.trim()) game.send(mode.value, input.value.trim());
}
watch(
  () => r.value?.Phase,
  (phase) => {
    collapsed.value = false;
    mode.value = phase === "playing" ? "ask" : "chat";
    input.value = "";
    emit("dialog", "");
  },
  { immediate: true },
);
const time = (sec: number) =>
  new Date(sec * 1000).toLocaleTimeString("zh-CN", {
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  });
</script>
<template>
  <main v-if="r" class="room" :class="{ active: playing }">
    <section class="roomhead flex justify-between items-center">
      <button class="number" @click="emit('dialog', 'invite')">
        房间号 <b>{{ r.Code }}</b>
      </button>
      <button class="smallbtn" @click="emit('dialog', 'invite')">
        <Link2 />邀请好友
      </button>
    </section>
    <div class="board">
      <aside :key="r.Round + r.Phase">
        <section v-if="r.Phase === 'finished'" class="panel finish">
          <div class="flex justify-between items-center gap-2">
            <strong><Trophy />{{ r.Winner }} 成功还原！</strong>
            <button class="primary shrink-0" @click="game.send('start', '', selection)">
              开始下一局 <ArrowRight />
            </button>
          </div>
          <Picker v-model="selection" />
        </section>
        <section v-if="r.Phase === 'finished' && r.Ranking?.length" class="panel ranking" aria-label="本局排行榜">
          <h2><Trophy />本局排行榜</h2>
          <ol>
            <li v-for="p in r.Ranking" :key="p.ID" :class="{ first: p.Rank === 1 }">
              <div class="rankline">
                <b>#{{ p.Rank }}</b>
                <strong>{{ p.Name }}{{ p.ID === id ? '（我）' : '' }}</strong>
                <b>{{ p.Total }} 分</b>
              </div>
              <dl>
                <div><dt>提问价值</dt><dd>{{ p.Value }}%</dd></div>
                <div><dt>最佳还原</dt><dd>{{ p.Attempts ? p.Best + '%' : '—' }}</dd></div>
                <div><dt>精准度</dt><dd>{{ p.Questions ? p.Precision + '%' : '—' }}</dd></div>
              </dl>
              <small>命中 {{ p.Hits }} / {{ p.Questions }} 问 · 还原 {{ p.Attempts }} 次</small>
            </li>
          </ol>
          <details>
            <summary>评分规则 · 满分 100</summary>
            <p>提问价值占 40%，按首次确认的事实权重累计。最佳还原度占 40%。精准度占 20%，按命中新事实的提问数除以判题提问数计算。</p>
            <p>直接复用已有答案的重复提问不计，未参与的单项按零分计算。总分四舍五入，同分并列。</p>
          </details>
        </section>
        <div v-if="r.Phase === 'waiting'" class="panel ready">
          <h2>等待开局</h2>
          <p>每人可推荐一道题，任何人都能选题开局。</p>
          <Picker v-model="selection" />
          <button
            class="primary w-full"
            @click="game.send('start', '', selection)"
          >
            开始游戏<ArrowRight />
          </button>
        </div>
        <div v-else class="panel story">
          <div class="flex justify-between items-center">
            <span class="tag">第 {{ r.Round }} 局 · 汤面</span
            ><span class="duration"><Clock3 />{{ elapsed }}</span>
          </div>
          <h2>
            {{ r.Title
            }}<button class="toggle" @click="collapsed = !collapsed">
              {{ collapsed ? "展开" : "收起" }}
            </button>
          </h2>
          <p v-show="!collapsed">{{ r.Surface }}</p>
          <div class="stats flex justify-between">
            <span
              >提问 <b>{{ r.Questions }}</b></span
            ><span
              >提示 <b>{{ r.Hints }}/{{ r.Limit }}</b></span
            ><span
              >还原 <b>{{ r.Attempts }}</b></span
            >
          </div>
          <button
            v-if="playing"
            :disabled="busy || r.Hints >= r.Limit"
            class="smallbtn w-full"
            @click="game.send('hint')"
          >
            <Lightbulb />{{ r.Hints >= r.Limit ? "提示已用完" : "获取提示" }}
          </button>
        </div>
        <div class="panel players">
          <div class="listhead flex justify-between items-center">
            <b>房间成员</b><span>{{ online }} / 8 在线</span>
          </div>
          <div class="people">
            <div
              v-for="(p, i) in r.Players"
              :key="p.ID"
              :class="{ offline: !p.Online }"
            >
              <em :class="'av' + (i % 4)">{{ Array.from(p.Name)[0] }}</em
              >{{ p.Name }}{{ p.ID === id ? "（我）" : ""
              }}<Crown v-if="p.ID === r.Host" /><small v-if="!p.Online"
                >离线</small
              >
            </div>
          </div>
        </div>
      </aside>
      <section class="panel messages">
        <div class="chathead">
          <MessageCircle />群消息
          <span :class="{ lost: game.status !== 'online' }">{{
            game.status === "online" ? "实时连接" : "重连中…"
          }}</span>
        </div>
        <section v-if="clues.size" class="clues">
          <button
            type="button"
            :aria-expanded="cluesOpen"
            aria-controls="clue-list"
            @click="cluesOpen = !cluesOpen"
          >
            <Pin />本局线索 · {{ clues.size }}
            <ChevronDown :class="{ open: cluesOpen }" />
          </button>
          <ol id="clue-list" v-show="cluesOpen" aria-label="本局线索">
            <li v-for="clue in visibleClues" :key="clue.key">
              <div>
                <strong v-if="clue.number">#{{ clue.number }} </strong>{{ clue.question }}
                <small v-if="clue.name"> · {{ clue.name }}</small>
                <b>{{ clue.answer }}</b>
              </div>
              <button type="button" aria-label="移除线索" title="移除线索" @click="remove(clue.key)">
                <X />
              </button>
            </li>
          </ol>
        </section>
        <MessageList :key="r.Code + r.Round">
          <div class="entry ai">
            <img src="/work.svg" alt="" />
            <div>
              <b>协作助手 <small>AI 主持</small></b>
              <p>
                {{
                  playing
                    ? "可以开始提问啦！我只回答是非问题，推理完整后请用「还原」提交答案。"
                    : r.Phase === "finished"
                      ? "真相揭晓！下面是本局记录。"
                      : "已加入项目协作群。点击「邀请好友」分享完整链接。"
                }}
              </p>
            </div>
          </div>
          <div
            v-for="(e, i) in r.Events"
            :key="r.Round + '-' + i"
            class="entry"
            :class="{
              failed: e.Kind === 'error',
              ai: ['answer', 'error'].includes(e.Kind),
            }"
          >
            <img
              v-if="['answer', 'error'].includes(e.Kind)"
              src="/work.svg"
              alt=""
            /><em v-else>{{ Array.from(e.Name)[0] }}</em>
            <div>
              <b
                >{{ e.Kind === "answer" ? "协作助手" : e.Name }}
                <small v-if="e.ReplyTo">回复 #{{ e.QuestionNo }} · {{ e.ReplyTo }}</small>
                <small v-else-if="e.QuestionNo">提问 #{{ e.QuestionNo }}</small>
                <small v-else>{{
                  kinds.find((k) => k.k === e.Kind)?.label ||
                  (e.Kind === "hint" ? "提示" : "AI 主持")
                }}</small
                ><time>{{ time(e.At) }}</time>
                <button
                  v-if="e.Kind === 'answer'"
                  type="button"
                  class="keep-clue"
                  :aria-pressed="clues.has(answerKey(e))"
                  @click="toggleAnswer(e)"
                >
                  <Pin />{{ clues.has(answerKey(e)) ? "已保留" : "保留线索" }}
                </button></b
              >
              <p>{{ e.Kind === "hint" ? "请求了一条提示" : e.Text }}</p>
            </div>
          </div>
          <div class="thinking" v-if="busy">
            协作助手正在思考… {{ waited }} 秒 · 可继续讨论
          </div>
        </MessageList>
        <form class="composer" @submit.prevent="submit">
          <div v-if="playing" class="modes">
            <button
              v-for="k in kinds"
              type="button"
              :class="{ chosen: k.k === mode }"
              @click="mode = k.k"
            >
              <component :is="k.icon" />{{ k.label }}
            </button>
          </div>
          <div class="field">
            <textarea
              v-model="input"
              :placeholder="placeholder"
              maxlength="500"
              rows="2"
              @keydown.enter="
                (e) => {
                  if (!e.shiftKey && !e.isComposing) {
                    e.preventDefault();
                    if (!busy || mode === 'chat') submit();
                  }
                }
              "
            ></textarea
            ><button
              aria-label="发送"
              :disabled="
                !input.trim() ||
                (busy && mode !== 'chat') ||
                game.status !== 'online'
              "
            >
              <Send />
            </button>
          </div>
        </form>
      </section>
    </div>
  </main>
</template>
