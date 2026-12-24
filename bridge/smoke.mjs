// Run from project root after go build -o soup.exe .
import {spawn} from 'node:child_process'
import {randomUUID} from 'node:crypto'
import {createServer} from 'node:http'
import {once} from 'node:events'
import assert from 'node:assert/strict'
import {forwarder} from './forward.mjs'
const token=randomUUID()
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
const proc=spawn('./soup.exe',['-mode','serve'],{env:{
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
  for(const [user,text] of [['甲','开局'],['乙','是灯塔吗？'],['甲','提示'],['乙','还原 不完整'],['甲','还原 完整']]){
    await f({id:randomUUID(),room:()=>room,self:()=>false,mentionSelf:()=>true,mentionText:()=>text,talker:()=>({id:user})})
  }
  assert.equal(calls,3)
  assert.equal(replies.length,5)
  assert.match(replies[0],/^甲《消失/)
  assert.equal(replies[1],'乙是。')
  assert.match(replies[2],/^甲提示/)
  assert.match(replies[3],/^乙还原度 80%。未通过/)
  assert.match(replies[4],/^甲还原度 80%。通关/)
  console.log('桥接 → Go → 模拟模型 → 双人对局通过')
} finally {
  proc.kill()
  mock.close()
}
