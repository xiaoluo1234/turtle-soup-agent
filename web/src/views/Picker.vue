<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from "vue";
import { BookOpen, Check, RefreshCw, Search, X } from "lucide-vue-next";

import { useGame } from "../store";

const game = useGame();
type Item = {
  ID: string;
  Title: string;
  Surface: string;
  Difficulty: string;
  Category: string;
};
const options = defineModel<Record<string, string | boolean>>({
  required: true,
});
const items = ref<Item[]>([]);
const mine = computed(() => game.room?.Recommendations?.[game.id]);
const supporters = computed(() => {
  const names = new Map<string, string[]>();
  const room = game.room;
  for (const player of room?.Players ?? []) {
    const id = room?.Recommendations?.[player.ID];
    if (id) names.set(id, [...(names.get(id) ?? []), player.Name]);
  }
  return names;
});
const catalog = computed(() =>
  items.value
    .map((item) => ({ item, names: supporters.value.get(item.ID) ?? [] }))
    .sort((a, b) => b.names.length - a.names.length),
);
function recommend(id: string) {
  game.send("recommend", "", { puzzleID: mine.value === id ? "" : id });
}
const selected = computed(() =>
  items.value.find((p) => p.ID === options.value.puzzleID),
);
const levels = ["简单", "普通", "困难"];
const categories = computed(() => [
  ...new Set(items.value.map((p) => p.Category)),
]);
const dialog = ref<HTMLDialogElement>();
const browsing = ref(false);
const results = ref<HTMLElement>();
const query = ref("");
const level = ref("");
const category = ref("");
const filtered = computed(() => {
  const term = query.value.trim().toLowerCase();
  return items.value.filter(
    (p) =>
      (!level.value || p.Difficulty === level.value) &&
      (!category.value || p.Category === category.value) &&
      (!term ||
        p.Title.toLowerCase().includes(term) ||
        p.Surface.toLowerCase().includes(term)),
  );
});
const loading = ref(false);
const error = ref(false);
async function refresh() {
  if (loading.value) return;
  loading.value = true;
  try {
    const res = await fetch("/api/puzzles", { cache: "no-store" });
    if (!res.ok) throw Error();
    items.value = await res.json();
    error.value = false;
    if (!categories.value.includes(category.value)) category.value = "";
    if (options.value.puzzleID && !selected.value) options.value = {};
  } catch {
    error.value = true;
  } finally {
    loading.value = false;
  }
}
onMounted(refresh);

watch([level, category, query], () => results.value?.scrollTo(0, 0));

async function browse() {
  browsing.value = true;
  level.value = "";
  category.value = query.value = "";
  await nextTick();
  dialog.value?.showModal();
  results.value
    ?.querySelector('.card.selected')
    ?.scrollIntoView({ block: "nearest" });
}
function choose(p: Item) {
  options.value = { puzzleID: p.ID, random: false, difficulty: "" };
  dialog.value?.close();
}
function changeMode(event: Event) {
  options.value = {
    difficulty: options.value.difficulty || "",
    puzzleID: "",
    random: (event.target as HTMLSelectElement).value === "random",
  };
}
</script>

