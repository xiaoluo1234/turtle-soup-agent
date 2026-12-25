<script setup lang="ts">
import { computed, ref } from "vue";
import {
  Plus,
  Download,
  Upload,
  Sparkles,
  Trash2,
  BookOpen,
  ArrowLeft,
  Search,
  CheckCircle2,
} from "lucide-vue-next";
type Fact = { Text: string; Weight: number; Core: boolean; Hint: string };
type Entry = {
  ID: string;
  Title: string;
  Category: string;
  Difficulty: string;
  Surface: string;
  Solution: string;
  Facts: Fact[];
  HintOrder: number[];
  HintLimit: number;
  Pass: number;
  Published: boolean;
};
type Catalog = { Items: Entry[]; Version: number; Persistent: boolean };
const levels = ["简单", "普通", "困难"];
const password = ref(""),
  catalog = ref<Catalog>(),
  edit = ref<Entry>(),
  busy = ref(""),
  message = ref(""),
  failed = ref(false);
const query = ref(""),
  difficulty = ref(""),
  category = ref(""),
  state = ref(""),
  importing = ref(false),
  raw = ref("");
const original = ref(""),
  order = ref("");
const blank = (): Entry => ({
  ID: "",
  Title: "",
  Category: "",
  Difficulty: "普通",
  Surface: "",
  Solution: "",
  Facts: [],
  HintOrder: [],
  HintLimit: 0,
  Pass: 80,
  Published: false,
});
const items = computed(() => catalog.value?.Items || []);
const categories = computed(() =>
  Array.from(new Set(items.value.map((i) => i.Category))),
);
const published = computed(() => items.value.filter((i) => i.Published).length);
const filtered = computed(() =>
  items.value.filter(
    (i) =>
      (!query.value ||
        [i.Title, i.Surface, i.Category]
          .join(" ")
          .toLowerCase()
          .includes(query.value.trim().toLowerCase())) &&
      (!difficulty.value || difficulty.value === i.Difficulty) &&
      (!category.value || category.value === i.Category) &&
      (!state.value || (state.value === "已发布") === i.Published),
  ),
);
const sum = computed(
  () => edit.value?.Facts.reduce((v, f) => v + Number(f.Weight), 0) || 0,
);
const dirty = computed(
  () =>
    !!edit.value &&
    original.value !== JSON.stringify([edit.value, order.value]),
);
window.addEventListener("beforeunload", (e) => {
  if (dirty.value || processing.value) {
    e.preventDefault();
    e.returnValue = "";
  }
});
async function api<T>(path: string, body?: unknown): Promise<T> {
  const r = await fetch("/api/admin/" + path, {
    method: body ? "POST" : "GET",
    headers: {
      Authorization: "Bearer " + encodeURIComponent(password.value),
      "Content-Type": "application/json",
    },
    body: body ? JSON.stringify(body) : undefined,
    cache: "no-store",
  });
  if (!r.ok)
    throw Error(
      r.headers.get("content-type")?.includes("text/plain")
        ? (await r.text()).trim()
        : "请求失败，请稍后重试",
    );
  return r.json();
}
async function run(label: string, task: () => Promise<void>) {
  if (busy.value) return;
  busy.value = label;
  message.value = "";
  failed.value = false;
  try {
    await task();
  } catch (e) {
    failed.value = true;
    message.value = e instanceof Error ? e.message : "操作失败";
  } finally {
    busy.value = "";
  }
}
function load() {
  run("读取题库", async () => {
    catalog.value = await api<Catalog>("puzzles");
  });
}
function open(item = blank()) {
  edit.value = JSON.parse(
    JSON.stringify({
      ...item,
      Facts: item.Facts || [],
      HintOrder: item.HintOrder || [],
    }),
  );
  order.value = (item.HintOrder || []).join(",");
  original.value = JSON.stringify([edit.value, order.value]);
  message.value = "";
  window.scrollTo(0, 0);
}
function back() {
  if (dirty.value && !confirm("放弃尚未保存的修改？")) return;
  edit.value = undefined;
  importing.value = false;
  message.value = "";
}
function analyze() {
  if (
    !edit.value ||
    (edit.value.Facts.length &&
      !confirm("重新分析会替换当前编辑区的事实、提示和分值，继续吗？"))
  )
    return;
  run("AI 正在分析", async () => {
    const result = await api<Entry>("analyze", edit.value);
    edit.value = { ...result, Published: edit.value!.Published };
    order.value = (result.HintOrder || []).join(",");
    message.value = "分析完成，请核对事实和提示后保存。";
  });
}
async function apply(change: { Items?: Entry[]; Delete?: string }) {
  catalog.value = await api<Catalog>("puzzles", {
    Version: catalog.value!.Version,
    ...change,
  });
}
function save(publish: boolean) {
  run("保存中", async () => {
    const item = {
      ...edit.value!,
      Published: publish,
      HintOrder: order.value.trim()
        ? order.value
            .trim()
            .split(/[,，、\s]+/)
            .map(Number)
        : [],
    };
    if (item.HintOrder.some((i) => !Number.isInteger(i) || i < 1))
      throw Error("提示顺序请填写从 1 开始的事实编号");
    if (
      item.Published &&
      !confirm("确认已审核题目？保存后新对局将使用此版本。")
    )
      return;
    await apply({ Items: [item] });
    const saved = items.value.find((i) => i.Title === item.Title.trim())!;
    open(saved);
    message.value = publish
      ? "发布成功，房主刷新题库即可选用。"
      : "草稿已保存。";
  });
}
function remove(item: Entry) {
  if (
    !confirm(
      item.Published
        ? "下架后新对局将无法选用这道题。继续？"
        : "确定永久删除《" + item.Title + "》？",
    )
  )
    return;
  run("更新题库", async () => {
    await apply(
      item.Published
        ? { Items: [{ ...item, Published: false }] }
        : { Delete: item.ID },
    );
    message.value = item.Published ? "已下架为草稿" : "已删除";
  });
}
function exportFile(template = false) {
  const content = template
    ? [
        {
          Title: "标题",
          Category: "生活",
          Difficulty: "普通",
          Surface: "在这里填写汤面",
          Solution: "在这里填写完整汤底",
        },
      ]
    : items.value;
  const a = document.createElement("a");
  a.href = URL.createObjectURL(
    new Blob([JSON.stringify(content, null, 2)], { type: "application/json" }),
  );
  a.download = template
    ? "题库模板.json"
    : "海龟汤题库-" + new Date().toISOString().slice(0, 10) + ".json";
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 1000);
}
async function file(e: Event) {
  const f = (e.target as HTMLInputElement).files?.[0];
  if (f) raw.value = await f.text();
}
const processing = ref(false);
const stopRequested = ref(false);
const results = ref<{ id: string; title: string; error: string }[]>([]);
const drafts = computed(() => filtered.value.filter((e) => !e.Published));
const pending = computed(() => {
  const ids = new Set(results.value.filter((r) => r.error).map((r) => r.id));
  return items.value.filter((e) => !e.Published && ids.has(e.ID));
});

