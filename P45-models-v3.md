# P4.5 v3 · Grafana 和两个真实模型

在同一台公司电脑上开两个 WSL Ubuntu 终端（A 管网关、B 管监控）和一个 Windows PowerShell。先体验私有模型，关掉测试 Ora 和网关后再体验公司模型。两次保留同一个 Grafana。也可直接从公司模式开始。无需填写问卷。

## 准备

正常退出所有 Ora，包括托盘。在运行 v2 的 WSL 终端按 Ctrl+C，等 STOPPED。如果以前单独开过旧监控，在旧目录执行 `bash monitor.sh stop`。保留原有 P3 工具和包解密文件 pa45-30.key。

- 使用已获准的单用户测试电脑、短期部门测试密钥和 W3 测试身份。模型可接收问题、工作区内容、工具说明和辅助请求，可能计费。只在随包样例目录操作。不要上传密钥、配置、凭据、完整日志。包解密文件只用于本机演示，不能用作模型密钥。
- 继续使用 v2 的 WSL2 Ubuntu x86_64、普通用户 ext4 主目录、Python 3.10+、cryptography、OpenSSL、P3 PostgreSQL 工具或已安装的 PostgreSQL。Windows 使用原有 Ora、Node 22.20、Deno 2.9.5 和 CodeAgent CLI。
- 监控要能用 Linux Docker 的 host 网络和 curl。容器使用 grafana/grafana:12.2.1、prom/prometheus:v3.5.0，首次启动可能拉取镜像。不能拉取时请先从公司允许的来源准备这两个镜像。服务仅监听本机，Grafana 允许本机匿名只读，不做端口转发到局域网。

## 1　WSL A 下载并启动私有模式

把下方用户名改成自己的。已解压则从 cd demo45v3 开始。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit
git fetch origin codex/p45-local-demo-v1 &&
git show FETCH_HEAD:P45-models-v3.zip > P45-models-v3.zip &&
git show FETCH_HEAD:P45-models-v3.sha256 | sha256sum -c - &&
python3 -m zipfile -e P45-models-v3.zip demo45v3
cd demo45v3
KEY=/mnt/c/Users/你的Windows用户名/pa45-30.key
python3 -B play.py doctor "$KEY" && python3 -Bu play.py private "$KEY"
```

1. 确认包校验 OK，预检 PASS。按顺序输入部门批准的完整 HTTPS 地址（以 /chat/completions 结尾，不带密钥、查询参数或片段）、接口接受的真实模型 ID。该地址需从 WSL 可直连，兼容 OpenAI Chat Completions 的流式响应和工具调用。证书应受 WSL 信任。
2. 核对终端打印的主机名和模型，输入 LIVE，再在隐藏输入框粘贴短期 API Key 原值，不加 Bearer。服务只在内存使用此密钥，不传给 Ora。最多向真实私有接口发出 20 次 HTTP 请求，含重试和辅助调用。
3. 看到 READY private 后保留窗口。私有健康探测和模型列表在本机模拟，READY 只说明本机策略就绪。演示网关使用 config/GLM-5 别名，转发时替换为刚才输入的模型。真实请求会在 A 显示 LIVE request，仍需观察 Ora 的实际回答。若出现 Private service degraded，先停止发消息并退出 Ora。

## 2　WSL B 启动监控

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/demo45v3
docker info >/dev/null && bash monitor.sh start
```

