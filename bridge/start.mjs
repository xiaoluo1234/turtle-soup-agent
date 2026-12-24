import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { parseArgs } from 'node:util'

const { values } = parseArgs({ options: {
  room: { type: 'string' },
  direct: { type: 'boolean' },
  check: { type: 'boolean' },
  probe: { type: 'boolean' }
}})
process.chdir(fileURLToPath(new URL('../', import.meta.url)))
if (!values.check && !values.probe && !values.room?.trim()) {
  console.error('请用 --room 指定微信群名。')
  process.exit(1)
}
try {
  const token = readFileSync('data/bridge_token', 'utf8').trim()
  const response = await fetch('http://127.0.0.1:18765/message', {
    method: 'POST', redirect: 'error', signal: AbortSignal.timeout(5000),
    headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' },
    body: JSON.stringify({ Mentioned: false })
  })
  if (!response.ok || (await response.json()).Reply !== '') throw Error()
  process.env.SOUP_TOKEN = token
} catch {
  console.error('无法连接游戏服务或令牌不匹配，请检查 Docker 和 data/bridge_token。')
  process.exit(1)
}
process.env.SOUP_ROOM = values.room?.trim() || ''
await import('./bot.mjs')
