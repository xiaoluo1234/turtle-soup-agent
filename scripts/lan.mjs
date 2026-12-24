import { networkInterfaces } from "node:os";
import { spawnSync, execFile } from "node:child_process";
import { fileURLToPath } from "node:url";
import { createInterface } from "node:readline/promises";
import { existsSync } from "node:fs";

process.chdir(fileURLToPath(new URL("../", import.meta.url)));
const run = (...args) => spawnSync("docker", args, { stdio: "inherit" });
const base = [
  "compose",
  "--env-file",
  "data/compose.env",
  "-f",
  "compose.yaml",
];
const nets = Object.entries(networkInterfaces()).flatMap(([name, list]) =>
  /vEthernet|Docker|WSL|loopback|virtualbox|VMware/i.test(name)
    ? []
    : (list || [])
        .filter(
          (a) =>
            !a.internal &&
            a.family === "IPv4" &&
            /^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(a.address),
        )
        .map((a) => ({ name, ip: a.address })),
);
const args = process.argv.slice(2);
const off = args.includes("--off");
const interactive = args.includes("--open");
const logs = args.includes("--logs");
async function main() {
  if (!existsSync("data/compose.env"))
    throw Error("请先按 README 完成首次 Docker 部署。");
  if (logs) {
    const result = run(...base, "logs", "--tail", "100", "--follow", "game");
    if (result.status !== 0)
      throw Error("无法读取游戏日志，请确认 Docker Desktop 已运行。");
    return;
  }
  const options = [...base];
  let ip = args.find((s) => !s.startsWith("--"));
  if (!off) {
    if (!nets.length)
      throw Error("未检测到局域网地址，请连接可信 Wi-Fi 后再试。");
    if (!ip && nets.length === 1) ip = nets[0].ip;
    if (interactive && !ip) {
      nets.forEach((n, i) => console.log(i + 1, n.name, n.ip));
      const rl = createInterface({
        input: process.stdin,
        output: process.stdout,
      });
      try {
        ip =
          nets[Number(await rl.question("选择朋友所在网络的编号：")) - 1]?.ip;
      } finally {
        rl.close();
      }
    }
    if (!ip || !nets.some((n) => n.ip === ip)) {
      console.table(nets);
      throw Error("请指定本机地址，例如 node scripts/lan.mjs <IP>");
    }
    process.env.SOUP_LAN_IP = ip;
    options.push("-f", "compose.lan.yaml");
    console.log(
      "仅限可信网络。切换模式会结束旧房间，联机期间同一网络的玩家可使用你的 AI 额度。",
    );
  }
  if (spawnSync("docker", ["info"], { stdio: "ignore" }).status !== 0) {
    if (
      !interactive ||
      run("desktop", "start", "--timeout", "100").status !== 0
    )
      throw Error("请先启动 Docker Desktop。");
  }
  if (run(...options, "up", "-d", "--wait", "--no-build").status !== 0)
    throw Error("启动失败，请检查 Docker 和端口占用。");
  const url = off ? "http://127.0.0.1:18765/" : "http://" + ip + ":18766/";
  const response = await fetch(url, {
    signal: AbortSignal.timeout(6000),
    redirect: "error",
  });
  if (!response.ok || !(await response.text()).includes("浮岛推理社"))
    throw Error("游戏网页未就绪，请检查端口。");
  if (off) {
    console.log("局域网已关闭，本机仍可玩：", url);
    return;
  }
  console.log("已开启局域网：", url);
  console.log(
    "建房后点「邀请好友」扫码或复制链接。关闭窗口不会停止联机，玩完请双击「关闭联机.cmd」。",
  );
  if (interactive)
    execFile(
      "rundll32.exe",
      ["url.dll,FileProtocolHandler", url],
      { windowsHide: true },
      (err) => {
        if (err) console.log("请手动打开上方地址");
      },
    );
}
main().catch((err) => {
  console.error(err.message);
  process.exitCode = 1;
});
