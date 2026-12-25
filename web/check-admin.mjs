import assert from "node:assert/strict";
import { chromium } from "playwright-core";
import { preview } from "vite";

// Run after npm run build. No database or model credentials required.
const browser = await chromium.launch({
  executablePath: process.env.SOUP_CHROME || "C:/Program Files/Google/Chrome/Application/chrome.exe",
});
const server = await preview({ preview: { host: "127.0.0.1", port: 0 } });
try {
  const page = await browser.newPage();
  page.setDefaultTimeout(5000);
  const puzzle = (Title) => ({ Title, Surface: "汤面", Solution: "汤底" });
  const data = { Version: 1, Persistent: true, Items: [{ ...puzzle("Old"), ID: "0", Published: true }] };
  const calls = [];
  let release;
  const pause = new Promise((resolve) => { release = resolve; });
  await page.route("**/api/admin/**", async (route) => {
    const request = route.request();
    const body = request.postDataJSON();
    if (request.url().endsWith("/analyze")) {
      calls.push(body.Title);
      if (calls.length === 1)
        return route.fulfill({ status: 502, contentType: "text/plain", body: "分析失败" });
      if (body.Title === "丙") await pause;
      return route.fulfill({ json: { ...body, Facts: [{ Text: "关键点", Weight: 100, Core: true }] } });
    }
    if (body) {
      assert.equal(body.Version, data.Version++);
      for (const item of body.Items) {
        if (!item.ID) {
          assert.equal(item.Published, false);
          data.Items.push({ ...item, ID: String(data.Items.length) });
        } else {
          assert.equal(item.Facts[0].Text, "关键点");
          assert.equal(item.Published, true);
          data.Items[Number(item.ID)] = item;
        }
      }
    }
    return route.fulfill({ json: data });
  });
  const click = (name) => page.getByRole("button", { name }).click();
  const enter = async (...titles) => {
    await click("批量导入");
    await page.locator("textarea").fill(JSON.stringify(titles.map(puzzle)));
  };
  await page.goto(server.resolvedUrls.local[0] + "admin");
  await page.locator("input").fill("test");
  await click("进入题库");
  await enter("old", "甲", "乙");
  page.once("dialog", (dialog) => dialog.dismiss());
  await click("一键导入");
  assert.equal(data.Version, 1);
  page.on("dialog", (dialog) => dialog.accept());
  await click("一键导入");
  await page.getByText("本批共 2 题，已发布 1 题。").waitFor();
  await page.getByText("《甲》分析失败").waitFor();
  assert.deepEqual(calls, ["甲", "乙"]);
  assert.deepEqual(data.Items.map((e) => e.Published), [true, false, true]);
  await click("重试未完成");
  await page.getByText("本批已发布 1 / 1").waitFor();
  assert.deepEqual(calls, ["甲", "乙", "甲"]);
  await enter("丙", "丁");
  await click("仅导入草稿");
  await click("当前筛选的 2 道草稿");
  await click("本题完成后停止");
  release();
  await page.getByText("本批已发布 1 / 2").waitFor();
  await page.getByRole("button", { name: "重试未完成" }).waitFor();
  assert.deepEqual(calls, ["甲", "乙", "甲", "丙"]);
  assert.deepEqual(data.Items.map((e) => e.Published), [true, true, true, true, false]);
  console.log("Batch import and publication passed");
} finally {
  await browser.close();
  server.httpServer.close();
}
