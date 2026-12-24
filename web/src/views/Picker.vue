<script setup lang="ts">
import { computed, onMounted, ref, watch } from "vue";
type Item = { ID: string; Title: string; Difficulty: string; Category: string };
const options = defineModel<Record<string, string | boolean>>({
  required: true,
});
const items = ref<Item[]>([]);
const choice = ref(
  String(options.value.puzzleID || (options.value.random ? "random" : "")),
);
const difficulty = ref(String(options.value.difficulty || ""));
const filtered = computed(() =>
  items.value.filter(
    (x) => !difficulty.value || x.Difficulty === difficulty.value,
  ),
);
const error = ref(false);
async function refresh() {
  try {
    const res = await fetch("/api/puzzles", { cache: "no-store" });
    if (!res.ok) throw Error();
    items.value = await res.json();
    error.value = false;
    if (
      choice.value &&
      choice.value !== "random" &&
      !filtered.value.some((x) => x.ID === choice.value)
    )
      choice.value = "";
  } catch {
    error.value = true;
  }
}
onMounted(refresh);
watch(difficulty, () => {
  if (choice.value !== "random") choice.value = "";
});
watch(
  [difficulty, choice],
  () =>
    (options.value = {
      difficulty: difficulty.value,
      puzzleID: choice.value === "random" ? "" : choice.value,
      random: choice.value === "random",
    }),
);
</script>
<template>
  <div class="pick">
    <select aria-label="选择难度" v-model="difficulty">
      <option value="">全部难度</option>
      <option v-for="d in ['简单', '普通', '困难']" :key="d">{{ d }}</option>
    </select>
    <select aria-label="选择题目" v-model="choice">
      <option value="">顺序轮换</option>
      <option value="random">随机不重复</option>
      <option v-for="p in filtered" :value="p.ID" :key="p.ID">
        {{ p.Title }} · {{ p.Category }}
      </option>
    </select>
    <button type="button" @click="refresh" title="刷新题库">刷新</button>
    <small v-if="error || !filtered.length">{{
      error ? "题库加载失败，请刷新" : "当前难度暂无可选题目"
    }}</small>
  </div>
</template>
<style scoped>
.pick {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr) auto;
  gap: 6px;
  margin-top: 14px;
  font-size: 14px;
  align-items: center;
}
select {
  min-width: 0;
  background: white;
  border: 1px solid #9cbab0;
  padding: 9px 3px;
  border-radius: 9px;
  color: var(--ink);
  font: inherit;
}
button {
  color: var(--teal);
  font-size: 13px;
}
small {
  grid-column: 1/-1;
}
</style>
