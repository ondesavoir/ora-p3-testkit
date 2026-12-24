# P4.5 空闲回收与唤醒真机综合复验 v1

本包使用插件合并提交 `2816db6`。Windows x64 上启动真实 CodeAgent CLI 和本机模拟模型，不启动 Ora 窗口，不需要 WSL 服务、Docker、网关或公司账号。合成会话使用临时目录。允许本机环回并限制非必要外网访问，原生 CLI 不受 Deno 网络权限限制。如遇公司安全策略拦截，请停止并记录阶段。不要上传密钥或真实模型配置。

## 1. WSL 下载

在之前的仓库执行。只获取新分支，不切换当前分支，不合并本地历史。看到 ZIP 的 OK 和新目录后再进入下一步。

```bash
(
  set -eu
  cd /mnt/c/Users/q00938788/Desktop/ora-space/ora-p3-testkit
  git fetch --no-tags origin refs/heads/codex/p45-idle-46-v1
  out=$(mktemp -d ./idle46-download-XXXXXX)
  git archive FETCH_HEAD P45-Idle46-v1.zip P45-Idle46-v1.sha256 P45-Idle46-guide.md | tar -xf - -C "$out"
  cd "$out"
  sha256sum -c P45-Idle46-v1.sha256
  pwd
)
```

## 2. Windows 普通 PowerShell 校验并自检

保存工作，保持电脑唤醒并接通电源。沿用 Node 22.20、Deno 2.9.5 和旧密钥。若命令路径不匹配，用 `Get-Command codeagent,codeagentcli.exe -ErrorAction SilentlyContinue | Select-Object Source` 定位，修改变量指向实际的 codeagentcli.exe，不能填 cmd 或 ps1。旧密钥若叫 p45-30.key，只改文件名。路径修正后可重新执行本步骤。

```powershell
$ErrorActionPreference = 'Stop'
Set-Location 'C:\Users\q00938788\Desktop\ora-space\ora-p3-testkit'
$zip = Get-ChildItem '.\idle46-download-*\P45-Idle46-v1.zip' -File |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1
if (!$zip -or (Get-FileHash -LiteralPath $zip.FullName).Hash -ne '0288619ea294604e5376f5bb86d12431ca1a79f34a930630a510bb948c2029e7') { throw '请重新核对 WSL 下载和校验结果' }
$dir = Join-Path $zip.DirectoryName ('test46-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
Expand-Archive -LiteralPath $zip.FullName -DestinationPath $dir
Set-Location -LiteralPath $dir
$key = Join-Path $HOME 'pa45-30.key'
$cli = Join-Path $env:ProgramFiles 'CodeAgentCLI\bin\codeagentcli.exe'
if (!(Test-Path -LiteralPath $key -PathType Leaf)) { throw '找不到原 pa45-30.key' }
if (!(Test-Path -LiteralPath $cli -PathType Leaf)) { throw '请将 $cli 改成 codeagentcli.exe 的实际完整路径' }
node -v
deno --version
& $cli --version
node .\run.mjs $key check
```

约 20 至 40 秒，出现 SELF_OK 再继续。否则跳至第 4 步，仅回传 check46 的 JSON。

## 3. 同一 PowerShell 运行真实 CLI


```powershell
$check = Get-ChildItem -File -Filter 'check46-*.json' | Sort-Object LastWriteTime -Descending | Select-Object -First 1
if (!$check -or (Get-Content -LiteralPath $check.FullName -Raw | ConvertFrom-Json).status -ne 'SELF_OK') { throw '请先回传自检结果' }
node .\run.mjs $key real $cli
```

预计 8 至 10 分钟，上限 15 分钟。期间 Waiting 是正常计时。不要启动第二份测试。卡顿时按一次 Ctrl+C，或在本次解压目录创建 STOP.txt 等待退出。出现 TEMP_CLEANUP_REQUIRED 时，待本轮进程退出后只清理提示的临时目录。

| 阶段 | 应看到的行为 |
|---|---|
| TWO_SESSIONS | 创建甲乙，先向乙发消息再向甲发消息 |
| FIVE_MIN_GUARD | 近期使用的会话受到保护，第三个会话暂时被拒绝 |
| LRU | 两者都已空闲至少 5 分钟，优先释放较早使用的乙 |
| WAKE_WITHOUT_REFRESH | 关闭第三个会话腾出名额，发送新消息唤醒乙 |
| IDLE_TIMER | 甲满 7 分钟空闲，再等最多约 30 秒轮询 |
| MCP_REFRESH、WAKE_AFTER_REFRESH | 刷新不唤醒甲，发消息后再恢复原目录及上下文 |
| STOP | 检查剩余进程和临时文件，打印报告路径 |

即使满额时没有能释放的会话，也会继续观察定时释放。当报告为 INCOMPLETE 或 SAFETY_STOP，请保留现场报告，不要降低保护门槛。

## 4. 回传

等进程结束，在原窗口执行。上传显示的 JSON 文件，或直接复制 JSON 全文发到对话。

```powershell
$report = Get-ChildItem -File -Path '.\return46-*.json','.\check46-*.json' |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1
$report.FullName
Get-Content -LiteralPath $report.FullName -Raw
```

真机文件名为 return46-*.json，simulated 应为 false。自检失败只需 check46-*.json。没有文件时请回传最后阶段与脱敏后的错误。不要上传用户目录、密钥、CLI 原始日志、配置和历史。

重点核对 tests.releasedOfTwo、lru、timer、context、wake1/2、cleanup 以及 liveAfterStop、jobEmpty、tempRemoved。history 只给出格式布尔值。modeRestored 表示设置请求已重放且收到成功回复，未检测到可选模式时为 null。listSupported 为 false 时 listed 为 null，列表不在本轮验收范围。PASS 仅代表本轮运行断言通过。

常规构建仍为 30 个名额，自动释放默认关闭。此次专用构建使用 2 个名额、7 分钟定时释放和 5 分钟压力保护。自检才使用秒级阈值。测试不覆盖 30 会话容量、Desktop UI、显式重载与自动刷新区分、后台命令、跨代真实计量和凭据迟到写回。
