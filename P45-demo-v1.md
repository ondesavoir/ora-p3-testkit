# P4.5 单人部署和 Desktop 体验演示 v1

仅用于获准的 Windows x64 + WSL2 Ubuntu 单用户测试机。演示包编号 2423。不要导入已有会话、切换工号、登录真实 W3、使用业务项目或让其他人连接。系统凭据管理器、注册表和单实例锁可能共享。使用空白测试身份。测试不代表灰度、正式计费或高可用验收。

## 首次部署

1. 解压到现有测试仓库根目录下的 `demo45`，所有命令在该目录执行。WSL 使用普通用户，Linux home 需在 ext4，Windows 和 WSL 使用同一份既有 64 位十六进制 v6 密钥文件。目录要可写。不要复制密钥到仓库。
2. WSL 需要 Python 3.10+、cryptography、OpenSSL、findmnt 及 PostgreSQL。优先复用 P3 的工具，只使用 P3 的程序及库，创建独立数据目录。若缺依赖，按本机软件管理要求为 Ubuntu 安装对应的 python3-cryptography、openssl、util-linux、postgresql、postgresql-client。无需编译器或私有仓库权限。Docker 只用于图形监控。默认 WSL 本机端口转发需可用，不对局域网开放。
3. Windows 需要 Node 22.20+、Deno 2.9.5、可从 PATH 调用的 CodeAgent CLI 和支持本地安装插件的 Ora Desktop。用独立的 Windows 测试账号。先在 PowerShell 记录已运行的 Ora 路径 `$ora = (Get-Process Ora | Select-Object -First 1).Path`，然后正常完全退出日常 Desktop 和托盘。也可手动指定完整路径。不要强杀。

WSL 窗口 A（保持前台）

```bash
KEY="/mnt/c/Users/你的Windows用户名/pa45-30.key"
python3 lab.py doctor "$KEY" && python3 -u lab.py up "$KEY"
```

看到 READY mock 后，在同目录的 WSL 窗口 B 做一次检查。每轮测试会产生合成记录，不要连续重复注入故障。

```bash
KEY="/mnt/c/Users/你的Windows用户名/pa45-30.key"
python3 lab.py test "$KEY"
python3 lab.py status
```

预期错误 Key 被拒，模型请求 200、504、200，随后重复遥测只写两行。私有网关两笔各 17，故障一笔用量缺失，公司合成差分 11，私有核对样例 17 不重复计费。全新库首次合成预览为 45。按 UTC+8 日、测试身份、部门和模型列出最多 50 组。模拟和真实映射账号分别为 demo 和 demo-live。preview 仅加总 gateway_private 与 company_delta，plugin_check_only 仅核对。missing 不能视作免费，usage_unclassified 单列，账本保留历史。

Windows PowerShell

```powershell
node -v
deno --version
codeagent --version
node .\desktop.mjs "$HOME\pa45-30.key" --check
node .\desktop.mjs "$HOME\pa45-30.key" "$ora"
```

- 如果父目录的 P3 config.json 已有正确的 desktop 路径，可把最后的 "$ora" 替换为 --auto。保留 PowerShell 直到退出。启动器使用临时 CA，只传给测试进程，不改系统信任。WSL 每次重启都会换证书，先关 Desktop，再重启 WSL 服务与启动器。
- 在测试实例的插件管理中选择从本地文件安装。使用终端打印的 `ora-space.codeagent-v0.8.0-demo.2423.orax`。若提示重启，请彻底退出并再次用命令启动，不能从日常快捷方式启动。检查版本、托管模型及工作区路径。若看到日常会话、登录提示、其他模型可自由切换或真实 Key 输入框，立即退出。不要选 P3 旧包或 v6 探针包。
- 只打开启动器给出的 workspace。配置与数据在 `%LOCALAPPDATA%\OraDemo2423\mock` 或 `live`，不会自动升级日常插件。测试允许两个会话进程，管理端优先 SDK，会话使用 ACP。先在甲发“只回复 OK”，再开乙。每个会话各发两轮，测试上游固定回复 OK。第三个会话预期被容量限制拒绝，先停止一个再试。测试工作区内的 rollup.mjs 供真实体验使用。

## 故障、恢复与监控

在 WSL 窗口 B 按需要独立执行。除 drill.py 外均针对正在运行的主实验环境。

