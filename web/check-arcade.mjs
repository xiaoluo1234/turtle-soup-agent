import { chromium } from "playwright-core";
import assert from "node:assert/strict";
const browser = await chromium.launch({
  executablePath: process.env.SOUP_CHROME,
  channel: process.env.SOUP_CHROME ? undefined : "msedge",
});
try {
  const a = await browser.newPage({ viewport: { width: 1366, height: 850 } });
  const b = await browser.newPage({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  });
  const c = await browser.newPage();
  const errors = [];
  for (const p of [a, b, c]) {
    p.on("pageerror", (e) => errors.push(e.message));
    p.setDefaultTimeout(10000);
    await p.goto(process.env.SOUP_TEST_URL || "http://127.0.0.1:10000");
  }
  async function enter(p, title, code) {
    if (p === b) await p.click(".mobile");
    await p.locator(".thread").filter({ hasText: title }).click();
    const form = p.locator(".arcade:visible form");
    if (code) {
      await form.getByText("加入房间").click();
      await form.getByPlaceholder("输入好友分享的房间码").fill(code);
    }
    await form.getByPlaceholder("请输入群昵称").fill(p === a ? "小蓝" : p === b ? "小红" : "小黄");
    await form.locator(".primary").click();
    return p.locator(".arcade:visible .bar b").innerText();
  }
  await enter(b, "你画我猜", await enter(a, "你画我猜"));
  await a.getByText("开始游戏", { exact: true }).click();
  async function choose(painter, guesser, level) {
    const option = (p) => p.locator(".level-picker button").filter({ hasText: level });
    await option(guesser).waitFor();
    assert(await option(guesser).isDisabled());
    assert(await painter.locator(".level-picker").evaluate(el => el.scrollWidth <= el.clientWidth));
    await option(painter).click();
    await painter.waitForSelector("canvas.pen");
    await guesser.waitForSelector("canvas");
  }
  await choose(a, b, "困难");
  const word = (await a.locator(".arcade:visible .status").innerText())
    .split("·")
    .at(-1)
    .trim();
  assert.equal(word.length, 4);
  assert(!(await b.locator(".arcade:visible").innerText()).includes(word));
  const box = await a.locator("canvas").boundingBox();
  await a.mouse.move(box.x + 20, box.y + 20);
  await a.mouse.down();
  await a.mouse.move(box.x + 150, box.y + 120, { steps: 15 });
  await a.mouse.up();
  await b.waitForFunction(() =>
    document
      .querySelector("canvas")
      .getContext("2d")
      .getImageData(0, 0, 800, 450)
      .data.some((x) => x),
  );
  for (let i = 0; i < 12; i++) {
    await b.fill(".guess input", "猜测" + i);
    await b.click(".guess button");
  }
  await b.locator(".arcade li").filter({ hasText: "猜测11" }).waitFor();
  await enter(c, "你画我猜", await a.locator(".arcade .bar b").innerText());
  await c.locator(".guess input").waitFor();
  assert.equal(await c.locator(".arcade li").count(), 12);
  assert(!(await c.locator(".arcade").innerText()).includes(word));
  await c.waitForFunction(() => document.querySelector("canvas")?.getContext("2d")
    .getImageData(0, 0, 800, 450).data.some(x => x));
  await c.fill(".guess input", "新玩家");
  await c.click(".guess button");
  await a.locator(".arcade li").filter({ hasText: "新玩家" }).waitFor();
  await b.fill(".guess input", word);
  await b.click(".guess button");
  await a.getByText(/猜对了！猜中 \+6，画师 \+3/).waitFor();
  await c.getByText("开始下一局").click();
  await choose(b, a, "普通");
  const action = (await b.locator(".arcade:visible .status").innerText()).split("·").at(-1).trim();
  assert.notEqual(action, word);
  await a.fill(".guess input", action);
  await a.click(".guess button");
  await b.getByText(/猜对了！猜中 \+4，画师 \+2/).waitFor();
  assert.deepEqual(await a.locator(".players-row small").allTextContents().then(rows => rows.map(row => row.match(/\d+/)[0])), ["7", "8", "0"]);
  await a.getByText("开始下一局").click();
  await choose(c, b, "简单");
  await c.getByText("跳过", { exact: true }).click();
  await b.getByText(/本轮已跳过/).waitFor();
  assert.deepEqual(errors, []);
  console.log("PASS drawing, difficulty, scoring, skip and rotation");
  await enter(b, "斗地主", await enter(a, "斗地主"));
  await a.getByText("开始游戏", { exact: true }).click();
  await a.waitForSelector(".hand button");
  await a.keyboard.press("F8");
  await a.waitForSelector(".hand", { state: "hidden" });
  await a.keyboard.press("F8");
  await a.waitForSelector(".hand");
  for (const p of [a, b]) {
    assert(
      await p.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
    await p.screenshot({
      path: "data/cards" + (p === a ? "desktop" : "mobile") + ".png",
    });
  }
  for (let i = 0; i < 110; i++) {
    await Promise.race(
      [a, b].map((p) =>
        p.waitForSelector(
          ".arcade:visible .tools button, .arcade:visible .status button",
        ),
      ),
    );
    if (await a.locator(".status button").isVisible()) break;
    const p = (await a.locator(".tools button").first().isVisible()) ? a : b;
    const tools = p.locator(".arcade:visible .tools");
    if (await tools.getByText("3 分").isVisible())
      await tools.getByText("3 分").click();
    else {
      await tools.getByText("提示").click();
      const play = tools.getByText("出牌");
      await ((await play.isEnabled()) ? play : tools.getByText("不出")).click();
    }
    await p.waitForTimeout(90);
  }
  await a.getByText(/获胜/).filter({ visible: true }).first().waitFor();
  assert.deepEqual(errors, []);
  console.log("PASS bidding, play, bots, F8 and result");
} finally {
  await browser.close();
}