<template>
  <div class="pick">
    <div class="row">
      <select
        aria-label="选题方式"
        :value="
          options.puzzleID ? 'manual' : options.random ? 'random' : 'order'
        "
        @change="changeMode"
      >
        <option value="order">顺序轮换</option>
        <option value="random">随机不重复</option>
        <option v-if="options.puzzleID" value="manual">指定题目</option>
      </select>
      <select
        v-if="!options.puzzleID"
        aria-label="选择难度"
        :value="options.difficulty || ''"
        @change="
          options = {
            ...options,
            difficulty: ($event.target as HTMLSelectElement).value,
          }
        "
      >
        <option value="">全部难度</option>
        <option v-for="d in levels" :key="d">{{ d }}</option>
      </select>
      <button type="button" class="browse" @click="browse">
        <BookOpen />{{ options.puzzleID ? "换题" : "选题" }}
      </button>
    </div>
    <div v-if="items.length" class="catalog" aria-label="全部已发布题目">
      <div v-for="{ item, names } in catalog" :key="item.ID" class="choice">
        <button type="button" :aria-pressed="options.puzzleID === item.ID" @click="choose(item)">
          <strong>{{ item.Title }}</strong>
          <span>{{ item.Difficulty }} · {{ item.Category }}</span>
          <span v-if="names.length" class="votes">{{ names.join("、") }} 推荐</span>
        </button>
        <button type="button" class="browse"
          @click="recommend(item.ID)">
          {{ mine === item.ID ? "撤回" : "推荐" }}
        </button>
      </div>
    </div>
    <button v-if="selected" type="button" class="preview-card" @click="browse">
      <strong>{{ selected.Title }}</strong>
      <span>{{ selected.Difficulty }} · {{ selected.Category }}</span>
      <span class="excerpt">{{ selected.Surface }}</span>
    </button>
    <button v-if="selected" type="button" class="browse"
      @click="recommend(selected.ID)">
      {{ mine === selected.ID ? "撤回推荐" : "推荐给大家" }}
    </button>
    <small v-if="error">题库加载失败，请打开选题刷新</small>
    <small
      v-else-if="
        !loading &&
        !items.some(
          (p) => !options.difficulty || p.Difficulty === options.difficulty,
        )
      "
      >当前难度暂无可选题目</small
    >
  </div>

  <Teleport to="body">
    <dialog
      ref="dialog"
      @close="browsing = false"
      aria-label="选择题目"
      @click.self="dialog?.close()"
    >
      <div v-if="browsing" class="library">
        <header>
          <h2>选择题目</h2>
          <span aria-live="polite">{{ filtered.length }} 道</span>
          <button
            type="button"
            aria-label="刷新题库"
            title="刷新题库"
            :disabled="loading"
            @click="refresh"
          >
            <RefreshCw />
          </button>
          <button type="button" aria-label="关闭选题" @click="dialog?.close()">
            <X />
          </button>
        </header>
        <div class="filters">
          <label
            ><Search /><input
              v-model="query"
              type="search"
              placeholder="搜索标题或汤面"
              aria-label="搜索标题或汤面"
          /></label>
          <select v-model="level" aria-label="筛选难度">
            <option value="">全部难度</option>
            <option v-for="d in levels" :key="d">{{ d }}</option>
          </select>
          <select v-model="category" aria-label="筛选分类">
            <option value="">全部分类</option>
            <option v-for="c in categories" :key="c">{{ c }}</option>
          </select>
        </div>
        <div class="results" ref="results">
          <p v-if="loading">正在加载题库…</p>
          <p v-else-if="error">题库加载失败，请点击右上角刷新重试</p>
          <p v-else-if="!items.length">暂无已发布的题目</p>
          <p v-else-if="!filtered.length">
            没有匹配的题目<button
              type="button"
              @click="level = category = query = ''"
            >
              清空筛选
            </button>
          </p>
          <div v-else class="grid-cards">
            <article
              v-for="p in filtered"
              :key="p.ID"
              class="card"
              :class="{ selected: p.ID === options.puzzleID }"
            >
              <span class="meta">
                <span :data-level="p.Difficulty">{{ p.Difficulty }}</span>
                <span>{{ p.Category }}</span>
                <b v-if="p.ID === options.puzzleID"><Check />已选</b>
              </span>
              <strong>{{ p.Title }}</strong>
              <span class="surface">{{ p.Surface }}</span>
              <span class="supporters">
                {{ supporters.get(p.ID)?.join("、") }}
                {{ supporters.has(p.ID) ? "推荐" : "" }}
              </span>
              <div class="actions">
                <button type="button" class="browse" :aria-pressed="mine === p.ID" @click="recommend(p.ID)">
                  {{ mine === p.ID ? "撤回推荐" : "推荐" }}
                </button>
                <button type="button" class="choose" @click="choose(p)">选这题</button>
              </div>
            </article>
          </div>
        </div>
        <footer>每人可推荐一道题，推荐其他题会替换原推荐。选好后回房间开局。</footer>
      </div>
    </dialog>
  </Teleport>
</template>

<style scoped>
.catalog {
  margin: 8px 0;
  max-height: min(28vh, 260px);
  overflow: auto;
}
.choice {
  display: flex;
  align-items: center;
  gap: 6px;
  border-bottom: 1px solid var(--line);
}
.choice button:first-child {
  display: grid;
  flex: 1;
  min-width: 0;
  justify-items: start;
  justify-content: stretch;
  overflow-wrap: anywhere;
  padding: 8px;
  text-align: left;
}
.choice [aria-pressed="true"] {
  background: #edf3ff;
}
.choice span {
  font-size: 12px;
  color: var(--muted);
}
.choice .votes {
  color: var(--teal);
}

