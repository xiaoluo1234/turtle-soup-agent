import {test} from 'node:test'
import assert from 'node:assert/strict'
import {forwarder} from './forward.mjs'
test('仅响应白名单群内的 @，回复原玩家，忽略重复',async()=>{
 const sender={id:'u'}, sent=[]
 const room={id:'r',topic:async()=>'测试群',say:(...args)=>sent.push(args)}
 const msg={id:'1',room:()=>room,self:()=>false,mentionSelf:async()=>true,mentionText:async()=>' 开局 ',talker:()=>sender}
 let n=0
 const f=forwarder({roomName:'测试群',token:'test',request:async(url,req)=>{
   assert.equal(req.headers.Authorization,'Bearer test')
   assert.deepEqual(JSON.parse(req.body),{ID:'1',Group:'wx:r',User:'u',Text:'开局',Mentioned:true})
   n++
   return {ok:true,json:async()=>({Reply:'汤面',Duplicate:n>1})}
 }})
 for(const patch of [{self:()=>true},{room:()=>null},{mentionSelf:()=>false},{room:()=>({topic:()=>'别的群'})},{},{}]) await f({...msg,...patch})
 assert.equal(n,2)
 assert.deepEqual(sent,[['汤面',sender]])
})
