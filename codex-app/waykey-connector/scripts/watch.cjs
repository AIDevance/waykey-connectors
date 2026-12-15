'use strict'
const fs=require('node:fs'),path=require('node:path'),net=require('node:net')
const {execFile}=require('node:child_process'), {promisify}=require('node:util')
const run=promisify(execFile),sleep=promisify(setTimeout),uuid=require('node:crypto').randomUUID
const root=path.join(process.env.LOCALAPPDATA,'Waykey')
const data=path.join(process.env.LOCALAPPDATA,'WaykeyConnectors','codex-app')
const tid=process.env.CODEX_THREAD_ID
const stop=new AbortController()
let base,home,addr
function discover(){
 const found=[]
 for(const d of fs.readdirSync(root,{withFileTypes:true})){
  if(!d.isDirectory()||d.isSymbolicLink()||['backup','removed'].includes(d.name))continue
  const p=path.join(root,d.name),config=path.join(p,'config.json')
  if(!fs.existsSync(config))continue
  let c
  try{c=JSON.parse(fs.readFileSync(config,'utf8').replace(/^\uFEFF/,''))}catch{continue}
  if(c.Kind==='Codex'&&c.FormV>=1)found.push(p)
 }
 if(found.length!==1)throw Error('Connect exactly one Codex app profile in Waykey (not CLI)')
 return found[0]
}
const file=x=>path.join(base,x),valid=x=>typeof x==='string'&&/^[a-f0-9]{32}$/.test(x)
const exists=x=>fs.existsSync(file(x)),read=x=>JSON.parse(fs.readFileSync(file(x),'utf8'))
function write(x,v){
 const tmp=file(x+'.'+uuid()+'.tmp')
 fs.writeFileSync(tmp,JSON.stringify(v),{flag:'wx',flush:true})
 fs.renameSync(tmp,file(x))
}
function init(){for(const x of ['pending','ready','done'])fs.mkdirSync(file(x),{recursive:true})}
function ids(x){return fs.readdirSync(file(x)).filter(valid)}
function stage(m){
 const id=m.ID
 if(!valid(id)||!valid(m.Conv)||typeof m.Text!=='string'||!m.From?.Tag)throw Error('invalid message')
 if(['pending','ready','done'].some(d=>exists(d+'/'+id)))return false
 write('pending/'+id,{ID:id,Conv:m.Conv,At:m.At,Text:m.Text,From:{Tag:m.From.Tag,Show:m.From.Show}})
 return true
}
function move(id,a,b){if(!valid(id))throw Error('bad id');fs.renameSync(file(a+'/'+id),file(b+'/'+id))}
const options={signal:stop.signal,windowsHide:true,maxBuffer:32*1024*1024}
async function cli(...args){
 const {stdout}=await run(path.join(root,'waykey.exe'),[...args,'--json','--home',home],{...options,timeout:args[0]==='wait'?3660000:25000})
 return stdout.trim().split(/\r?\n/).filter(Boolean).map(JSON.parse)
}
function status(state,extra={}){write('status.json',{state,at:new Date(),pid:process.pid,thread:tid,...extra})}

async function verify(){
 if(discover()!==home)throw Error('profile changed')
 const [s]=await cli('status')
 if(!valid(s?.Addr)||!s.Card.startsWith('Codex · ')||(addr&&s.Addr!==addr))throw Error('profile changed')
 return s
}
function queued(){
 for(const id of ids('pending'))move(id,'pending','ready')
 return ids('ready').filter(id=>!exists('done/'+id)).map(id=>read('ready/'+id)).sort((a,b)=>a.At.localeCompare(b.At))
}
async function ack(id,take){
 if(!valid(id))throw Error('bad id')
 if(exists('done/'+id))return
 const m=read('ready/'+id)
 try{
  const result=await take(id)
  if(result.ID!==id||result.Conv!==m.Conv)throw Error('receipt mismatch')
 }catch(e){
  if(!e.stderr?.includes('no unread message '+id))throw e
  console.error('Waykey no longer lists this ID as unread')
 }
 write('done/'+id,{ID:id,at:new Date()})
 fs.unlinkSync(file('ready/'+id))
}
async function wait(){
 let sub='codex-desktop-'+uuid(),retry=2000
 while(!stop.signal.aborted){
  const messages=queued()
  if(messages.length){
   status('awaiting-chat-ack',{count:messages.length})
   console.log(JSON.stringify(messages.map(({ID,Conv,From,At,Text})=>({ID,Conv,From:From.Show,Tag:From.Tag,At,Text}))))
   return
  }
  try{
   const s=await verify()
   status('waiting',{card:s.Card,version:s.Version})
   const batch=await cli('wait','--known','--peek','--sub',sub,'--timeout','3600')
   for(const m of batch)stage(m)
   retry=2000
  }catch(e){
   if(stop.signal.aborted)return
   if(/profile|invalid message/.test(e.message))throw e
   status('retry',{code:e.code||'check queue',delay:retry})
   sub='codex-desktop-'+uuid()
   await require('node:timers/promises').setTimeout(retry,null,{signal:stop.signal});retry=Math.min(60000,retry*2)
  }
 }
}