function authorizeBatch(count: number, skipped = 0) {
  return confirm(
    (skipped ? `将跳过 ${skipped} 道同名题。\n` : "") +
      `确认批量审核通过 ${count} 道题？将逐题调用 AI 重新生成关键点、提示和分值，产生模型费用。通过校验后直接发布，失败的保留为草稿。`,
  );
}

// The analysis endpoint only accepts one request at a time. Persist each
// success before advancing so closing the page leaves recoverable drafts.
async function processDrafts(entries: Entry[]) {
  processing.value = true;
  stopRequested.value = false;
  results.value = entries.map((e) => ({
    id: e.ID,
    title: e.Title,
    error: "待处理",
  }));
  let publishedCount = 0;
  try {
    for (const [index, entry] of entries.entries()) {
      if (stopRequested.value) break;
      const row = results.value[index];
      const label = `${index + 1}/${entries.length} · 《${entry.Title}》`;
      let submitting = false;
      try {
        busy.value = "AI 分析关键点 " + label;
        row.error = "分析中";
        const analyzed = await api<Entry>("analyze", entry);
        busy.value = "提交审核并发布 " + label;
        submitting = true;
        row.error = "提交中";
        const version = catalog.value!.Version;
        await apply({ Items: [{ ...analyzed, ID: entry.ID, Published: true }] });
        row.error = "";
        publishedCount++;
        if (catalog.value!.Version !== version + 1) break;
      } catch (e) {
        row.error = e instanceof Error ? e.message : "操作失败";
        // A failed write may have reached the server. Check the version
        // before paying for any further analysis.
        if (submitting) {
          const latest = await api<Catalog>("puzzles");
          if (latest.Version !== catalog.value!.Version) {
            catalog.value = latest;
            break;
          }
        }
      }
    }
    failed.value = publishedCount !== entries.length;
    message.value = `本批共 ${entries.length} 题，已发布 ${publishedCount} 题。` +
      (failed.value ? "请核对未完成的题目。" : "");
  } finally {
    processing.value = false;
  }
}
function publishDrafts(entries: Entry[]) {
  if (!busy.value && entries.length && authorizeBatch(entries.length))
    run("准备分析", () => processDrafts(entries));
}
function batch(publish: boolean) {
  run("导入草稿", async () => {
    let rows;
    try {
      rows = JSON.parse(raw.value);
    } catch {
      throw Error("JSON 格式有误，请参考模板");
    }
    if (!Array.isArray(rows) || !rows.length)
      throw Error("请提供非空 JSON 数组");
    const existing = new Set(items.value.map((e) => e.Title.toLowerCase()));
    const knownIDs = new Set(items.value.map((e) => e.ID));
    const fresh: Entry[] = [];
    for (const [index, r] of rows.entries()) {
      if (typeof r?.Title !== "string" || !r.Title.trim())
        throw Error(`第 ${index + 1} 题缺少标题 Title`);
      if (existing.has(r.Title.trim().toLowerCase())) continue;
      // Go decodes JSON keys case-insensitively. Never import IDs or status.
      const entry = blank();
      for (const key of Object.keys(entry)) {
        if (key !== "ID" && key !== "Published" && Object.hasOwn(r, key))
          Object.assign(entry, { [key]: r[key] });
      }
      fresh.push(entry);
    }
    const skipped = rows.length - fresh.length;
    if (!fresh.length) throw Error("题目已存在，未覆盖任何内容");
    if (publish) {
      if (!authorizeBatch(fresh.length, skipped)) return;
    } else if (skipped && !confirm(`将跳过 ${skipped} 道同名题。继续？`))
      return;
    const version = catalog.value!.Version;
    await apply({ Items: fresh });
    raw.value = "";
    importing.value = false;
    results.value = [];
    query.value = category.value = difficulty.value = "";
    state.value = publish ? "" : "草稿";
    if (publish) {
      if (catalog.value!.Version !== version + 1)
        throw Error("导入后题库发生变更，请核对草稿后再批量发布");
      const added = items.value.filter((e) => !knownIDs.has(e.ID));
      if (added.length !== fresh.length || added.some((e) => e.Published))
        throw Error("请核对导入的草稿后再批量发布");
      await processDrafts(added);
    } else {
      message.value = `已导入 ${fresh.length} 道草稿，跳过 ${skipped} 道。`;
    }
  });
}
</script>
<template>
  <header class="top flex justify-between items-center">
    <a href="/" class="brand"
      ><img src="/work.svg" class="logo" alt="" />项目协作群</a
    ><a href="/">返回游戏 ↗</a>
  </header>
  <main class="admin">
    <form v-if="!catalog" class="panel auth" @submit.prevent="load">
      <BookOpen />
      <h2>题库管理</h2>
      <p>仅限管理员使用。玩家请返回游戏大厅。</p>
      <label
        >管理员密码<input
          v-model="password"
          type="password"
          required
          autocomplete="current-password"
      /></label>
      <button class="primary w-full" :disabled="!!busy">进入题库</button>
    </form>
    <template v-else>
      <p v-if="!catalog.Persistent" class="warning">
        当前为临时题库，重启后修改会丢失。请及时导出备份。
      </p>
      <fieldset :disabled="!!busy">
        <section v-if="edit">
          <div class="bar">
            <button @click="back"><ArrowLeft />题库</button
            ><b>{{ edit.Published ? "已发布" : edit.ID ? "草稿" : "新题" }}</b>
          </div>
          <div class="columns">
            <div class="panel block">
              <h2>故事</h2>
              <label
                >标题<input
                  maxlength="60"
                  v-model="edit.Title"
                  placeholder="例如 消失的灯光"
              /></label>
              <div class="row">
                <label
                  >分类<input
                    maxlength="20"
                    v-model="edit.Category"
                    list="cats"
                    placeholder="生活、悬疑…"
                  /><datalist id="cats">
                    <option v-for="c in categories" :key="c">{{ c }}</option>
                  </datalist></label
                >
                <label
                  >难度<select v-model="edit.Difficulty">
                    <option v-for="d in levels" :key="d">{{ d }}</option>
                  </select></label
                >
              </div>
              <label
                >汤面<textarea
                  v-model="edit.Surface"
                  rows="4"
                  maxlength="1500"
                  placeholder="玩家开局看到的谜面"
                ></textarea>
              </label>
              <label
                >汤底<textarea
                  v-model="edit.Solution"
                  rows="6"
                  maxlength="3000"
                  placeholder="写清人物、经过和关键因果"
                ></textarea>
              </label>
              <button
                class="smallbtn w-full"
                @click="analyze"
                :disabled="
                  !edit.Title.trim() ||
                  !edit.Surface.trim() ||
                  !edit.Solution.trim()
                "
              >
                <Sparkles />AI 分析题目
              </button>
              <p>
                分析会把故事发送给已配置的模型，按用量计费。修改汤底后请重新核对评分。
              </p>
            </div>
            <div class="panel block">
              <div class="bar">
                <h2>评分与提示</h2>
                <b :class="{ bad: sum !== 100 }">{{ sum }} / 100 分</b>
              </div>
              <p v-if="!edit.Facts.length">
                先分析题目，或手动添加关键事实。玩家需要命中所有核心事实才能通关。
              </p>
              <div class="fact" v-for="(f, i) in edit.Facts" :key="i">
                <div class="bar">
                  <b>事实 {{ i + 1 }}</b
                  ><label><input type="checkbox" v-model="f.Core" /> 核心</label
                  ><label
                    >分值
                    <input
                      class="points"
                      type="number"
                      min="1"
                      max="100"
                      v-model.number="f.Weight"
                  /></label>
                  <button
                    :aria-label="'删除事实' + (i + 1)"
                    @click="
                      edit.Facts.splice(i, 1);
                      order = '';
                      edit.HintLimit = 0;
                    "
                  >
                    <Trash2 />
                  </button>
                </div>
                <input
                  aria-label="事实内容"
                  v-model="f.Text"
                  maxlength="300"
                  placeholder="玩家需要推理出的事实"
                />
                <input
                  aria-label="提示内容"
                  v-model="f.Hint"
                  maxlength="200"
                  placeholder="对应提示，避免直接剧透"
                />
              </div>
              <button
                class="add"
                @click="
                  edit.Facts.push({
                    Text: '',
                    Weight: 0,
                    Hint: '',
                    Core: false,
                  })
                "
                :disabled="edit.Facts.length >= 20"
              >
                <Plus />添加事实
              </button>
              <label
                >提示顺序（由弱到强）<input
                  v-model="order"
                  placeholder="输入事实编号，例如 3,1,2"
              /></label>
              <div class="row">
                <label
                  >提示次数<input
                    type="number"
                    min="0"
                    v-model.number="edit.HintLimit"
                /></label>
                <label
                  >及格分<input
                    type="number"
                    min="1"
                    max="100"
                    v-model.number="edit.Pass"
                /></label>
              </div>
            </div>
          </div>
          <div class="actions">
            <button
              class="smallbtn"
              v-if="!edit.Published"
              @click="save(false)"
            >
              保存草稿
            </button>
            <button class="primary" v-if="edit.ID" @click="save(true)">
              <CheckCircle2 />{{
                edit.Published ? "更新已发布题目" : "审核并发布"
              }}
            </button>
          </div>
        </section>
        <section class="panel block" v-else-if="importing">
          <div class="bar">
            <button @click="back"><ArrowLeft />返回</button
            ><button @click="exportFile(true)">下载模板</button>
          </div>
          <h2>批量导入</h2>
          <p>
            支持 JSON
            数组或题库备份。同名题目会跳过。仅导入草稿不收费。选择一键发布会先保存草稿，再由 AI 逐题生成关键点、提示和分值，校验通过后自动发布。请保持页面打开。
          </p>
          <input type="file" accept=".json" @change="file" /><textarea
            rows="12"
            v-model="raw"
            placeholder="选择文件或粘贴 JSON 数组"
          ></textarea>
          <div class="actions">
            <button @click="batch(false)">仅导入草稿</button>
            <button class="primary" @click="batch(true)">
              <Sparkles />一键导入、AI 分析并审核发布
            </button>
          </div>
        </section>
        <section v-else>
          <div class="bar">
            <h2>题库管理</h2>
            <button
              @click="
                password = '';
                catalog = undefined;
                message = '';
                results = [];
                raw = '';
              "
            >
              退出管理
            </button>
          </div>
          <div class="tools">
            <button class="primary" @click="open()"><Plus />新增题目</button
            ><button
              class="smallbtn"
              @click="
                importing = true;
                message = '';
              "
            >
              <Upload />批量导入</button
            ><button @click="exportFile(false)"><Download />导出备份</button>
          </div>
          <div class="filters">
            <label class="search"
              ><Search /><input
                v-model="query"
                placeholder="搜索标题、汤面或分类"
            /></label>
            <select aria-label="分类" v-model="category">
              <option value="">全部分类</option>
              <option v-for="c in categories" :key="c">{{ c }}</option>
            </select>
            <select aria-label="难度" v-model="difficulty">
              <option value="">全部难度</option>
              <option v-for="d in levels" :key="d">{{ d }}</option>
            </select>
            <select aria-label="状态" v-model="state">
              <option value="">全部状态</option>
              <option>已发布</option>
              <option>草稿</option>
            </select>
          </div>
          <div class="bar">
            <p>
              共 {{ items.length }} 题 · 已发布 {{ published }} · 草稿
              {{ items.length - published }}
            </p>
            <button @click="load">刷新</button>
          </div>
          <div v-if="state === '草稿' && drafts.length" class="actions">
            <button class="primary" @click="publishDrafts(drafts)">
              <Sparkles />AI 分析并审核发布当前筛选的 {{ drafts.length }} 道草稿
            </button>
          </div>
          <div v-if="results.length" class="panel block mb-4">
            <div class="bar">
              <b>本批已发布 {{ results.filter(r => !r.error).length }} / {{ results.length }}</b>
              <button v-if="pending.length && !processing" class="add" @click="publishDrafts(pending)">
                重试未完成的 {{ pending.length }} 道草稿
              </button>
              <button v-if="!processing" @click="results = []">收起结果</button>
            </div>
            <div class="max-h-48 overflow-auto">
              <p v-for="r in results" :key="r.id" :class="{ bad: r.error && !processing }">
                《{{ r.title }}》{{ r.error || "审核通过，已发布" }}
              </p>
            </div>
          </div>
          <div class="panel list">
            <div v-for="i in filtered" :key="i.ID" class="entry">
              <div>
                <b>{{ i.Title }}</b>
                <p>
                  {{ i.Category }} · {{ i.Difficulty }} ·
                  {{ i.Facts?.length || 0 }} 条事实
                </p>
              </div>
              <span :class="{ live: i.Published }">{{
                i.Published ? "已发布" : "草稿"
              }}</span>
              <button @click="open(i)">
                {{ i.Published ? "编辑" : "审核" }}</button
              ><button @click="remove(i)">
                {{ i.Published ? "下架" : "删除" }}
              </button>
            </div>
            <p v-if="!filtered.length" class="empty">没有符合条件的题目</p>
          </div>
        </section>
      </fieldset>
    </template>
    <div
      class="feedback"
      v-if="message || busy"
      :class="{ error: failed }"
      role="status"
    >
      {{ busy || message
      }}<button v-if="processing" :disabled="stopRequested" @click="stopRequested = true">
        {{ stopRequested ? "正在停止" : "本题完成后停止" }}
      </button><button v-if="!busy" @click="message = ''">关闭</button>
    </div>
  </main>