看到 READY 后在 Windows 浏览器打开 [双模型体验](http://127.0.0.1:26400/d/p45-models/)，另有 [网关指标](http://127.0.0.1:26400/d/dept-gateway/) 和 [采集状态](http://127.0.0.1:26490/targets)。采集状态中的 dept-gateway 和 p45-ledger 均应显示 UP。若只有容器启动但采集失败，核对 WSL Docker 的 host 网络，先 bash monitor.sh stop，修好后重新 start。可临时运行 `python3 -B play.py status` 查看本次汇总。

## 3　Windows PowerShell 启动私有体验

按实际情况调整下方路径。不要从开始菜单启动。

```powershell
Set-Location "$HOME\Desktop\ora-space\ora-p3-testkit\demo45v3"
$ora = "$env:LOCALAPPDATA\ora\ora-desktop.exe"
$key = "$HOME\pa45-30.key"
node .\start.mjs private "$ora" "$key"
```

看到 Verified gateway policy: private 后进入 Ora。两种模式使用各自的测试目录，第一次进入每种模式时都按下面步骤操作。

1. 在插件管理中从本地文件安装 PowerShell 打印的 Install locally 对应 .orax，确认 CodeAgent 0.8.0-demo.2423 已启用。若要求重启，正常退出含托盘，重跑当前模式的 node 启动命令。
2. 只打开 Workspace 打印的路径，里面有 rollup.mjs。新建一条 CodeAgent 会话，保留“部门托管模型（自动路由）”。如果看到日常工作区、个人账号或私有模式要求 W3 登录，先退出检查。
3. 发送下方问题，可允许读取该样例文件，不批准执行命令或写入。等回答结束，观察约 10–30 秒。

> 请只读分析工作区的 rollup.mjs。为什么会算出 71？若排除探测请求、私有用量只算网关、公司用量只算插件，应得到多少？给出一条最小修改建议，不要执行命令或修改文件。

预期解释 34 + 17 + 11 + 9，去掉 17 和 9 后应为 45。若无法读取文件，可以直接粘贴此样例代码。看“私有路由生效”、私有网关请求和私有 Token。一次提问可能触发多次请求，真实上游缺少 usage 时看“本次用量缺失行”。单次请求的首字延迟图可能暂时无值。

## 4　切到公司模型

1. 完整退出测试 Ora（含托盘），在 WSL A 按 Ctrl+C，等 STOPPED。WSL B 的监控保留。切换窗口内可能短暂显示离线。
2. 在原 Windows PowerShell 运行下行，打开官方 CodeAgent CLI。在 CLI 的正常登录流程中使用获准的 W3 测试身份。记下可用模型的完整 w3/... ID，也可在之前能用的 P3 本机配置中核对 companyModel。正常退出 CLI，等 Test login file present。登录状态由官方 CLI 管理，文件存在不保证授权有效。

```powershell
node .\start.mjs login
```

3. 在 WSL A 原目录运行下行，输入准确的 w3/... ID。无需私有 Key。脚本在本机模拟连续私有拨测失败，等真实网关切换策略，约 40–60 秒。出现 Local private probe failed as planned 属于演示预期，等 READY company 后继续。

```bash
python3 -Bu play.py company "$KEY"
```

4. 回到原 PowerShell。在下行命令打印公司模型 ID 后核对，确认允许真实调用才输入 W3。公司流量由 Windows 官方 CLI 直接发往 W3，私有请求的 20 次保护不适用于公司模式。

```powershell
node .\start.mjs company "$ora" "$key"
```

5. 按第 3 步用这次打印的路径安装插件、打开新样例目录，在新会话中问同一个问题。看“公司路由生效”、模型回答、“公司用量上报记录”和“公司 Token 差分”。公司调用不经过私有推理网关，网关不显示其首字延迟。插件可能延迟上报，零值不能证明未调用或免费。面板展示本次服务启动后新写入的汇总，曲线可能包含前一次启动的数据和延迟写入，不用于结算。

## 5　退出或排查

正常退出 Ora，WSL A 按 Ctrl+C 等 STOPPED，WSL B 运行 `bash monitor.sh stop`。测试目录和登录状态保留。如需注销，重新执行 login，使用官方 CLI 的退出登录流程，注销后出现 NO_TEST_LOGIN 属正常现象。按公司要求撤销短期授权。Windows 独立数据位于 %LOCALAPPDATA%\OraP45Models，WSL 数据位于 ~/.local/share/ora-p45-models。测试配置目录隔离，浏览器、系统凭据和操作系统账号仍可能共享。

| 提示 | 怎么处理 |
|---|---|
| ORA_PATH 或 CLOSE_ORA | 确认 exe 的绝对路径，退出所有 Ora 和托盘后重试。 |
| WSL_BRIDGE 或 MODE_MISMATCH | 两端用同一个包密钥文件，等 WSL A 打印对应的 READY 后重试。 |
| DENO_TLS 或 HTTPS_POLICY | 检查 Windows 到 WSL 的 localhost 转发和代理排除设置。保持证书校验。 |
| CLI_EXIT、NO_TEST_LOGIN 或 RUN_LOGIN_FIRST | 确认官方 codeagent 可运行并完成测试身份登录。若 CLI 没有在测试目录写入凭据，请停下，不要复制个人凭据。 |
| EXISTING_KEY | 测试配置已有其他密钥，启动器不会覆盖。先确认使用的是独立测试配置。 |
| 私有调用 401、429 或超时 | 核对短期授权、请求额度、WSL 到部门接口的网络和受信任证书。 |

体验无需回传文件。若要排障，只提供模式、失败步骤、脱敏错误码和面板是否变化。