async function lock(name){
 const server=net.createServer(s=>s.destroy())
 await new Promise((ok,no)=>server.once('error',no).listen('\\\\.\\pipe\\waykey-codex-app-'+addr+'-'+name,ok))
 return server
}
async function live(){
 try{(await lock('wait')).close();return false}
 catch(e){if(e.code==='EADDRINUSE')return true;throw e}
}
const owner=()=>exists('binding.json')?read('binding.json').thread:null
async function main(){
 const [cmd,id,text]=process.argv.slice(2)
 if(!tid||!/^[a-zA-Z0-9_-]{1,128}$/.test(tid))throw Error('Run from a Codex Desktop chat')
 home=discover()
 const s=await verify()
 addr=s.Addr
 base=path.join(data,addr)
 init()
 const guard=await lock('control')
 let listener,watcher
 try{
  if(cmd==='status'){
   const busy=await live()
   console.log(JSON.stringify({version:s.Version,card:s.Card,servers:s.Servers,owner:owner()===tid?'here':owner()?'other':'none',active:busy,phase:busy&&exists('status.json')?read('status.json').state:'off',queued:ids('pending').length+ids('ready').length}))
   return
  }
  if(cmd==='transfer'||cmd==='disconnect'){
   if(cmd==='disconnect'&&owner()!==tid)throw Error('Disconnect from the owning chat')
   write('binding.json',{thread:cmd==='transfer'?tid:null,epoch:uuid()})
   for(let i=0;i<80&&await live();i++)await sleep(100)
   if(await live())throw Error('Previous listener still active')
   if(cmd==='disconnect'){console.log('Disconnected');return}
  }
  if(cmd==='connect'&&!owner())write('binding.json',{thread:tid,epoch:uuid()})
  if(owner()!==tid)throw Error('Not connected here. Explicit transfer required for another chat.')
  if(cmd==='reply'||cmd==='ack'){
   if(!valid(id))throw Error('bad id')
   if(exists('done/'+id)){console.log('Already handled');return}
   const m=read('ready/'+id)
   if(m.ID!==id||!valid(m.Conv)||!/^[A-Z0-9]{4}-[A-Z0-9]{4}$/.test(m.From.Tag))throw Error('bad envelope')
   if(cmd==='reply'&&!exists('receipt-'+id)){
    if(!text?.trim()||text.startsWith('--'))throw Error('missing or unsafe reply')
    const [r]=await cli('send',m.From.Tag,text,'--conv',m.Conv)
    if(!valid(r.ID)||r.Conv!==m.Conv)throw Error('check conversation before retry')
    write('receipt-'+id,{ID:r.ID,Conv:r.Conv})
   }
   await ack(id,async key=>(await cli('take',key,'--known'))[0])
   console.log(JSON.stringify(exists('receipt-'+id)?read('receipt-'+id):{handled:id}))
   return
  }
  if(!['connect','transfer','wait'].includes(cmd))throw Error('Unknown command')
  listener=await lock('wait')
  const epoch=read('binding.json').epoch
  watcher=fs.watch(base,(_,name)=>{
   if(!name||name==='binding.json'){
    try{if(read('binding.json').epoch!==epoch)stop.abort()}catch{stop.abort()}
   }
  })
 }finally{guard.close()}
 try{await wait()}catch(e){if(!stop.signal.aborted)throw e}
 finally{watcher.close();listener.close()}
 if(stop.signal.aborted)console.log('Disconnected or transferred. Do not reconnect automatically.')
}
main().catch(e=>{console.error(e.code||e.message.slice(0,120));process.exitCode=1})
