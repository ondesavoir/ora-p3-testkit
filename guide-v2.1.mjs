import fs from 'node:fs'
import {spawnSync,spawn} from 'node:child_process'
import {dirname,join,resolve,isAbsolute,basename} from 'node:path'
import {fileURLToPath} from 'node:url'
import {createInterface} from 'node:readline/promises'
const dir=dirname(fileURLToPath(import.meta.url)),env=process.env
const args=process.argv.slice(2),key=args[0]==='--check'&&args[1]?resolve(args[1]):join(env.USERPROFILE||'','pa45-30.key')
const report={kit:'p45-guide-v2.1',build:'0.8.0-demo.2423',node:process.version,stage:'START',ui:{}}
const stages=['BEGIN','CHECK','START','TEST','READY','STOPPED','SNAPSHOT_ERROR','SERVER_EXIT','TIMEOUT','SERVER','TEST_FAILED','DOCTOR','KEY','PYTHON_CRYPTO','KEY_OR_BUNDLE','PG_TOOLS','PG_CLIENT','OPENSSL','EXT4','ROOT_USER','CHECK_ERROR']
function readState(){
  try{
    const x=JSON.parse(fs.readFileSync(join(dir,'wsl-state.json'),'utf8'))
    if(!stages.includes(x.stage))return null
    const integer=n=>Number.isSafeInteger(n)&&n>=0?n:null
    return {stage:x.stage,run:integer(x.run),updated:integer(x.updated),doctor:x.doctor===true,selfTest:x.selfTest===true,
      http:Array.isArray(x.http)?x.http.slice(0,3).map(integer):[],
      afterTest:Object.fromEntries(['gatewayRows','gatewayPrivate','pluginRows','pluginPrivate','missing'].map(k=>[k,integer(x.afterTest?.[k])]))}
  }catch{return null}
}
function save(){
  const state=readState()
  if(!report.wsl||report.wsl.run===state?.run)report.wsl=state
  const file=join(dir,'return45-'+Date.now()+'.json')
  const text=JSON.stringify(report,null,2)
  console.log('\n----- 只复制下面的 JSON 即可 -----\n'+text+'\n----- JSON 结束 -----')
  fs.writeFileSync(file,text+'\n',{flag:'wx'})
  console.log('已生成：',file,'\n把这个 JSON 文件拖入原对话发送，或复制上面的 JSON。无需上传其他文件。')
}
function windowsScript(command){
  return spawnSync('powershell.exe',['-NoProfile','-STA','-Command','[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false);'+command],{encoding:'utf8'}).stdout?.trim()
}
function version(text){return text?.trim()?.match(/^\d{1,6}(?:\.\d{1,6}){1,4}(?:-\d{1,4})?$/)?.[0]??null}
async function ask(){
 const ui=createInterface({input:process.stdin,output:process.stdout})
 try{
  const options=async (label,values)=>{
    for(;;){
      const ans=(await ui.question(label+'\n'+values.map(([t],i)=>i+1+' '+t).join('  ')+'  0 未测或不确定\n> ')).trim()
      if(ans==='0')return 'NOT_TESTED'
      if(/^[1-9]$/.test(ans)&&values[+ans-1])return values[+ans-1][1]
      console.log('请输入一个列出的数字，再按回车。')
    }
  }
  const yn=[['是','YES'],['否','NO']]
  if(args[0]==='report')report.ui.mode=await options("之前体验了哪种环境？",[['模拟','MOCK'],['真实私有模型','LIVE']])
  else report.ui.mode='MOCK'
  report.ui.install=await options("测试实例中，本地插件是否安装并启用？",yn)
  if(report.ui.install==='NO')return
  report.ui.lock=await options("模型选择器的表现？",[['没有入口或不可切换','LOCKED'],['能切换模型','UNLOCKED'],['一直获取策略','WAIT_POLICY'],['要求登录或出现日常会话','UNSAFE_PROFILE']])
  if(['UNLOCKED','WAIT_POLICY','UNSAFE_PROFILE'].includes(report.ui.lock))return
  report.ui.reply=await options("新建甲、乙两个会话，分别交替发送两轮，结果如何？",[['四次都正常','FOUR_OK'],['部分成功','PARTIAL'],['全失败','FAILED']])
  report.ui.limit=await options("甲、乙仍在运行时，新建第三个会话的结果？",[['提示名额已满','BLOCKED'],['能正常回复','OPENED'],['其他错误','ERROR']])
  report.ui.resume=await options("主动停止其中一个会话后，再开新会话是否可以正常回复？",yn)
  if(args[0]==='report'){
    report.ui.monitor=await options("监控面板是否有数据？",yn)
    report.ui.recovery=await options("故障后能否恢复对话？",yn)
  }
 }finally{ui.close()}
}
function run(arg){
 return new Promise(resolveRun=>{
  let failed=''
  const p=spawn(process.execPath,[join(dir,'desktop.mjs'),key,arg],{cwd:dir,stdio:['ignore','inherit','pipe']})
  p.stderr.on('data',b=>{failed+=b.toString().slice(0,200)})
  p.on('error',()=>resolveRun('SPAWN'))
  p.on('close',code=>{
    if(code===0)return resolveRun('OK')
    const reason=failed.match(/^STOP ([A-Z_]+)/)?.[1]
    resolveRun(['KEY','PACKAGE','WSL_BRIDGE','HTTPS_POLICY','PROFILE','DENO_TLS','ORA_PATH','EXIT_DAILY_DESKTOP','CODEAGENT_PATH','DESKTOP'].includes(reason)?reason:'LAUNCH')
  })
 })
}
async function main(){
 if(args[0]==='report'){report.stage='MANUAL';await ask();return}
 const x=report.wsl=readState()
 if(!x||x.stage!=='READY'||!x.selfTest||!x.updated||Math.abs(Date.now()/1000-x.updated)>35){
    report.stage='WSL_NOT_READY'
    console.log('请检查 WSL 窗口是否显示 WSL PASS，保持服务运行。')
    return
 }
 const dv=spawnSync('deno.exe',['--version'],{encoding:'utf8',timeout:8000})
 report.deno=version(dv.stdout?.split(/\s+/)[1])
 const pre=await run('--check')
 if(pre!=='OK'){report.stage=pre;return}
 if(args[0]==='--check'){report.stage='PREFLIGHT_ONLY';return}
 let exe=args[0]
 const current=windowsScript("(Get-Process -Name 'ora-desktop','Ora','Ora Desktop' -ErrorAction SilentlyContinue | Where-Object { $_.Path } | Select-Object -First 1).Path")
 if(current){
    if(!exe)exe=current
    const q=createInterface({input:process.stdin,output:process.stdout})
    await q.question('已获取运行中的 Ora 路径。请保存工作、正常退出 Ora（包括右下角托盘），完成后按回车。')
    q.close()
 }
 if(!exe){
   console.log('请选择已安装的 ora-desktop.exe 或 Ora.exe。')
   exe=windowsScript('Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.OpenFileDialog; $d.Filter="Ora Desktop|ora-desktop.exe;Ora.exe;Ora Desktop.exe"; if ($d.ShowDialog() -eq "OK") { $d.FileName }')
 }
 if(!exe||!isAbsolute(exe)||!['ora-desktop.exe','ora.exe','ora desktop.exe'].includes(basename(exe).toLowerCase())||!fs.statSync(exe,{throwIfNoEntry:false})?.isFile()){
    report.stage='ORA_PATH'
    console.log('没有取得有效的 Ora 程序路径。请使用 node .\\guide-v2.1.mjs "实际安装目录\\ora-desktop.exe" 指定完整路径。')
    return
 }
 report.desktop=version(windowsScript('$f=Get-Item -LiteralPath \''+resolve(exe).replaceAll("'","''")+'\';$f.VersionInfo.ProductVersion'))
 console.log('\n① 在测试实例的插件管理中从本地安装。按 Ctrl+L 粘贴下方完整路径并回车。')
 console.log(join(env.LOCALAPPDATA,'OraDemo2423','mock','ora-space.codeagent-v0.8.0-demo.2423.orax'))
 console.log('② 只打开上述 workspace。若出现日常会话、登录要求或可切换模型，立即退出。')
 console.log('③ 甲乙交替各发两次“只回复 OK”。尝试第三个会话，停止一个后再试。')
 console.log('④ 正常退出含托盘，回到这里。如果安装要求重启，可输入 R 重新启动。')
 for(;;){
   report.stage=await run(exe)
   if(report.stage!=='OK')return
   const q=createInterface({input:process.stdin,output:process.stdout})
   const action=await q.question('输入 R 重新启动，或直接按回车开始回传问卷 > ')
   q.close()
   if(action.trim().toLowerCase()!=='r')break
 }
 report.stage='DESKTOP_EXITED'
 await ask()
 console.log('正在读取本轮测试账本变化…')
 await new Promise(r=>setTimeout(r,3500))
}
try{await main()}catch{report.stage='INTERRUPTED'}finally{save()}
