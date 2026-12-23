# P4.5 v3.1 · 复用 P3 配置，体验部门 HTTP 模型和公司 W3

使用之前的测试仓库，本地 config.json 和 demo45v31 在同一层。安装包不含测试配置、地址、凭据或真实模型 Key。原 v3 的 HTTPS 模式仍可用，见文末。无需问卷或回传文件。

## 1　WSL A 获取演示包

先退出 Ora（包括托盘），在运行旧网关的窗口按 Ctrl+C 等 STOPPED。v3 监控可以保留。将下方用户名替换成实际值，使用此前的 WSL2 Ubuntu、Node、Deno 和 CodeAgent 环境。不要用 sudo。无需切换分支。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit
git fetch origin codex/p45-local-demo-v1 &&
git show FETCH_HEAD:P45-models-v3.1.zip > P45-models-v3.1.zip &&
git show FETCH_HEAD:P45-models-v3.1.sha256 | sha256sum -c - &&
python3 -m zipfile -e P45-models-v3.1.zip demo45v31
cd demo45v31
KEY=/mnt/c/Users/你的Windows用户名/pa45-30.key
python3 -B play.py doctor "$KEY"
```

出现 OK 和 PASS 后继续。若 P3 的 config.json 存在，需要其中 allowReal 为 true。仅在获准使用真实测试服务时启用。工具不会改写 P3 文件。

## 2　第一次配置部门 HTTP

```bash
python3 -Bu play.py setup-http
```

1. 提示读取 P3 目录时，核实 realConfigDir 是获准的专用测试目录，回车读取 settings.json 的 enterprise 部分，输入 n 跳过。不会搜索其他账号目录。
2. 确认 HTTP API base。若已有 enterprise.apiBaseUrl 且为 HTTP，直接回车接受。若为空，输入例如 http://部门IPv4:端口/v1 或完整的 /v1/chat/completions 地址。主机名需在 WSL 能解析为单个 IPv4。不要带查询串或密钥。默认不采用 P3 的 gateway 字段，那个地址可能指向模拟服务。
3. 确认实际 API 模型名。取 enterprise.mainModel 和 privateModel，去除 config/ 前缀。候选一致时可按回车，冲突时按部门接口填写实际 ID。
4. 核对目标、IP 和模型。HTTP 明文传输 Bearer Key、输入和回复，无法验证服务端身份。只在部门允许的受控网络内使用短期测试 Key 和无敏感信息的样例。确认后输入 HTTP。
5. 地址与原配置一致，且原 enterprise.apiKey 是获准的 HTTP 短期测试 Key 时，可输入 USE 复用。若 WSL 已有相应的 P3_MODEL_KEY，提示时可输入 ENV。否则回车后在隐藏输入框只输入一次新 Key，不带 Bearer。不要把密钥写在命令行或发给他人。
6. 看到 SAVED private-http。设置过程不会调用模型。首次需 Windows PowerShell 和 WSL Windows 互操作。Windows 当前用户的 DPAPI 保护地址、固定 IP、模型和 Key，保存在 ~/.local/share/ora-p45-models/private-http.dpapi。以后只用下一步命令。测试 Key 过期或目标变化时重跑 setup-http。不会自动跟随重定向、切换到其他 IP 或用新的 P3 地址替换已确认地址。

## 3　启动私有模型和监控

WSL A 每次执行以下命令。重新打开终端后，先 cd 到 demo45v31，重新设置第 1 步的 KEY 变量。每次启动最多 20 次真实上游 HTTP 请求，含重试和辅助请求。只有 WSL 到部门上游这段使用 HTTP。

```bash
python3 -Bu play.py private-http "$KEY"
```

等 READY private，保留窗口。另开 WSL B，在同一目录执行下行。已经运行 v3 监控时直接打开页面。

```bash
bash monitor.sh start
```

使用 Linux Docker host 网络。访问 [Grafana 双模型大盘](http://127.0.0.1:26400/d/p45-models/)，每 5 秒刷新。WSL B 可执行 `python3 -B play.py status` 查看汇总。

在 Windows PowerShell 执行以下命令，根据实际安装位置调整 exe 和路径。

```powershell
Set-Location "$HOME\Desktop\ora-space\ora-p3-testkit\demo45v31"
$ora = "$env:LOCALAPPDATA\ora\ora-desktop.exe"
$key = "$HOME\pa45-30.key"
node .\start.mjs private "$ora" "$key"
```

首次进入时从 Install locally 对应路径安装插件 0.8.0-demo.2423，只打开 Workspace 对应的示例目录。沿用已安装的 v3 测试资料。新建一条会话，问“请只读分析 rollup.mjs，排除探测、私有只算网关、公司只算插件后结果是多少？不要执行命令或改文件。”预期为 45。观察 WSL A 的 LIVE request、实际回答和 Grafana 私有 Token。READY 只代表本机策略就绪。

## 4　复用 P3 公司模型和测试登录

先退出 Ora 含托盘。WSL A 按 Ctrl+C 等 STOPPED，监控留着。可跳过私有体验，直接从此处开始。

**首次登录**　在第 3 步的 PowerShell 窗口执行下行。若 v3 公司模式已经登录，跳过这条。

```powershell
node .\start.mjs import-p3
```

核对显示的 P3 realConfigDir 路径和公司模型。只有在公司允许复制该专用测试身份的登录文件时，才输入 W3。仅将 .credentials.json 复制一次到 %LOCALAPPDATA%\OraP45Models\company\home\.cac。不覆盖已有文件，不同步后续更新，不把 W3 凭据交给 WSL。原 P3 目录保持不变。没有授权、没有文件、登录过期或不愿复制时，改用 `node .\start.mjs login` 在隔离环境按官方流程登录。不要导入个人账号。系统和浏览器登录状态仍可能共享。

**每次启动**　在 WSL A 执行下行，自动从 P3 config.json 取 companyModel。无需输入公司模型 ID。等待本地模拟私有拨测失败约 40–60 秒，看到 READY company。

```bash
python3 -Bu play.py p3-company "$KEY"
```

回到原 PowerShell，执行下行。核对公司模型后输入 W3 确认真实调用。公司模式由官方 CLI 直连 W3，可能计费，不受私有模式 20 次保护。

```powershell
node .\start.mjs company "$ora" "$key"
```

公司与私有模式各自使用独立目录，首次在公司模式按新打印的路径安装插件并打开样例。问同样的问题，看回答和 Grafana 公司路由、用量上报及 Token 差分。没有上报时不能推断未调用或未扣费。

## 5　结束与清理

正常退出 Ora，WSL A 按 Ctrl+C 等 STOPPED，WSL B 执行 `bash monitor.sh stop`。停止服务后如需移除 HTTP 加密缓存，运行 `python3 -B play.py forget-http`。这不会删除原 P3 设置，也不会使已签发的 Key 或 W3 凭据失效。按公司规定撤销测试 Key 和登录授权。

---

## 可选的 HTTPS 与手工 W3 入口

HTTPS 部门地址仍可用 `python3 -Bu play.py private "$KEY"`，按提示手工输入完整 HTTPS chat/completions 地址、模型名、LIVE 和短期测试 Key。若没有 P3 公司模型配置，可用 `python3 -Bu play.py company "$KEY"` 输入完整 w3/... 模型名。

## 常见问题

| 提示 | 怎么处理 |
|---|---|
| ORA_PATH 或 CLOSE_ORA | 确认 exe 的绝对路径，退出所有 Ora 和托盘后重试。 |
| WSL_BRIDGE 或 MODE_MISMATCH | 两端用同一个包密钥文件，等 WSL A 打印对应的 READY 后重试。 |
| DENO_TLS 或 HTTPS_POLICY | 检查 Windows 到 WSL 的 localhost 转发和代理排除设置。保持证书校验。 |
| CLI_EXIT、NO_TEST_LOGIN 或 RUN_LOGIN_FIRST | 确认官方 codeagent 可运行并完成测试身份登录。若 CLI 没有在测试目录写入凭据，请停下，不要复制个人凭据。 |
| EXISTING_KEY | 测试配置已有其他密钥，启动器不会覆盖。先确认使用的是独立测试配置。 |
| 私有调用 401、429 或超时 | 核对短期授权、请求额度、WSL 到部门接口的网络和受信任证书。 |

体验无需回传文件。若要排障，只提供模式、失败步骤、脱敏错误码和面板是否变化。
