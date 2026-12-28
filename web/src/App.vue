<script setup lang="ts">
import QRCode from "qrcode";
import { ref, computed, watch } from "vue";
import { Users, Check, X, LifeBuoy, Link2 } from "lucide-vue-next";
import Workspace from "./Workspace.vue";
import Room from "./views/Room.vue";
import Lobby from "./views/Lobby.vue";
import { copy } from "./copy";
import { useGame } from "./store";
import { storeToRefs } from "pinia";
const game = useGame();
const { room: r } = storeToRefs(game);
const modal = ref("");
const covered = ref(false);
const qr = ref("");

const link = computed(
  () =>
    location.origin +
    "/room/" +
    game.code +
    (game.invite ? "#invite=" + game.invite : ""),
);
const checking = ref(false);
watch(modal, async (value) => {
  if (value !== "invite") return;
  qr.value = "";
  checking.value = true;

  try {
    qr.value = await QRCode.toDataURL(link.value, {
      width: 240,
      margin: 2,
      color: { dark: "#183e3b", light: "#ffffff" },
    });
  } catch {
    game.notify("二维码生成失败，请复制邀请链接");
  } finally {
    checking.value = false;
  }
});
</script>

<template>
  <Workspace
    @cover="covered = $event"
    @dialog="modal = $event"
    v-slot="{ notes }"
  >
    <Lobby v-if="!r" :notes="notes" />
    <Room v-else @dialog="modal = $event" />
  </Workspace>
  <div class="shade" v-if="modal" @click.self="modal = ''">
    <section class="panel dialog" role="dialog" aria-modal="true">
      <button class="close" aria-label="关闭" @click="modal = ''"><X /></button>
      <template v-if="modal === 'help'"
        ><h2><LifeBuoy /> 玩法说明</h2>
        <h3>01　读汤面</h3>
        <p>
          任意成员选题开局后，所有人会看到同一个谜面。开局后仍可邀请朋友，新成员能查看本局全部对话。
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
        <h3>04　结算排行</h3>
        <p>
          通关后，所有成员都能在排行榜上方选题并点击「开始下一局」。参与提问判定或还原的玩家上榜。首次确认的事实权重占 40%，个人最高还原度占 40%，命中新事实的提问比例占 20%。回答「否」也可能确认事实，一问命中多条只算一次精准命中。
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
        <strong class="bigcode">{{ game.code }}</strong>
        <p v-if="checking">正在生成二维码…</p>
        <img v-if="qr" class="invite-qr" :src="qr" alt="房间邀请二维码" />
        <p>
          扫码或打开完整邀请链接加入。仅凭房间号无法加入，请只分享给受邀朋友。
        </p>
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
  <div class="toast" v-if="game.notice && !covered" role="alert">
    {{ game.notice }}
  </div>
</template>
