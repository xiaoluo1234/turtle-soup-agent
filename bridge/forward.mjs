export function forwarder({ roomName, token, request = fetch }) {
  let pending = 0
  let tail = Promise.resolve()
  async function processMessage(msg) {
    const room = msg.room()
    if (!room || msg.self() || await room.topic() !== roomName) return
    if (!await msg.mentionSelf()) return
    const text = (await msg.mentionText()).trim()
    if (!text) return
    const sender = msg.talker()
    const response = await request('http://127.0.0.1:18765/message', {
      method: 'POST',
      headers: {Authorization:'Bearer '+token,'Content-Type':'application/json'},
      signal: AbortSignal.timeout(50000),
      body: JSON.stringify({ID:msg.id, Group:'wx:'+room.id, User:sender.id, Text:text, Mentioned:true})
    })
    if (!response.ok) throw Error('游戏服务未能处理消息')
    const result = await response.json()
    if (result.Reply && !result.Duplicate) await room.say(result.Reply, sender)
  }
  // Single allowlisted room. Serialize the platform lookups as well.
  return msg => {
    if (pending >= 32) return Promise.reject(Error('队列已满'))
    pending++
    const task = tail.then(() => processMessage(msg)).finally(() => pending--)
    tail = task.catch(() => {})
    return task
  }
}
