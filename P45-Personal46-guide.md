# P4.5 个人电脑部署与回退

本包供单人隔离验证。插件基于 2816db6，版本为 `0.8.0-personal.2491.1`。管理端优先 SDK，独占会话走 ACP。使用 30 个驻留名额，空闲 2 小时后每轮最多等约 30 秒检查，满额只选已空闲至少 5 分钟且可恢复的会话。任务、未结束的权限交互、不可验证的历史均不回收。使用过执行、编辑、删除、抓取、子代理或未知工具的进程可能一直保留。没有安全候选时仍拒绝新会话。

这是面向已有 P3 测试账号的本机安装。启动器沿用 v3 系列的同模式配置、历史、登录和工作区，与开始菜单的日常实例分开。只在同一授权测试账号下使用，不换号、不迁移历史。不要将本插件装进日常实例。系统浏览器和凭据管理器仍可能共享。个人包启用了自动回收，常规发行保持关闭。

## 1. 先准备

保存工作，退出 Ora（含系统托盘）。若旧 WSL 网关或监控还在运行，分别按 Ctrl+C，等待退出。无需 Docker 或管理员权限。WSL2 Ubuntu 使用原 P3 普通用户、ext4 主目录、原 PostgreSQL 工具、Python 3.10+、cryptography、OpenSSL 和 Windows 互操作。Windows 沿用 Node 22.20、Deno 2.9.5、CodeAgent CLI 和用户主目录的 pa45-30.key。不要在 shell 或聊天里粘贴密钥值。

### WSL A 下载与检查

仓库位于 C 盘时，可将下面的用户名换成实际值。解压目录必须直接位于仓库根目录内，以便复用父目录 config.json。仅获取新分支，不合并本地工作。已经部署过此版本时直接进入第 2 步。

```bash
(
  set -euo pipefail
  cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit
  git fetch --no-tags origin refs/heads/codex/p45-personal-46-v1
  git archive FETCH_HEAD P45-Personal46-v1.zip P45-Personal46-v1.sha256 P45-Personal46-guide.md | tar -xf -
  sha256sum -c P45-Personal46-v1.sha256
  mkdir personal46
  python3 -m zipfile -e P45-Personal46-v1.zip personal46
  bash personal46/personal.sh doctor
)
```

预期 ZIP OK，WSL 依赖与加密产物 PASS，最后显示 30 slots、2 h、pressure 5 min。若仓库位于其他盘或用户名下，改为实际路径，doctor、private 或 company 后可追加密钥的 WSL 绝对路径。首次解压失败请保留原目录，核实原因后改用新的同级目录，勿覆盖个人配置。

## 2. WSL A 启动部门私有模式

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/personal46
bash personal.sh private
```

首次运行会检查 P3 配置。已有 v3 的 HTTP 配置时自动复用。若文件 config.json 存在，allowReal 必须为布尔值 true，且确已获准使用真实测试模型。切勿提交 config.json。首次缺少缓存时脚本自动进入 setup-http。

1. 确认 realConfigDir 是允许复用的 P3 专用测试目录。检查提示的部门 HTTP 服务地址和模型，正确即可回车。需要输入时使用实际的 /v1 或 /v1/chat/completions 地址，以及去掉 config/ 的模型 ID。
2. 仅在受批准的内网使用短期测试密钥。HTTP 上游明文传送请求、凭据和响应，不验证服务端身份。核对完整目标和固定 IPv4 后，确实允许才输入 HTTP。确认原地址与 Key 可复用时输入 USE，否则按提示选择已有环境变量或隐藏输入。首次会用 Windows 当前用户 DPAPI 保存。密钥不进入 Git。
3. 若地址、IP 或 Key 变化，停掉服务后用 `bash personal.sh setup-http` 重新确认。若无 P3 配置也可以手工设置私有目标。
4. 看到 `POLICY private` 和 `READY private https://127.0.0.1:26430` 后保持窗口。此处 HTTPS 是本机入口。上游仍用已确认的 HTTP。READY 只说明本机就绪，实际可用性要看模型回复。

每次私有网关启动保留最多 20 个真实上游请求的保护，包括辅助请求和重试。超过时可能返回 429，请先核对用量。公司模式没有此保护。两种模式都可能产生实际费用，本机统计不作为正式结算。

