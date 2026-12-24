<script setup lang="ts">
import {
  ArrowRight,
  Dices,
  Plus,
  LogIn,
  Users,
  Compass,
  Waves,
} from "lucide-vue-next";
import { useGame } from "../store";
const game = useGame();
function randomName() {
  const words = [
    "勇敢",
    "迷糊",
    "机灵",
    "慢吞吞",
    "好奇",
    "摸鱼",
    "沉默",
    "深海",
    "瞌睡",
    "快乐",
  ];
  const animals = [
    "海星",
    "小虾",
    "海獭",
    "水母",
    "章鱼",
    "鲸鱼",
    "小蟹",
    "海豹",
  ];
  const pick = (a: string[]) => a[Math.floor(Math.random() * a.length)];
  game.name = pick(words) + pick(animals);
}
</script>
<template>
  <main class="lobby">
    <section class="cover">
      <img src="/island.svg" alt="戴侦探帽的小海龟在海面举着放大镜" />
      <div class="stamp"><Compass /> ISLAND MYSTERY CLUB</div>
    </section>
    <section class="intro">
      <div class="eyebrow"><span></span> AI 主持 · 多人推理 <Waves /></div>
      <h1>海龟汤<span>。</span></h1>
      <p class="sub">
        一段离奇的故事，几个是非问题。<br />和朋友一起，拼出藏在汤底的真相。
      </p>
      <form class="panel menu" @submit.prevent="game.connect()">
        <div class="switch">
          <button
            type="button"
            :class="{ current: !game.joining }"
            @click="game.joining = false"
          >
            <Plus />创建房间
          </button>
          <button
            type="button"
            :class="{ current: game.joining }"
            @click="game.joining = true"
          >
            <LogIn />加入房间
          </button>
        </div>
        <label for="name">你的昵称</label>
        <div class="field">
          <input
            id="name"
            placeholder="取个侦探代号"
            v-model="game.name"
            maxlength="12"
            autocomplete="nickname"
          /><button
            title="随机昵称"
            aria-label="随机昵称"
            type="button"
            @click="randomName"
          >
            <Dices />
          </button>
        </div>
        <template v-if="game.cloud && !game.joining"
          ><label for="host-password">房主口令</label>
          <div class="field">
            <input
              type="password"
              id="host-password"
              v-model="game.password"
              required
              autocomplete="current-password"
              placeholder="仅房主建房需要"
            /></div
        ></template>
        <p v-if="game.cloud && game.joining && !game.invite">
          请直接打开房主分享的完整邀请链接。
        </p>
        <template v-if="game.joining"
          ><label for="code">房间号</label>
          <div class="field">
            <input
              id="code"
              v-model="game.code"
              inputmode="numeric"
              maxlength="6"
              placeholder="输入 6 位房间号"
            /></div
        ></template>
        <button class="primary w-full" :disabled="game.status !== 'idle'">
          {{
            game.status !== "idle"
              ? "正在连接…"
              : game.joining
                ? "加入房间"
                : "创建房间"
          }}<ArrowRight />
        </button>
      </form>
      <p class="fine"><Users /> 1–8 人 · 支持单人挑战</p>
    </section>
  </main>
</template>
