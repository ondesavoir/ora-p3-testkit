# 独占 SDK 真机验证 v1.1

沿用上次的 Windows x64、Node.js 22+、Deno 2.9.x、CodeAgent CLI 和 P4.5 本地密钥。无需启动 Ora、Docker 或真实模型。请在符合公司要求、允许环回通信并限制非必要外联的环境中运行。Deno 的网络权限不约束原生 CLI。

## 已经解压 v1 时更新

v1.1 支持 `bin\codeagent-launcher.exe` 和 `bin\codeagentcli.exe`，自动优先查找前者。已解压 v1 的用户可在旧的 `run` 目录打开 Windows PowerShell 执行以下命令。默认 WSL 发行版需要能够访问原来的仓库。新包解压到同级的 `run11`，原有报告保留。

```powershell
wsl.exe -- bash -c 'set -eo pipefail; cd ..; git -C .. fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-v1; git -C .. archive FETCH_HEAD Exclusive-2525-v1.1.zip Exclusive-2525-v1.1.sha256 | tar -xf -; sha256sum -c Exclusive-2525-v1.1.sha256; python3 -m zipfile -e Exclusive-2525-v1.1.zip run11'
if ($LASTEXITCODE -eq 0) { & ..\run11\start.cmd }
```

若只想检查路径，在新包目录运行 `node run.mjs locate`。摘要的 `bin=LAUNCHER/ca1` 表示找到启动器和安装目录里的证书文件。证书变量仅传给本轮进程，沿用环回代理限制。无需改动 CLI 安装目录。测试内容及加密载荷与 v1 相同。

## WSL 下载

进入 Windows 盘上的 `ora-p3-testkit` 仓库目录，确认 origin 指向 `ondesavoir/ora-p3-testkit`。命令用 Python 3 解压，在新目录中只提取验证包、校验文件和指南，保留当前分支及工作文件。

```bash
(
  set -eo pipefail
  git fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-v1
  out=$(mktemp -d ./exclusive2525-XXXXXX)
  git archive FETCH_HEAD Exclusive-2525-v1.1.zip Exclusive-2525-v1.1.sha256 Exclusive-2525-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo 'de09a60f3ad336b521869602a251666b62a822115b7c48aba019ba58310deb30  Exclusive-2525-v1.1.zip' | sha256sum -c -
  python3 -m zipfile -e Exclusive-2525-v1.1.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 在 Windows 运行

1. 在打开的目录里双击 `start.cmd`。CLI 或解包密钥不在默认位置时，按包内 README.txt 指定本机路径。
2. 离线自检显示 `SELF_OK` 后，自动运行 11 组真机采集。建议预留 5–10 分钟。提前停止时在此目录创建 `STOP.txt`，等待清理。
3. 只需私下复制最新的 **`return-2525-*.txt`**。摘要按空行分为两段，`INCOMPLETE` 也可回传。如果自检失败，改发最新的 `check-2525-*.txt`。详细 JSON 留在本机。请勿公开上传密钥、报告或日志。

## 验证范围

每组两个会话各用独立的 SDK 服务、配置和代理。在故障侧检查止损、取消应答、原生结束事件顺序和重放保护，在健康侧检查本轮及下一轮是否继续成功。另测用户取消后快速续发、同轮多请求和只读工具。工具未命中或未观察到所需并发时，该项证据不足。

私有模型、策略与备用模型由本机模拟。程序仅记录切换和重放是否发生，模拟应答不计入原生终态。真实备用服务、生产授权和计费需要另行验收。`COLLECTED` 表示完成采集。符号及结果判读见包内 README.txt。
