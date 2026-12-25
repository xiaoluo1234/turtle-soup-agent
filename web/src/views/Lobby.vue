<script setup lang="ts">
import {
  ArrowRight,
  Dices,
  Plus,
  LogIn,
  Users,
  Bot,
  FileText,
} from "lucide-vue-next";
import { useGame } from "../store";
defineProps<{ notes?: string[] }>();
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
  <main class="lobby feed">
    <div class="date">
      今天
      {{
        new Date().toLocaleTimeString("zh-CN", {
          hour: "2-digit",
          minute: "2-digit",
        })
      }}
    </div>
    <div class="entry">
      <span class="avatar bot"><Bot /></span>
      <div class="intro">
        <b>协作助手 <small>机器人</small></b>
        <p>欢迎加入项目协作群，请创建或加入房间。</p>
        <form class="panel menu" @submit.prevent="game.connect()">
          <div class="banner">
            <h1>海龟汤 · 推理讨论</h1>
            <span><Users />1–8 人参与　·　AI 主持</span>
          </div>
          <div class="fields">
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
                placeholder="请输入群昵称"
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
            <template v-if="!game.joining"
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

            <template v-if="game.joining"
              ><label for="code">房间邀请链接</label>
              <div class="field">
                <input
                  id="code"
                  v-model="game.invitation"
                  autocomplete="off"
                  placeholder="粘贴房主分享的完整邀请链接"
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
          </div>
        </form>
        <a class="admin-link" href="/admin" target="_blank" rel="noopener"
          ><FileText />题库管理</a
        >
      </div>
    </div>
    <div v-for="(note, i) in notes" :key="i" class="entry">
      <span class="avatar">我</span>
      <div>
        <b>个人备注</b>
        <p>{{ note }}</p>
      </div>
    </div>
  </main>
</template>
