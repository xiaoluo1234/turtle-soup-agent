import { chromium } from "playwright-core";
import { preview } from "vite";
import assert from "node:assert/strict";

const server = await preview({ preview: { host: "127.0.0.1", port: 4197 } });
const browser = await chromium.launch({ executablePath: process.env.SOUP_CHROME || "C:/Program Files/Google/Chrome/Application/chrome.exe" });
try {
  for (const width of [1366, 390]) {
    const page = await browser.newPage({ viewport: { width, height: 844 } });
    page.setDefaultTimeout(3500);
    page.on("pageerror", console.error);
    const state = {
      Code: "123456", Round: 1, Started: 100, Phase: "playing", Title: "测试", Surface: "汤面",
      Players: [{ ID: "1", Name: "甲", Online: true }],
      Clues: [{ QuestionNo: 1, Name: "甲", Question: "在室内吗" }],
      Events: [
        { Kind: "answer", QuestionNo: 1, ReplyTo: "甲", Text: "是" },
        { Kind: "ask", QuestionNo: 2, Name: "甲", Text: "下雨了吗" },
        { Kind: "answer", QuestionNo: 2, ReplyTo: "甲", Text: "否" },
        { Kind: "answer", Text: "请关注时间" },
      ].map(e => ({ At: 101, Name: "主持人", ...e })),
    };
    let socket;
    await page.routeWebSocket("**/ws", ws => {
      socket = ws;
      ws.onMessage(() => ws.send(JSON.stringify({ token: "test", code: state.Code, id: "1", state })));
    });
    await page.addInitScript(() => sessionStorage.setItem("soup-123456", "test"));
    await page.goto(server.resolvedUrls.local[0] + "room/123456");
    const list = page.locator(".clues ol");
    const buttons = page.locator(".keep-clue");
    await buttons.nth(1).click();
    assert.match(await list.innerText(), /下雨了吗.*\s+否/);
    await page.locator(".clues > button").click();
    assert.ok(await list.isHidden());
    await buttons.nth(2).click();
    assert.match(await list.innerText(), /请关注时间/);
    await list.locator("button").last().click();
    await page.reload();
    await buttons.first().waitFor();
    assert.equal(await list.locator("li").count(), 2);
    assert.equal(await buttons.first().getAttribute("aria-pressed"), "false");
    await buttons.first().click();
    assert.equal(await list.locator("li").count(), 3);
    socket.send(JSON.stringify({ state: { ...state, Events: [], Clues: [] } }));
    await buttons.first().waitFor({ state: "detached" });
    assert.match(await list.innerText(), /下雨了吗/);
    socket.send(JSON.stringify({ state: { ...state, Round: 2, Events: [], Clues: [] } }));
    await list.waitFor({ state: "detached" });
    console.log("PASS", width);
    await page.close();
  }
} finally {
  await browser.close();
  server.httpServer.close();
}
