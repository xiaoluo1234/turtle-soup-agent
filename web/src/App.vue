<script setup lang="ts">
import QRCode from "qrcode";
import { ref, computed, watch } from "vue";
import {
  BookOpen,
  Users,
  Copy,
  Check,
  X,
  LogOut,
  Anchor,
  LifeBuoy,
  Link2,
} from "lucide-vue-next";
import Room from "./views/Room.vue";
import Lobby from "./views/Lobby.vue";
import { copy } from "./copy";
import { useGame } from "./store";
import { storeToRefs } from "pinia";
const game = useGame();
const { room: r } = storeToRefs(game);
const modal = ref("");
const qr = ref("");
const origin = ref("");
const link = computed(
  () =>
    origin.value +
    "/room/" +
    game.code +
    (game.invite ? "#invite=" + game.invite : ""),
);
const checking = ref(false);
watch(modal, async (value) => {
  if (value !== "invite") return;
  qr.value = "";
  checking.value = true;
  origin.value = "";
  try {
    if (local && !game.cloud) {
      const res = await fetch("/invite-info", {
        cache: "no-store",
        signal: AbortSignal.timeout(4000),
      });
      if (res.ok) origin.value = (await res.json()).origin;
    } else origin.value = location.origin;
    if (origin.value)
      qr.value = await QRCode.toDataURL(link.value, {
        width: 240,
        margin: 2,
        color: { dark: "#183e3b", light: "#ffffff" },
      });
  } catch {
    game.notify("请检查联机入口是否开启");
  } finally {
    checking.value = false;
  }
});
const local = ["localhost", "127.0.0.1", "[::1]"].includes(location.hostname);
</script>

<template>
  <header class="top flex items-center justify-between">
    <div class="flex items-center gap-2">
      <img src="/turtle.svg" class="logo" alt="" /><strong>浮岛推理社</strong>
    </div>
    <div class="flex items-center gap-3">
      <button class="plain" @click="modal = 'help'">
        <BookOpen /> 玩法说明
      </button>
      <button class="plain" v-if="r" @click="modal = 'leave'">
        <LogOut />退出
      </button>
    </div>
  </header>
  <Lobby v-if="!r" />
  <Room v-else @dialog="modal = $event" />
  <footer v-if="!r">
    <Anchor /> 浮岛推理社 <span>✦</span> 用好奇心，捞起真相
    <a v-if="game.cloud || local" href="/admin" style="color: inherit"
      >题库管理</a
    >
  </footer>
  <div class="shade" v-if="modal" @click.self="modal = ''">
    <section class="panel dialog" role="dialog" aria-modal="true">
      <button class="close" aria-label="关闭" @click="modal = ''"><X /></button>
      <template v-if="modal === 'help'"
        ><h2><LifeBuoy /> 玩法说明</h2>
        <h3>01　读汤面</h3>
        <p>
          房主开局后，所有人会看到同一个谜面。可以独自挑战，也可以邀请朋友一起推理。
        </p>
        <h3>02　问问题</h3>
        <p>
          用「提问」询问能用是或否回答的问题。用「讨论」和朋友交流，不消耗判题次数。卡住时可使用全房共享的提示，次数见汤面。
        </p>
        <h3>03　还原真相</h3>
        <p>
          用「还原」说明发生了什么、为什么。还原度达到
          题目设定的及格分，核心事实正确、因果完整且没有矛盾即可通关。
        </p>
        <p class="privacy">
          提问和还原会提交给在线 AI
          裁判，请勿输入隐私信息。房间内消息对其他成员可见。
        </p>
        <button class="primary w-full" @click="modal = ''">
          知道了 <Check /></button
      ></template>
      <template v-if="modal === 'invite'"
        ><h2><Users /> 邀请好友</h2>
        <p>房间号</p>
        <button class="bigcode" @click="copy(game.code)">
          {{ game.code }} <Copy />
        </button>
        <p v-if="checking">正在检查联机地址…</p>
        <template v-else-if="origin">
          <img class="invite-qr" v-if="qr" :src="qr" alt="房间邀请二维码" />
          <p v-if="game.cloud">
            扫码或打开完整链接即可加入。只分享给受邀朋友。
          </p>
          <p v-else>朋友连上同一 Wi-Fi，扫码或打开链接，输入昵称就能加入。</p>
          <input
            class="invite-url"
            aria-label="房间邀请链接"
            readonly
            :value="link"
            @click="($event.target as HTMLInputElement).select()"
          />
          <button class="primary w-full" @click="copy(link)">
            <Link2 />复制邀请链接
          </button>
        </template>
        <template v-else>
          <h3>当前仅本机可用</h3>
          <p>
            ① 电脑和朋友连上同一可信 Wi-Fi。<br />②
            在项目文件夹双击「开启联机.cmd」。<br />③
            在自动打开的页面建房，再点「邀请好友」。
          </p>
          <p class="privacy">
            切换模式会结束当前房间，请在开始游戏前开启联机。
          </p>
          <button
            class="primary w-full"
            @click="copy('node scripts/lan.mjs --open')"
          >
            复制联机命令
          </button>
        </template>
      </template>
      <template v-if="modal === 'leave'"
        ><h2>退出房间？</h2>
        <p>退出后座位会释放。房主离开时，房主身份会自动转交给其他成员。</p>
        <button
          class="primary w-full"
          @click="
            game.leave();
            modal = '';
          "
        >
          确认退出
        </button></template
      >
    </section>
  </div>
  <div class="toast" v-if="game.notice" role="alert">{{ game.notice }}</div>
</template>
