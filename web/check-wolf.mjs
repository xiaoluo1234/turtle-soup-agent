// Run against a disposable local server after npm run build.
import { chromium } from "playwright-core";
import assert from "node:assert/strict";
const base = process.env.SOUP_TEST_URL || "http://127.0.0.1:10000";
const browser = await chromium.launch({
  executablePath:
    process.env.SOUP_CHROME ||
    "C:/Program Files/Google/Chrome/Application/chrome.exe",
});
try {
  const errors = [];
  const a = await browser.newPage(),
    b = await browser.newPage({ viewport: { width: 390, height: 844 } });
  for (const p of [a, b]) {
    p.setDefaultTimeout(6500);
    p.on("pageerror", (e) => errors.push(e.message));
  }
  await a.goto(base);
  await a.locator(".thread").filter({ hasText: "夜间值班群" }).click();
  await a.getByPlaceholder("输入昵称").fill("小林");
  const password = a.locator(".wolves input[type=password]");
  if (await password.count()) await password.fill(process.env.SOUP_HOST_PASSWORD);
  await a.locator(".wolves .go").click();
  const code = (await a.locator(".wolves .bar b").innerText())
    .split(" ")
    .at(-1);
  await b.goto(base + "/#wolf=" + code);
  await b.getByPlaceholder("输入昵称").fill("小李");
  await b.locator(".wolves .go").click();
  await a.getByText("等待开局 · 2/7").waitFor();
  await b.reload();
  await b.locator(".seats .mine").filter({ hasText: "小李" }).waitFor();
  await a.keyboard.press("F8");
  await a.locator(".conversation > .feed").waitFor();
  await a.keyboard.press("F8");
  await a.getByText("开始游戏", { exact: true }).click();
  await b.locator(".phase").filter({ hasText: "你是" }).waitFor();
  let voted = false,
    spoke = false;
  for (let step = 0; step < 60; step++) {
    if (await a.locator(".phase").filter({ hasText: "阵营获胜" }).count())
      break;
    for (const p of [a, b]) {
      const choices = p.locator(".choices button");
      if (!(await choices.count())) continue;
      const day = await p
        .locator(".choices")
        .filter({ hasText: "投票" })
        .count();
      if (day && !spoke) {
        await p.locator(".wolves .controls input").fill("今天怎么看？");
        await p.locator(".wolves .controls form button").click();
        await (p === a ? b : a)
          .getByText("今天怎么看？", { exact: false })
          .waitFor();
        spoke = true;
      }
      if (day) voted = true;
      await choices.last().click();
    }
    await a.waitForTimeout(400);
  }
  await a.getByText("再来一局", { exact: true }).waitFor();
  assert(voted && spoke);
  assert.equal(
    await b
      .locator(".wolves")
      .evaluate((el) => el.scrollWidth > el.clientWidth),
    false,
  );
  assert.deepEqual(errors, []);
  console.log("Wolf multiplayer passed");
} finally {
  await browser.close();
}
