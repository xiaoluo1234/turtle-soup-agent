// Run from project root after go build -o soup.exe .
import {spawn} from 'node:child_process'
import {randomUUID} from 'node:crypto'
import {createServer} from 'node:http'
import {once} from 'node:events'
import assert from 'node:assert/strict'
import {forwarder} from './forward.mjs'
const token=randomUUID()
const live=process.argv.includes('--codex')
let calls=0
const mock=createServer(async(req,res)=>{
  let raw=''
  for await(const chunk of req) raw+=chunk
  const message=JSON.parse(JSON.parse(raw).messages[1].content)
  const verdict=message.player==='是灯塔吗？'?{Answer:'YES',Discover:[2]}:
    {Grades:['MISSING','MATCHED','MATCHED','MATCHED','MATCHED'],Causal:message.player==='完整'}
  res.end(JSON.stringify({choices:[{message:{content:JSON.stringify(verdict)}}]}))
  calls++
})
mock.listen(0,'127.0.0.1')
await once(mock,'listening')
const proc=spawn('./soup.exe',['-mode','serve','-backend',live?'codex':'api'],{env:live?{...process.env,SOUP_DATABASE_URL:'',SOUP_TOKEN:token}:{
  SystemRoot:process.env.SystemRoot, SOUP_TOKEN:token,LLM_MODEL:'mock',
  LLM_BASE_URL:'http://127.0.0.1:'+mock.address().port+'/v1'
}})
try {
  await new Promise((resolve,reject)=>{
    const timer=setTimeout(()=>reject(Error('启动超时')),10000)
    proc.stderr.on('data',d=>{if(d.toString().includes('正在监听')){clearTimeout(timer);resolve()}})
    proc.once('exit',()=>{clearTimeout(timer);reject(Error('游戏服务退出'))})
  })
  const replies=[]
  const room={id:'room',topic:()=> 'test',say:(reply,sender)=>replies.push(sender.id+reply)}
  const f=forwarder({roomName:'test',token})
  for(const [user,text] of [['甲','开局'],['乙','是灯塔吗？'],['甲','提示'],['乙',live?'还原 他只是关了卧室灯，大家被吓死了':'还原 不完整'],['甲',live?'还原 灯塔看守人关掉给船导航的灯，船只因失去指引触礁沉没，造成多人死亡。':'还原 完整']]){
    await f({id:randomUUID(),room:()=>room,self:()=>false,mentionSelf:()=>true,mentionText:()=>text,talker:()=>({id:user})})
  }
  assert.equal(calls,live?0:3)
  assert.equal(replies.length,5)
  assert.match(replies[0],/^甲《消失/)
  assert.equal(replies[1],'乙是。')
  assert.match(replies[2],/^甲提示/)
  assert.match(replies[3],live?/^乙还原度 \d+%。未通过/:/^乙还原度 80%。未通过/)
  assert.match(replies[4],live?/^甲还原度 100%。通关/:/^甲还原度 80%。通关/)
  console.log(live?'模拟群聊 → Go → 真实 Codex CLI 双人对局通过':'桥接 → Go → 模拟模型 → 双人对局通过')
} finally {
  proc.kill()
  mock.close()
}