.pick {
  margin-top: 14px;
  font-size: 13px;
  color: var(--ink);
}
.row,
header,
.meta,
.filters label,
.meta b {
  display: flex;
  align-items: center;
  gap: 6px;
}
select,
.filters label,
.preview-card,
.card {
  min-width: 0;
  background: white;
  border: 1px solid var(--line);
  border-radius: 8px;
}
select,
.filters label {
  height: 36px;
  padding: 0 6px;
}
.row select {
  flex: 1 1 auto;
  padding: 0 2px;
}
.browse {
  flex: none;
  background: #edf3ff;
  color: var(--teal);
  height: 36px;
  padding: 0 9px;
  gap: 4px;
}
.pick .browse svg {
  width: 15px;
  color: inherit;
}
.preview-card,
.card {
  display: grid;
  width: 100%;
  grid-template-columns: minmax(0, 1fr);
  text-align: left;
  overflow-wrap: anywhere;
  color: var(--muted);
}
.preview-card {
  margin-top: 8px;
  padding: 10px;
  gap: 3px;
}
.excerpt {
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
dialog {
  width: min(1024px, 94vw);
  max-width: none;
  max-height: none;
  margin: auto;
  padding: 0;
  border-radius: 16px;
  color: var(--ink);
  box-shadow: 0 24px 80px #0c214133;
}
dialog::backdrop {
  background: #15213b66;
}
.library {
  display: flex;
  flex-direction: column;
  height: min(720px, 90dvh);
}
header {
  padding: 14px 18px 10px;
}
header h2 {
  font-size: 19px;
}
header span {
  margin-right: auto;
  color: var(--muted);
  font-size: 13px;
}
header button {
  width: 34px;
  height: 34px;
}
.filters {
  display: grid;
  grid-template-columns: 2fr 1fr 1fr;
  gap: 8px;
  padding: 0 18px 16px;
}
.filters label {
  padding: 0 10px;
  color: var(--muted);
}
.filters label:focus-within {
  border-color: var(--teal);
}
.results {
  flex: 1;
  overflow: auto;
  overscroll-behavior: contain;
  background: #f5f7fb;
  padding: 16px 18px;
  border-block: 1px solid var(--line);
}
.results p,
footer {
  text-align: center;
  color: var(--muted);
}
.results p {
  padding: 36px 0;
}
.results p button {
  color: var(--teal);
  margin: 10px auto;
}
.grid-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(min(100%, 300px), 1fr));
  gap: 14px;
}
.card {
  padding: 16px;
  gap: 8px;
  border-radius: 12px;
  grid-template-rows: auto auto 1fr auto auto;
}
.supporters {
  color: var(--teal);
  font-size: 13px;
  min-height: 20px;
}
.actions {
  display: flex;
  gap: 10px;
}
.actions button {
  flex: 1;
  height: 38px;
  border-radius: 8px;
  font-size: 14px;
}
.choose {
  color: white;
  background: var(--teal);
}
.actions [aria-pressed="true"] {
  box-shadow: inset 0 0 0 1px var(--teal);
}
.card.selected,
.card:focus-within {
  background: #f8fbff;
  border-color: var(--teal);
}
strong {
  font-size: 16px;
  color: var(--ink);
}
.meta {
  flex-wrap: wrap;
  font-size: 12px;
}
.meta span {
  border-radius: 5px;
  padding: 2px 8px;
  background: var(--soft);
}
.meta [data-level="普通"] {
  background: #eaf0ff;
  color: #2855c7;
}
.meta [data-level="简单"] {
  background: #def7ee;
  color: #147357;
}
.meta [data-level="困难"] {
  background: #ffede4;
  color: #af4819;
}
.meta b {
  color: var(--teal);
  margin-left: auto;
}
.surface {
  white-space: pre-wrap;
  line-height: 1.8;
}
footer {
  padding: 10px;
  font-size: 12px;
}
@media (max-width: 540px) {
  .filters {
    grid-template-columns: 1fr 1fr;
  }
  .filters label {
    grid-column: 1 / -1;
  }
  .results {
    padding: 12px;
  }
}
</style>
