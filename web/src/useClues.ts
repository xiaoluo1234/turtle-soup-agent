import { computed, ref, watch, type Ref } from "vue";
import type { EventItem, View } from "./store";

type Clue = {
  key: string;
  number?: number;
  question?: string;
  name?: string;
  answer: string;
};

export function answerKey(e: EventItem) {
  return e.QuestionNo ? "q" + e.QuestionNo : JSON.stringify([e.At, e.Text]);
}

export function useClues(room: Ref<View | undefined>, player: Ref<string>) {
  const open = ref(true);
  // A null override hides an automatic clue across room snapshots.
  const changes = ref<Record<string, Clue | null>>({});
  const storageKey = computed(() => "soup-clues-" + room.value?.Code + "-" + player.value);
  const round = computed(() => room.value?.Round + "-" + room.value?.Started);
  watch([storageKey, round], () => {
    open.value = true;
    changes.value = {};
    try {
      const saved = JSON.parse(sessionStorage.getItem(storageKey.value) || "null");
      if (saved?.round === round.value) changes.value = saved.changes ?? {};
      else sessionStorage.removeItem(storageKey.value);
    } catch {
      // Keep clues usable in memory if storage is unavailable.
    }
  }, { immediate: true });

  const clues = computed(() => {
    const items = new Map<string, Clue>();
    for (const c of room.value?.Clues ?? []) {
      const key = "q" + (c.QuestionNo || c.Question);
      items.set(key, { key, number: c.QuestionNo, question: c.Question, name: c.Name, answer: "是" });
    }
    for (const [key, clue] of Object.entries(changes.value)) {
      if (clue) items.set(key, clue);
      else items.delete(key);
    }
    return items;
  });

  function update(key: string, clue: Clue | null) {
    delete changes.value[key];
    if (clue || room.value?.Clues?.some(c => "q" + (c.QuestionNo || c.Question) === key))
      changes.value[key] = clue;
    try {
      sessionStorage.setItem(storageKey.value, JSON.stringify({ round: round.value, changes: changes.value }));
    } catch {
      // The current page still retains the changes.
    }
  }

  function toggleAnswer(e: EventItem) {
    const key = answerKey(e);
    if (clues.value.has(key)) return update(key, null);
    const question = e.QuestionNo
      ? room.value?.Events.find(item => item.Kind === "ask" && item.QuestionNo === e.QuestionNo)?.Text
      : undefined;
    update(key, { key, number: e.QuestionNo, question, name: e.ReplyTo, answer: e.Text });
    open.value = true;
  }

  return { clues, open, toggleAnswer, remove: (key: string) => update(key, null) };
}