</template>
<style scoped>
.admin {
  max-width: 1080px;
  width: 100%;
  margin: 32px auto 100px;
}
a {
  color: inherit;
  font-weight: 700;
  text-decoration: none;
}
.brand,
.tools,
.actions,
.filters,
.bar,
.row,
.search {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}
.auth {
  max-width: 425px;
  margin: 8vh auto;
  padding: 32px;
}
.auth > svg {
  width: 42px;
  height: 42px;
  color: var(--teal);
  margin-bottom: 16px;
}
p {
  color: #646a73;
  font-size: 14px;
  line-height: 1.7;
  margin: 6px 0;
}
fieldset {
  border: 0;
  min-width: 0;
  padding: 0;
  margin: 0;
}
.bar {
  justify-content: space-between;
  margin: 12px 0;
}
.tools {
  margin: 20px 0 24px;
}
.primary {
  margin: 0;
}
.filters {
  display: grid;
  grid-template-columns: 2fr repeat(3, 1fr);
}
label {
  min-width: 0;
}
.search {
  position: relative;
  margin: 0;
}
.search svg {
  position: absolute;
  left: 12px;
}
.search input {
  padding-left: 42px;
}
input:not([type="checkbox"]),
textarea,
select {
  background: white;
  border: 1px solid #dee0e3;
  border-radius: 10px;
  display: block;
  width: 100%;
  min-width: 0;
  padding: 11px;
  margin: 6px 0;
  font: inherit;
  font-weight: 400;
  color: inherit;
}
textarea {
  resize: vertical;
}
.columns {
  display: grid;
  grid-template-columns: 1fr 1.15fr;
  gap: 22px;
  align-items: start;
}
.block,
.list {
  padding: 24px;
  min-width: 0;
}
.entry {
  display: grid;
  grid-template-columns: 1fr auto auto auto;
  gap: 20px;
  align-items: center;
  padding: 16px 0;
  border-bottom: 1px solid #dee0e3;
  overflow-wrap: anywhere;
}
.entry:last-child {
  border: 0;
}
.entry span {
  padding: 4px 9px;
  font-size: 13px;
  border-radius: 12px;
  background: #fce5cf;
}
.entry .live {
  background: #d9f1da;
  color: #126451;
}
.entry button,
.add {
  color: var(--teal);
}
.empty {
  text-align: center;
  padding: 30px;
}
.fact {
  border-top: 1px dashed #a4bda9;
  padding: 4px 0 10px;
}
.fact label {
  margin: 0;
}
.fact input.points[type="number"] {
  width: 65px;
  display: inline-block;
  margin: 0;
  padding: 6px;
}
.row > label {
  flex: 1;
}
.actions {
  justify-content: flex-end;
  margin: 24px 0;
}
.bad,
.warning {
  color: #9a3117;
}
.feedback {
  position: fixed;
  bottom: 18px;
  left: 50%;
  transform: translateX(-50%);
  padding: 14px 20px;
  color: white;
  background: #3370ff;
  box-shadow: 0 5px 20px #1335;
  border-radius: 14px;
  max-width: 92vw;
  width: max-content;
  z-index: 5;
}
.feedback button {
  margin-left: 18px;
}
.error {
  background: #92391e;
}
@media (max-width: 740px) {
  .admin {
    margin-top: 10px;
  }
  .columns {
    grid-template-columns: 1fr;
  }
  .filters {
    grid-template-columns: repeat(3, 1fr);
    gap: 6px;
  }
  .search {
    grid-column: 1/-1;
  }
  .tools,
  .entry,
  .bar {
    gap: 9px;
    font-size: 14px;
  }
  .entry {
    grid-template-columns: minmax(0, 1fr) auto auto auto;
  }
  .block,
  .list,
  .auth {
    padding: 15px;
  }
  .entry span {
    padding: 3px 5px;
    font-size: 12px;
  }
  .tools button {
    padding: 8px;
  }
  .fact .bar {
    gap: 6px;
  }
  .brand {
    gap: 6px;
  }
}
</style>
