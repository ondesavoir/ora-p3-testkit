# P4.5 Windows 30 会话容量验收 v1

目标是在公司 Windows x64 机器上，测管理进程与 30 个真实 CodeAgent CLI 独占会话的启动、并发、稳态及退出。候选代码为 dd0aaa4。使用测试策略地址和本地模拟模型，走正式构建入口及默认 30 名额。无需打开 Ora、启动网关、配置真实模型或登录。不会安装插件，也不会更改正式发布配置。

先保存工作。请在允许本机环回、限制外部访问的测试环境运行。子进程使用临时用户目录和合成配置，原生 CLI 不受 Deno 网络权限限制。请勿输入账号或模型密钥。可以保留日常常用应用，记录当时的负载，暂停其他压测。按每会话约 375 MB 的旧数据，30 个可能占用约 11 GB，另需管理进程和系统余量。测试可以提前停，不需要凑满 30 个。

## 1. WSL 下载

先进入之前 clone 的 ora-p3-testkit 仓库目录。在 WSL Bash 里一次粘贴整段。只读取远端新分支，工作分支、未提交改动及已有测试目录保持不变。

```bash
(
  set -euo pipefail
  cd "$(git rev-parse --show-toplevel)"
  git fetch --no-tags origin refs/heads/codex/p45-capacity-30-v1
  rev=$(git rev-parse FETCH_HEAD)
  out=results/cap30-v1
  mkdir -p "$out"
  git archive "$rev" -- P45-Capacity30-v1.zip P45-Capacity30-v1.sha256 P45-Capacity30-guide.md | tar -xf - -C "$out"
  cd "$out"
  sha256sum -c P45-Capacity30-v1.sha256
  echo "READY $rev"
)
```

看到 ZIP 校验 OK 和 READY 才继续。WSL 可以退出，无需 git pull 或 git switch。测试在 Windows 本地运行，无需 Docker、WSL 后台服务、Grafana 或联网模型。

## 2. Windows PowerShell 准备

普通 Windows PowerShell，不用管理员权限。以下各段使用同一个窗口。准备 Node 22.20+、Deno 2.9.5 和原先用于复验的 CodeAgentCLI。沿用以前的解密文件。找不到时只需在本机修改路径，不要打印或上传密钥。

```powershell
$repo = Join-Path $HOME 'Desktop\ora-space\ora-p3-testkit'
$inbox = Join-Path $repo 'results\cap30-v1'
$zip = Join-Path $inbox 'P45-Capacity30-v1.zip'
$key = Join-Path $HOME 'pa45-30.key'
$cli = Join-Path $env:ProgramFiles 'CodeAgentCLI\bin\codeagentcli.exe'
node -v
deno --version
codeagent --version
Test-Path -LiteralPath $key -PathType Leaf
Test-Path -LiteralPath $cli -PathType Leaf
```

最后两个结果应为 True。若为 False，检查本机旧文件名或实际安装位置。可以用以下命令定位，只查看路径。若旧文件实际名是 p45-30.key，改为 `$key = Join-Path $HOME 'p45-30.key'`。CLI 要指向真正的 codeagentcli.exe，不能是 cmd 或 ps1 包装脚本。

```powershell
Get-ChildItem -LiteralPath $HOME -Filter 'p*45-30.key' -File | Select-Object FullName
Get-Command codeagent,codeagentcli.exe -ErrorAction SilentlyContinue | Select-Object Source
```

确认路径后执行。每次都会建立独立测试目录。

```powershell
if (!(Test-Path -LiteralPath $key -PathType Leaf)) { throw '找不到原复验密钥' }
if (!(Test-Path -LiteralPath $cli -PathType Leaf)) { throw '请先指定实际 CLI 程序' }
if ((Get-FileHash -Algorithm SHA256 -LiteralPath $zip).Hash -ne 'D76DBDBD16289A8FA6CBBC23A73C60BFEAE85107D559F9D48A050C1910D961D9') { throw '压缩包校验失败，请停止' }
$dir = Join-Path $inbox ('test-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
Expand-Archive -LiteralPath $zip -DestinationPath $dir -ErrorAction Stop
Set-Location -LiteralPath $dir
node .\run.mjs "$key" check
```

这一段约十几秒，使用两个模拟会话。必须看到 SELF_OK。若自检失败，直接到第 4 步，回传 check30 文件。若 WATCH_UNAVAILABLE，可能是 Windows PowerShell 的 Add-Type 或工作对象受到限制，请保留结果，无需修改安全策略。

## 3. Windows 真机采样

只执行一次，预计 3 至 8 分钟。不要同时开第二轮。没有 Ora 窗口属于正常现象。

```powershell
if ($LASTEXITCODE -ne 0) { throw '上一步自检未通过' }
node .\run.mjs "$key" real "$cli"
```

OPEN 逐个打开，BUSY 在 1、4、8、12、16、20、24、27、30 档并发短请求，STEADY 观察请求结束后的稳态。LIMIT 30 时预期第 31 个被拒绝，之后核对 30 个会话继续响应，释放一个再补开。STOP 为清理阶段，请等到出现报告路径。超过 15 分钟脚本会停止。

- MEASURED 表示本次短负载样本齐全，仍需结合资源余量判断容量。未覆盖 30 个同时冷启动、真实模型、长上下文、重工具和长期运行。
- SAFETY_STOP 表示当前资源余量不足。每次开会话或并发前检查额外预算。物理内存至少预留 3 GiB 或总量 15% 中较大者，提交额度至少预留 2 GiB。每约 250ms 采样，保护无法保证完全避免卡顿。不要关闭保护。
- INCOMPLETE 也请回传。机器明显卡顿时按一次 Ctrl+C，或在这次解压目录新建 STOP.txt，等待进程退出。若出现 TEMP_CLEANUP_REQUIRED，确认测试进程已退出后仅清理终端提示的本轮临时目录。
- 指标含义详见压缩包内 README.txt。lastComplete 是完整采样的最后一档，不能直接视为安全上限。

## 4. 回传给我

在同一窗口运行，优先取本次真机报告。若只运行了自检，会选到自检报告。若窗口已关闭，直接在资源管理器打开 results/cap30-v1 下刚才的 test- 日期目录即可。

```powershell
$f = Get-ChildItem -LiteralPath $dir -Filter 'return30-*.json' | Sort-Object LastWriteTime -Descending | Select-Object -First 1
if (!$f) { $f = Get-ChildItem -LiteralPath $dir -Filter 'check30-*.json' | Sort-Object LastWriteTime -Descending | Select-Object -First 1 }
if (!$f) { throw '未生成报告，请告诉我最后的阶段名' }
Get-Content -Raw -LiteralPath $f.FullName | ConvertFrom-Json | Select-Object status,simulated,reason,opened,lastComplete,jobEmpty,tempRemoved
Write-Output $f.Name
Invoke-Item -LiteralPath $dir
```

将打印出的文件名对应的 JSON 拖到当前聊天窗口，附三条版本命令的输出、是否卡顿及当时开着哪些类型的大型应用。真机报告 simulated 应为 false。不能上传附件时，运行以下命令后粘贴到聊天。没有生成文件只需报最后的阶段和脱敏错误。

```powershell
Get-Content -LiteralPath $f.FullName -Raw | Set-Clipboard
```

不要上传解密文件、模型地址、真实配置、任何密钥、进程列表、个人目录或原始日志。不要把结果提交到公开仓库。