## 3. Windows 普通 PowerShell 启动 Ora

```powershell
Set-Location -LiteralPath "$HOME\Desktop\ora-space\ora-p3-testkit\personal46"
$ora = "D:\Users\$env:USERNAME\AppData\Local\ora\ora-desktop.exe"
$key = Join-Path $HOME 'pa45-30.key'
node .\personal.mjs doctor "$ora" "$key"
node .\personal.mjs private "$ora" "$key"
```

确认预检三项为 true。看到 Verified gateway policy: private 后，Ora 弹窗，PowerShell 会等待 Ora 退出。程序会创建缺少的模式目录。首次在此模式下打开 Ora，**务必先在插件管理选择从本地安装，粘贴 Install locally 后的完整 .orax 路径，检查版本为 0.8.0-personal.2491.1 并启用**。单纯更新下载脚本不会替换旧插件。完全退出含托盘，用相同启动命令重新打开。以后相同版本只需启动，无需重复安装。

打开 Workspace 后打印的目录，先只用样例验证。模型应为「部门托管模型（自动路由）」。若看到日常资料或私有模式要求 W3 登录，先退出并检查启动路径。先发一句「请只回复 P45-OK，不调用工具」，再开第二、第三个会话，回到第一个继续交谈验证上下文。等待约 10–30 秒检查第 5 步。可以自然闲置超过 2 小时，再发一句引用第一轮内容的问题。不要为了复验在含敏感数据的目录执行命令。

## 4. 可选切换到公司 W3

退出 Ora 含托盘，再在 A 中按 Ctrl+C 等 STOPPED。保持同一 WSL 用户和目录。监控可以保留。每次只运行一个网关。

```bash
bash personal.sh company
```

读取仓库根目录 config.json 的 companyModel，例如已获批准的 w3/... ID。测试程序会使本地私有拨测按预期失败以切换策略，约 40–60 秒后应看到 READY company。没有有效 P3 模型配置时，可另用 `python3 -Bu play.py company /mnt/c/Users/你的Windows用户名/pa45-30.key` 手工输入已获授权的模型 ID。

在先前的 Windows 窗口执行：

```powershell
node .\personal.mjs company "$ora" "$key"
```

已有测试登录时直接复用。第一次没有登录时，仅允许从明确授权的测试目录复制 W3 登录，确认后输入 W3。已有登录不覆盖。没有可导入的 P3 测试登录或已失效时，运行 `node .\start.mjs login`，按照官方 CLI 登录专用测试账号，退出 CLI 之后再启动。启动时还会单独确认 W3 真实用量。若切换模式后未安装个人插件，按第 3 步安装并重启。公司推理由 CLI 直连公司服务，本机不采集其推理延迟。

## 5. WSL B 监控和回传

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/personal46
bash personal.sh report
bash personal.sh monitor
```

监控可选，首次启动需下载并检查 Grafana 和 Prometheus，已缓存时复用。如下载受限，跳过 monitor 即可使用 report。打开 [模型看板](http://127.0.0.1:26400/d/p45-models/) 和 [采集目标](http://127.0.0.1:26490/targets)。要再看 report 可另开 WSL 窗口。报告只显示本次启动之后的汇总，延迟上报可能来自前一次使用。只回传 report 输出、插件版本、是否有真实回复和脱敏错误阶段。不要回传本机地址、路径、密钥、完整终端日志、登录文件、聊天或配置。

## 6. 停止与回退

先退出 Ora 含托盘，再在 A 和 B 分别 Ctrl+C。保留已保存的配置、数据和缓存。若要恢复旧的隔离体验，在原 v3.2 目录重新启动对应模式，按旧手册重新安装此前的 0.8.0-demo.2423.30 插件并重启。不要删除会话或用户数据。若只想用原来的日常 Ora，完全退出隔离实例后按以前的方式从开始菜单启动即可。

常见情况：CLOSE_ORA 表示已有 Ora 未退出；MODE_MISMATCH 表示两端模式不一致；WSL_BRIDGE 或 HTTPS_POLICY 时检查 A 是否 READY、Windows 与 WSL 是否使用同一个密钥文件以及 localhost 转发。DENO_TLS 时检查本机证书和时间，不要关闭 TLS 校验。若出现登录、计量异常或疑似串会话，请停止个人测试并保留脱敏结果。
