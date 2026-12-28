<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import { ArrowDown } from "lucide-vue-next";

defineProps<{ compact?: boolean }>();
const viewport = ref<HTMLElement>();
const content = ref<HTMLElement>();
const following = ref(true);

function trackPosition() {
  const el = viewport.value;
  if (el?.clientHeight) {
    following.value = el.scrollHeight - el.clientHeight - el.scrollTop <= 2;
  }
}

function jumpToLatest() {
  const el = viewport.value;
  if (!el?.clientHeight) return;
  el.scrollTop = el.scrollHeight;
  following.value = true;
}

// Both incoming messages and panels above the list can move the bottom.
const observer = new ResizeObserver(() => {
  if (following.value) jumpToLatest();
  else trackPosition();
});
onMounted(() => {
  observer.observe(viewport.value!);
  observer.observe(content.value!);
});
onUnmounted(() => observer.disconnect());
</script>

<template>
  <div class="message-list">
    <div ref="viewport" class="viewport" :class="{ feed: !compact }" @scroll="trackPosition">
      <div ref="content" class="content" aria-live="polite">
        <slot />
      </div>
    </div>
    <button
      v-if="!following"
      class="jump"
      type="button"
      title="回到底部"
      aria-label="回到底部"
      @click="jumpToLatest"
    >
      <ArrowDown />
    </button>
  </div>
</template>

<style scoped>
.message-list {
  position: relative;
  flex: 1;
  min-height: 0;
}
.viewport {
  position: absolute;
  inset: 0;
  overflow: auto;
}
.content {
  display: flow-root;
}
.jump {
  position: absolute;
  bottom: 12px;
  left: 50%;
  transform: translateX(-50%);
  width: 36px;
  height: 36px;
  border: 1px solid var(--line);
  border-radius: 50%;
  background: var(--paper);
  box-shadow: 0 2px 8px #1f232922;
}
.jump:hover:not(:disabled) {
  background: var(--soft);
  color: var(--teal);
}
</style>
