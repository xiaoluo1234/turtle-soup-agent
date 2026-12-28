// Run against a disposable web server. --live also calls DeepSeek.
import { chromium } from "playwright-core";
import assert from "node:assert/strict";
const browser = await chromium.launch({
  executablePath:
    process.env.SOUP_CHROME ||
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
});
const base = process.env.SOUP_TEST_URL || "http://127.0.0.1:10000";
const pause = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const errors = [];
try {
  const a = await browser.newPage({ viewport: { width: 1366, height: 850 } });
  const b = await browser.newPage({
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  });
  for (const page of [a, b]) {
    page.on("pageerror", (err) => errors.push(err.message));
    page.setDefaultTimeout(9000);
    await page.goto(base);
    await page.locator("#name").waitFor();
    await page.screenshot({
      path: page === a ? "data/home.png" : "data/mobile.png",
      fullPage: true,
    });
  }
  await a.fill("#name", "乌龙茶");

  await a.locator("button.primary").click();
  await a.waitForURL("**/room/*");
  {
    await a.getByRole("button", { name: "邀请好友" }).click();
    const link = await a.getByLabel("房间邀请链接").inputValue();
    assert.ok(link.includes("#invite=") && link === a.url());
    await a.getByAltText("房间邀请二维码").waitFor();
    await a.getByLabel("关闭", { exact: true }).click();
    await b.goto(link.split("#")[0]);
    await b.fill("#name", "无邀请");
    await b.locator("button.primary").click();
    await b.getByText("请使用房主分享的完整邀请链接").waitFor();
    await b.goto(base);
    console.log("PASS open creation, invitation and missing-token rejection");
  }
  await b.getByRole("button", { name: "加入房间", exact: true }).click();
  await b.fill("#code", a.url());
  await b.fill("#name", "小绿");
  await b.locator("button.primary").click();
  await a.getByText("2 / 8 在线").waitFor();
  const puzzles = await (await a.request.get(base + "/api/puzzles")).json();
  for (const page of [a, b]) {
    await page.getByRole("button", { name: "选题", exact: true }).click();
    const dialog = page.getByRole("dialog", { name: "选择题目" });
    await dialog.locator(".card").first().waitFor();
    assert.deepEqual(await dialog.locator(".surface").allTextContents(), puzzles.map(p => p.Surface));
    assert.ok(await dialog.evaluate(el => el.scrollWidth <= el.clientWidth));
  }
  const choice = (page) => page.locator("dialog .card").filter({ hasText: "消失的灯光" }).first();
  await b.getByLabel("搜索标题或汤面").fill("消失的灯光");
  await choice(b).getByText("推荐", { exact: true }).click();
  await choice(a).getByText("小绿 推荐").waitFor();
  await choice(b).getByText("撤回推荐").waitFor();
  await choice(b).getByText("选这题").click();
  await pause(300);
  await b.getByText("开始游戏", { exact: true }).click();
  await b.getByText("消失的灯光").waitFor();
  await b.reload();
  await b.getByText("消失的灯光").waitFor();
  await b.getByText("讨论", { exact: true }).click();
  async function send(p, text) {
    await pause(400);
    await p.fill("textarea", text);
    await p.getByRole("button", { name: "发送" }).click();
  }
  await send(b, "今晚一起推理吧");
  await a.getByText("今晚一起推理吧").waitFor();
  const late = await browser.newPage();
  await late.goto(a.url());
  await late.fill("#name", "晚到");
  await late.locator("button.primary").click();
  await late.getByText("今晚一起推理吧").waitFor();
  await late.getByRole("button", { name: "退出", exact: true }).click();
  await late.getByText("确认退出").click();
  await late.close();
  await a.fill(".composer textarea", "保留我的草稿");
  await a.getByTitle("玩法说明").click();
  await a.keyboard.press("F8");
  await a.getByRole("dialog").waitFor({ state: "hidden" });
  await a.locator(".room").waitFor({ state: "hidden" });
  await a
    .locator(".heading strong")
    .filter({ hasText: "产品迭代周会" })
    .waitFor();
  await a.keyboard.press("F8");
  assert.equal(await a.inputValue(".composer textarea"), "保留我的草稿");
  await a.fill(".composer textarea", "");
  await a.getByText("获取提示").click();
  await b.getByText(/提示 1：/).waitFor();
  console.log(
    "PASS create, join, shared recommendation, guest start, refresh, cross-device chat, hint",
  );
  for (const p of [a, b]) {
    assert.ok(
      await p.evaluate(
        () => document.documentElement.scrollWidth <= innerWidth,
      ),
    );
    await p.screenshot({
      path: p === a ? "data/room.png" : "data/phone-room.png",
      fullPage: true,
    });
  }
  if (process.argv.includes("--live")) {
    await send(a, "男子关掉的灯是路灯吗？");
    await b.getByText("否。", { exact: true }).waitFor({ timeout: 82000 });
    await b.locator(".modes").getByText("还原").click();
    await pause(2100);
    await send(b, "男子关掉卧室灯，大家被吓死了。");
    await a.getByText(/未通过/).waitFor({ timeout: 82000 });
    await pause(2100);
    await send(
      b,
      "男子是灯塔看守人，关闭了给船只指引方向的灯塔导航灯，导致船只因失去指引而触礁沉没，造成多人死亡。",
    );
    await a.getByText(/成功还原/).waitFor({ timeout: 82000 });
    for (const page of [a, b]) {
      await page.getByText("本局排行榜").waitFor();
      assert.equal(await page.locator(".ranking li").count(), 2);
    }
    await b.getByText("开始下一局").click();
    for (const page of [a, b]) {
      await page.locator(".story h2").filter({ hasText: "消失的合影" }).waitFor();
      await page.getByText("第 2 局 · 汤面").waitFor();
      assert.equal(await page.getByText("今晚一起推理吧").count(), 0);
    }
    assert.equal(await b.locator(".ranking").count(), 0);
    console.log("PASS live answer, win and replay");
  }
  await a.getByRole("button", { name: "退出", exact: true }).click();
  await a.getByText("确认退出").click();
  await b.getByText("1 / 8 在线").waitFor();
  assert.deepEqual(errors, []);
  console.log("PASS leave and layout");
} finally {
  await browser.close();
}