- `python3 lab.py fault` 让下一笔非拨测模拟生成返回 504。只发送一轮，观察另一会话及恢复后请求。辅助请求也可能先命中，不能用这一步判定具体轮次。未触发可用 `python3 lab.py clear` 撤销。避免连续重试。主环境禁用本地降级，没有真实 W3 登录。
- `python3 -B -u drill.py` 在 26440、26441、26444 启动另一套不写账本的网关与模拟上游，连续 10 笔 504 后观察 private → company → HALF_OPEN → private。约 6 分钟，结束自动停。只演示策略与冷却，不让真实 Desktop 切换公司模型。
- `python3 lab.py db-off` 暂停专用测试库，`python3 lab.py db-on` 恢复。一次只做少量模拟请求，恢复后等待几秒再查 `python3 lab.py ledger`。停库期间账本查询不可用。不要关闭系统数据库。此处演示运行中断库，不代表冷启动验收。
- `bash monitor.sh watch` 看实时指标，Ctrl+C 停止查看。或在使用同一个 Linux 网络命名空间、支持 host 网络的 WSL Docker 上执行 `bash monitor.sh start`。首次需要本机有权使用 prom/prometheus:v3.5.0 和 grafana/grafana:12.2.1 镜像。浏览器打开 http://127.0.0.1:26400/d/dept-gateway/ 和 http://127.0.0.1:26490/targets 。仅回环，Grafana 匿名只读。先等待两个采样周期再发送多笔请求，低流量时部分曲线为空。Docker Desktop 若无法抓取 WSL 回环，执行 `bash monitor.sh stop`，改用 watch。不要扩大端口开放范围。
- `python3 lab.py status` 查看健康、就绪、策略及脱敏汇总。主入口 26430 为 HTTPS，管理口 26431 仅本机，26433 为双向 TLS，26434 为本机模拟或受限转发端。PostgreSQL 仅用私有 Unix socket。指标与测试库保留在 ~/.local/share/ora-p45-2423。当前为单实例，不演示 HA。

## 可选的真实编码体验

在获准的测试网络使用短期测试 Key。真实模式会将测试提示、上下文和工具定义发给你指定的真实服务，可能产生费用。先正常退出 Desktop，Ctrl+C 停止窗口 A 等待 STOPPED，再执行

```bash
python3 -u lab.py live "$KEY"
```

输入获准的完整 HTTPS chat/completions 地址、接口真实模型 ID，确认主机后输入 LIVE，再在隐藏提示中输入短期测试 Key。使用系统验证的 TLS，不关闭证书检查，不跟随重定向。只接受兼容 OpenAI Chat Completions 的 Bearer 接口。主网关保持测试模型别名，转发端改写到指定模型，账本模型字段是别名。一次进程最多放行 20 笔生成 HTTP 请求（含辅助及重试），不是 20 轮，也不是金额上限。主动拨测、模型列表仍由本机模拟。仅用于功能体验。

```powershell
node .\desktop.mjs "$HOME\pa45-30.key" --check --live
node .\desktop.mjs "$HOME\pa45-30.key" "$ora" --live
```

真实模式使用另一个空白配置，按输出路径再次安装。只打开新的 workspace。建议提示“请阅读 rollup.mjs，修正合计逻辑，只统计网关私有用量和插件公司用量，排除拨测和私有重复上报，解释为什么结果应为 45。只修改这一个文件。”先检查拟执行的工具和路径，再逐次授权。不要自动批准命令。对话结束后再查账本。真实模式禁止 test、fault、drill 和数据库故障操作。

## 停止和排障

正常退出 Desktop，若启用了图形监控执行 `bash monitor.sh stop`，最后窗口 A 按 Ctrl+C 等待 STOPPED。数据库、安装文件、隔离会话和测试报表保留供复验，短期真实 Key 只在服务进程内使用。不要共享密钥、桥接文件、证书、配置、安装包、原始日志、会话或实验目录。

- WSL_BRIDGE 或 MODE_MISMATCH 时确认 A 仍在运行、两端使用同一密钥路径和模式。不要手工编辑同目录的 ora-2423-bridge.json。
- HTTPS_POLICY 或 DENO_TLS 时检查 WSL 回环转发、两端时钟和本机端口占用。不要关闭证书验证。若插件一直显示获取策略，先核实使用本启动器启动且没有旧实例。
- ORA_PATH 时直接传入 Ora.exe 完整路径。CLI_MISSING 时核对 where.exe codeagent。不要通过覆盖发行环境变量绕过托管设置。
- 回传时只需要工具版本、停止阶段、HTTP 状态、是否正常安装、模型是否锁定、两个会话和第三个名额表现、故障恢复、监控可见性及脱敏数字。真实接口地址、账号和请求内容不回传。
