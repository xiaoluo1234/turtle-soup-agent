// Enable only on a trusted LAN. Never bind every interface.
import { networkInterfaces } from "node:os";
import { spawnSync } from "node:child_process";
import { fileURLToPath } from "node:url";
const addresses = Object.entries(networkInterfaces()).flatMap(([name, list]) =>
  /vEthernet|Docker|WSL/i.test(name)
    ? []
    : (list || [])
        .filter(
          (a) =>
            !a.internal &&
            a.family === "IPv4" &&
            /^(10\.|192\.168\.|172\.(1[6-9]|2\d|3[01])\.)/.test(a.address),
        )
        .map((a) => a.address),
);
const arg = process.argv[2];
const ip =
  arg === "--off" ? "" : arg || (addresses.length === 1 ? addresses[0] : "");
if (arg !== "--off" && !addresses.includes(ip)) {
  console.error(
    "请指定可信网络的本机 IPv4，例如 node scripts/lan.mjs <IP>。可用地址",
    addresses,
  );
  process.exit(1);
}
const args = [
  "compose",
  "--env-file",
  "data/compose.env",
  "-f",
  "compose.yaml",
];
if (ip) args.push("-f", "compose.lan.yaml");
const run = spawnSync("docker", [...args, "up", "-d", "--wait", "--no-build"], {
  cwd: fileURLToPath(new URL("../", import.meta.url)),
  stdio: "inherit",
  env: { ...process.env, SOUP_LAN_IP: ip },
});
if (run.status !== 0) process.exit(1);
console.log(ip ? "同一网络访问 http://" + ip + ":18766/" : "局域网入口已关闭");
