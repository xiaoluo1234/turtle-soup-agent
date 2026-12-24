import { readFileSync,writeFileSync,existsSync } from 'node:fs'
import { forwarder } from './forward.mjs'
import qr from 'qrcode-terminal'

// The pinned adapter hardcodes unsafe Chrome launch flags. Remove before import.
const file = new URL('./node_modules/wechaty-puppet-wechat/dist/esm/src/bridge.js',import.meta.url)
const src = readFileSync(file,'utf8')
const safe = src.replace(/^\s*['"]--(?:no-sandbox|disable-setuid-sandbox)['"],\s*$/gm,'')
  // The old adapter waits for every asset, yet checks Angular before its injector exists.
  .replace('await page.goto(url);', "await page.goto(url, {waitUntil:'domcontentloaded'});")
  .replace("page.on('load', () => this.emit('load', page));","page.on('domcontentloaded', () => this.emit('load', page));")
  .replace("await page.reload();", "await page.reload({waitUntil:'domcontentloaded'});")
  .replace('waitForFunction("typeof window.angular !== \'undefined\'")', 'waitForFunction("!!window.angular?.element?.(document)?.injector?.()")')
if (/--(?:no-sandbox|disable-setuid-sandbox)/.test(safe)) throw Error('检查浏览器沙箱设置')
if (safe!==src) writeFileSync(file,safe)
const {WechatyBuilder,ScanStatus} = await import('wechaty')
const {PuppetWeChat} = await import('wechaty-puppet-wechat')
const endpoint = process.env.SOUP_CHROME || 'C:/Program Files/Google/Chrome/Application/chrome.exe'
if (!existsSync(endpoint)) throw Error('请设置 SOUP_CHROME 为 Chrome 路径')
const probe = process.argv.includes('--probe')
const launchOptions = process.argv.includes('--direct') ? {args:['--no-proxy-server']} : {}
const bot = WechatyBuilder.build({name:probe?'probe-'+Date.now():'soup',puppet:new PuppetWeChat({endpoint,launchOptions,stealthless:true,uos:false})})
if(process.argv.includes('--check')) {
  console.log('微信适配器已加载，未登录')
  process.exit(0)
}
if (probe) {
  let finished = false
  async function finish(ok) {
    if (finished) return
    finished = true
    console.log(ok ? '已获取微信登录二维码，未展示、未登录' : '未取得二维码，请检查微信网页版访问和 Chrome')
    const exit = () => process.exit(ok ? 0 : 1)
    setTimeout(exit,5000)
    try { await bot.stop() } finally { exit() }
  }
  bot.on('scan',(code,status)=>{if(code && status===ScanStatus.Waiting) finish(true)})
  bot.on('error',()=>finish(false))
  setTimeout(()=>finish(false),120000)
  bot.start().catch(()=>finish(false))
} else {
  const roomName = process.env.SOUP_ROOM?.trim()
  const token = process.env.SOUP_TOKEN
  if (!roomName || !token || token.length < 32) throw Error('请配置 SOUP_ROOM 和 SOUP_TOKEN')
  const forward = forwarder({roomName,token})
  bot.on('scan',(code,status)=>{if(code && status===ScanStatus.Waiting) qr.generate(code,{small:true})})
  bot.on('login',()=>console.log('已登录，请在指定群中 @机器人 开始游戏'))
  bot.on('message',msg=>{
    if(msg.type()===bot.Message.Type.Text) forward(msg).catch(()=>console.error('群消息处理失败，请检查游戏服务、模型和微信连接'))
  })
  bot.on('error',()=>console.error('微信连接异常，请检查网页版登录资格和浏览器兼容性'))
  await bot.start()
}
