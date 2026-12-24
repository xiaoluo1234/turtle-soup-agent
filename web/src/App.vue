<script setup lang="ts">
import { ref, computed } from "vue";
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
const link = computed(() => location.origin + "/room/" + game.code);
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
          用「提问」询问能用是或否回答的问题。用「讨论」和朋友交流，不消耗判题次数。卡住时全房共享
          3 次提示。
        </p>
        <h3>03　还原真相</h3>
        <p>
          用「还原」说明发生了什么、为什么。还原度达到
          80%，核心事实正确、因果完整且没有矛盾即可通关。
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
        <p v-if="local">
          当前为本机地址。跨设备请启用局域网入口，在同一网络下分享局域网地址和房间号。
        </p>
        <p v-else>把链接发给同一网络的朋友，输入昵称就能加入。</p>
        <button class="primary w-full" @click="copy(link)">
          <Link2 />{{ local ? "复制本机链接" : "复制邀请链接" }}
        </button></template
      >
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
