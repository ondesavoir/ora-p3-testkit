# P4.5 v3.2 公司电脑操作手册

**从 v3.1 升级**　上限已由 2 调至 30 个同时驻留的会话，管理进程单独计算。此版本仍是单人体验包。每个会话使用独立 CLI，资源占用会随会话数增加，模拟测试不代表实机可以同时承载 30 个模型任务。私有演示每次启动的 20 次上游请求保护不变。

1. 退出测试 Ora 和托盘。执行 2A 下载到新的 demo45v32 目录。已运行的 v3.1 网关和原生监控可以保留，后续从 v3.2 目录启动。包密钥、HTTP 配置、W3 测试登录和同模式工作区继续复用。
2. 如果 A 已就绪，直接去第 6 步或第 7.4 步。未启动时按第 9 步运行。用新目录的 start.mjs 启动后，必须在 Ora 插件管理中从本地安装本次打印的 .orax，确认启用 0.8.0-demo.2423.30。私有和公司模式各自安装。仅更新脚本不会替换 Ora 里已安装的旧版。
3. 完全退出 Ora 含托盘，重新执行对应的 Windows 启动命令。保留前两个会话，再开第三个发送一条测试消息，然后回到前两个确认能继续使用。无需一次开满 30 个。

**开始前先替换路径**　将全文的 你的Windows用户名 换为实际目录名。示例仓库和包密钥位于 C 盘，Ora 位于 D 盘。如果安装位置不同，请同步调整 Windows 路径和 WSL 挂载点，例如 D 盘对应 /mnt/d。仅在本机修改路径，切勿提交个人配置。

**适用环境**　已克隆 P3 测试仓库，WSL2 Ubuntu 拉代码和运行网关，Windows 打开 Ora，部门私有接口用 HTTP，公司模型用 W3，监控使用原生 Grafana 和 Prometheus。无需 Docker。适用于 P3 演示分支 codex/p45-local-demo-v1，对应 [#2425](https://github.com/ora-space/circus/issues/2425)。

| 你现在的状态 | 从哪里开始 |
|---|---|
| 只用过 v2，或还没解压 v3.2 | 按 1–8 首次完整体验 |
| 已解压 v3.2，缺少免 Docker 监控脚本 | 只执行 2B，再按需继续 |
| A 已经显示 READY | 保留 A，缺脚本时在 B 执行 2B，然后去第 5 步 |
| 只想先用公司模型 | 完成 1、2、3 的预检，跳到 7，再按 5、6 操作 |
| 以前已完成初始化 | 看第 9 节日常速查 |

## 1　准备三个窗口

| 窗口 | 用途 | 使用期间 |
|---|---|---|
| WSL A | 本机网关、数据库和模型路由 | 前台保持运行，每次只开一个模式 |
| WSL B | 原生 Grafana 和 Prometheus | 前台保持运行，切换模型无需退出 |
| Windows PowerShell | 测试登录和启动 Ora | 保留窗口，便于复用路径变量 |
| Windows 浏览器 | 查看 Grafana | 与 Ora 并排使用 |

使用同一个 WSL 发行版、同一普通用户，主目录位于 ext4。已有 v3 服务时按上表选择入口。全新启动前先保存工作，退出所有 Ora 窗口和托盘图标。旧网关在其原终端按 Ctrl+C 等 STOPPED。旧监控占用端口时先退出旧实例。无需删除旧会话、卸载插件、切分支或重新 clone。

Windows PowerShell 先运行以下命令。每次新开 PowerShell 都重新设置这三个变量。

```powershell
$repo = 'C:\Users\你的Windows用户名\Desktop\ora-space\ora-p3-testkit'
$ora  = 'D:\Users\你的Windows用户名\AppData\Local\ora\ora-desktop.exe'
$key  = 'C:\Users\你的Windows用户名\pa45-30.key'
Set-Location -LiteralPath $repo
Test-Path -LiteralPath $ora -PathType Leaf
Test-Path -LiteralPath $key -PathType Leaf
node -v
deno --version
codeagent --version
```

前两项应为 True。之前使用的版本为 Node 22.20.0、Deno 2.9.5、CodeAgent CLI 1.2615.02.02-03。包密钥文件名是 pa45-30.key，仅供本机演示包解密和本机通信。不要把它填到部门 API Key 输入框。

**只检查 P3 配置是否就绪**。下列命令只输出布尔值，不打印账号、地址或凭据。

```powershell
if (Test-Path -LiteralPath '.\config.json' -PathType Leaf) {
    $p3 = Get-Content -LiteralPath '.\config.json' -Raw -Encoding UTF8 | ConvertFrom-Json
    [pscustomobject]@{
        AllowReal = ($p3.allowReal -is [bool] -and $p3.allowReal)
        PrivateModel = ($p3.privateModel -cmatch '^config/.+')
        CompanyModel = ($p3.companyModel -cmatch '^w3/.+')
        TestConfigDir = ($p3.realConfigDir -and (Test-Path -LiteralPath $p3.realConfigDir -PathType Container))
    }
} else {
    Write-Output 'P3 config.json missing'
}
```

- 文件存在时，复用命令要求 allowReal 是布尔值 true。仅在确实获准使用真实模型时，才用本地编辑器核对并按需修改。保留原有其他字段，不要把配置提交到 Git。
- privateModel 为空时可在初始化手填。companyModel 应为 CLI 认可的完整 w3/... ID。realConfigDir 应为专用测试配置目录的 Windows 绝对路径。
- 没有配置文件也可手工设置私有模型。公司模式可用第 7 步的手动入口。缺少登录文件时用官方 CLI 登录。
- 只打开随包示例，不使用日常工作项目。真实调用可能产生费用，包括辅助请求。HTTP 会明文传输 Bearer Key、问题和回复，无法验证服务端身份。仅在部门允许的受控网络使用短期测试 Key。W3 需要获准的公司测试账号。

## 2　WSL 下载和校验

### 2A　完整安装或更新

在 WSL A 运行。整段执行，两次校验都成功才继续。会更新 demo45v32 内的演示文件，保留仓库根目录原有 config.json。已修改过演示脚本时先保存自己的修改。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit &&
git fetch origin codex/p45-local-demo-v1 &&
git show FETCH_HEAD:P45-models-v3.2.zip > P45-models-v3.2.zip &&
git show FETCH_HEAD:P45-models-v3.2.sha256 | sha256sum -c - &&
python3 -m zipfile -e P45-models-v3.2.zip demo45v32 &&
git show FETCH_HEAD:monitor-native.sh > demo45v32/monitor-native.sh &&
git show FETCH_HEAD:monitor-native.sha256 | (cd demo45v32 && sha256sum -c -)
```

看到 P45-models-v3.2.zip: OK 和 monitor-native.sh: OK，跳到第 3 步。ZIP 已包含免 Docker 监控脚本，上述步骤同时校验分支上的独立副本。此处只用 git fetch 和 git show，不用 git pull 或 git switch。

### 2B　已经有 demo45v32，只补监控脚本

如已执行 2A，跳过。可在 WSL B 单独执行，不中断窗口 A。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit &&
git fetch origin codex/p45-local-demo-v1 &&
git show FETCH_HEAD:monitor-native.sh > demo45v32/monitor-native.sh &&
git show FETCH_HEAD:monitor-native.sha256 | (cd demo45v32 && sha256sum -c -)
```

## 3　WSL A 预检与首次部门配置

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/demo45v32
KEY=/mnt/c/Users/你的Windows用户名/pa45-30.key
python3 -B play.py doctor "$KEY"
```

预期 PASS WSL dependencies + encrypted payloads。依赖原有 P3 PostgreSQL 工具或本机 PostgreSQL、Python 3.10+、cryptography、OpenSSL、findmnt，以及 WSL2 Linux x86_64。预检不调用模型。只用公司模型时跳到第 7 步。

首次设置部门 HTTP 或轮换 Key 时，在 A 没有运行服务的情况下执行：

```bash
python3 -Bu play.py setup-http
```

| 提示 | 输入 |
|---|---|
| Read enterprise defaults | 核对 realConfigDir 是专用测试目录再回车。输入 n 可跳过读取 |
| HTTP API base | 默认值正确就回车。为空时输入部门实际 HTTP 地址，如 http://部门主机:端口/v1 或完整 /v1/chat/completions，不能含密钥和查询串 |
| Actual department API model ID | 默认值正确就回车。出现两个候选时输入实际接口的模型 ID，去掉 config/ 前缀 |
| Type HTTP to approve | 核对完整目标、固定 IPv4 和模型名，确认允许明文调用再输入 HTTP |
| Use P3 enterprise.apiKey | 仅在 URL 与原地址完全一致、原 Key 获准用于 HTTP 测试时输入 USE，否则回车 |
| Use the WSL P3_MODEL_KEY | 只有当前 WSL 环境已配置对应短期 Key 时才出现。确认后输入 ENV，否则回车 |
| Temporary HTTP test key | 只有未复用时才出现。隐藏输入测试 Key 原值，去掉 Bearer 前缀 |

看到 SAVED private-http 即完成，初始化不会发起推理。程序参考 enterprise.apiBaseUrl、enterprise.mainModel 和 privateModel。不要使用 P3 的本机模拟 gateway 地址。首次解析需要单个 IPv4，后续只连已确认的 IP。配置使用当前 Windows 用户的 DPAPI 加密存入 ~/.local/share/ora-p45-models/private-http.dpapi，依赖 WSL 能调用 Windows PowerShell。加密仅保护本地存储。

## 4　WSL A 启动私有模式

```bash
python3 -Bu play.py private-http "$KEY"
```

预期出现以下两行。保留窗口。

```text
POLICY private
READY private https://127.0.0.1:26430
```

本机入口仍显示 HTTPS。WSL 转发到部门服务才走配置的 HTTP。模型列表与健康拨测由本机模拟，网关显示 config/GLM-5 为托管别名。实际转发会换成配置的部门模型 ID。READY 只代表本机就绪。每次启动最多 20 次真实私有上游请求，含重试、辅助调用。一次对话可能产生多条请求。

## 5　WSL B 启动免 Docker 监控

等 A 出现 READY private 或 READY company 后，在 B 运行：

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/demo45v32
bash monitor-native.sh
```

脚本使用 bash、curl、tar、sha256sum、python3、flock、openssl。首次下载约 296 MiB，校验后解压到 WSL 用户目录。后续直接复用，不需要 sudo、Docker 或 systemd。看到 READY http://127.0.0.1:26400/d/p45-models/ 后不要关 B。

| Windows 浏览器入口 | 看什么 |
|---|---|
| [双模型大盘](http://127.0.0.1:26400/d/p45-models/) | 网关采集、路由、私有请求、两类用量、缺失记录和延迟 |
| [网关大盘](http://127.0.0.1:26400/d/dept-gateway/) | 网关请求、性能和拨测 |
| [Prometheus 采集目标](http://127.0.0.1:26490/targets) | dept-gateway、p45-ledger 都应为 UP |

仅监听回环地址，Grafana 本机匿名只读。每 5 秒刷新，默认显示近 15 分钟。切换 A 时短暂断采正常，历史曲线可能包含上个模式。

**不方便下载监控组件时**，可继续体验模型。未启动 Grafana 时在 B 任选下列命令。若 B 已被占用，可另开 WSL 终端进入相同目录。

```bash
# 单次查看当前策略和用量
python3 -B play.py status
# 每 5 秒刷新汇总，按 Ctrl+C 停
watch -n 5 python3 -B play.py status
# 或查看原始网关指标，按 Ctrl+C 停
bash monitor.sh watch
```

**离线放包**　如果 WSL 下载失败，可在公司允许的环境下载 [Grafana OSS 12.2.1 Linux amd64](https://dl.grafana.com/grafana/release/12.2.1/grafana_12.2.1_18655849634_linux_amd64.tar.gz) 和 [Prometheus 3.5.0 Linux amd64](https://github.com/prometheus/prometheus/releases/download/v3.5.0/prometheus-3.5.0.linux-amd64.tar.gz)，保留原名和压缩格式。若存放在 Windows 默认下载目录，在 B 执行：

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/demo45v32
downloads=/mnt/c/Users/你的Windows用户名/Downloads
mkdir -p ~/.cache/ora-p45-native &&
cp "$downloads/grafana_12.2.1_18655849634_linux_amd64.tar.gz" ~/.cache/ora-p45-native/ &&
cp "$downloads/prometheus-3.5.0.linux-amd64.tar.gz" ~/.cache/ora-p45-native/ &&
bash monitor-native.sh
```

Windows 下载目录在其他盘时只改 downloads。脚本会核对官方 SHA-256，校验失败时用正确压缩包替换缓存中的同名文件，保留校验。

## 6　Windows 打开 Ora，验证真实回复

在第 1 步的 PowerShell 中执行对应模式的一条启动命令。为方便新开终端，下面再次列出完整路径。

```powershell
Set-Location -LiteralPath 'C:\Users\你的Windows用户名\Desktop\ora-space\ora-p3-testkit\demo45v32'
$ora = 'D:\Users\你的Windows用户名\AppData\Local\ora\ora-desktop.exe'
$key = 'C:\Users\你的Windows用户名\pa45-30.key'
```

**私有模式**，确认 A 为 READY private。

```powershell
node .\start.mjs private "$ora" "$key"
```

**公司模式**，先按第 7 步完成登录和路由切换，确认 A 为 READY company。

```powershell
node .\start.mjs company "$ora" "$key"
```

公司模式每次启动会显示公司模型 ID，核对后输入 W3，确认允许真实调用。私有模式看到 Verified gateway policy: private，公司模式应为 company。不要从开始菜单启动。

1. 首次打开每种模式时，在 Ora 插件管理中选择本地安装。把 PowerShell 的 Install locally 后面的完整 .orax 路径粘贴到文件框，确认 CodeAgent 0.8.0-demo.2423.30 已启用。同版本已启用可跳过。若要求重启，完全退出含托盘，再执行当前模式的启动命令。
2. 打开 PowerShell 打印的 Workspace 目录，确认有 rollup.mjs。私有与公司模式分开保存，原 v3 的同模式测试数据可复用。看不到日常会话属于预期。看到日常资料、私有模式要求 W3 登录或可手动切换模型时先暂停，不要输入个人凭据。
3. 新建一个 CodeAgent 会话。模型显示“部门托管模型（自动路由）”，在网关切换策略，无需手动切换。每个插件实例最多同时驻留 30 个独占会话。已存历史数量不计入此上限，加载后会占用名额。
4. 发送下方相同问题，可允许读取样例文件，不批准命令执行或文件修改。

> 请只读分析工作区的 rollup.mjs，说明为什么当前会算出 71。如果排除探测请求，私有模型只统计网关记录，公司模型只统计插件记录，正确结果是多少？给出最小修改建议，不要运行命令或修改文件。

如果模型不能读取样例，可补发“有四条记录，私有网关 34、私有插件 17、公司插件 11、私有网关探测 9。请按上述规则计算。”预期解释 34 + 17 + 11 + 9 = 71，去掉重复核对的 17 和探测的 9，保留 34 + 11 = 45。这里的 45 是样例答案，与实际对话消耗的 Token 无关。

| 对照点 | 部门私有 | 公司 W3 |
|---|---|---|
| WSL A | POLICY private，发消息后出现 LIVE request | POLICY company，拨测失败提示为预期 |
| Ora | 针对问题给出实际分析 | 用相同样例比较回答和速度 |
| Grafana | 私有路由生效，私有请求增加；上游有 usage 时 Token 增加 | 公司路由生效，关注公司用量上报和 Token 差分 |
| 观察限制 | 请求少时首字延迟可能暂时无值 | 官方 CLI 直连 W3，私有网关没有公司推理延迟 |

等待约 10–30 秒再看图。status 的 private_requests、private_tokens、company_reports、company_tokens、missing_usage 分别表示本次服务启动后新写入的私有网关记录数、私有 Token、公司上报记录数、公司 Token、缺少用量的记录数。延迟送达的记录也可能计入，零值不能证明未调用或免费，不能用于正式结算。

## 7　从私有切换到公司 W3

若直接体验公司模型，确保已经完成第 1–3 步的下载和预检，跳过停止私有模式的动作。

**7.1 先退出或等待**

保存并退出 Ora，包括系统托盘。WSL A 有服务运行时按 Ctrl+C，等 STOPPED。若 B 已运行，保持开启。切换过程中看板可能短暂离线。

**7.2 Windows 首次复用 P3 测试登录**

确认是公司允许复制的专用测试账号。已完成 v3 公司登录且仍有效时可跳过。

```powershell
Set-Location -LiteralPath 'C:\Users\你的Windows用户名\Desktop\ora-space\ora-p3-testkit\demo45v32'
node .\start.mjs import-p3
```

核对打印的 realConfigDir 目录与 w3/... 模型 ID。只有在确认允许复制时，输入 W3。程序将该目录的 .credentials.json 复制一次到 %LOCALAPPDATA%\OraP45Models\company\home\.cac，已有登录不覆盖。不会复制个人 settings.json 或将 W3 登录文件交给 WSL。以后 P3 登录更新不会自动同步。

如果没有导入授权、没有 P3 登录文件或登录已过期，在相同目录运行官方登录入口：

```powershell
node .\start.mjs login
```

在官方 CLI 内使用获准的 W3 测试账号登录，记下完整模型 ID，然后正常退出 CLI。Test login file present 只说明登录文件存在，实际授权以真实回复为准。

**7.3 WSL A 启动公司策略**

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/demo45v32
KEY=/mnt/c/Users/你的Windows用户名/pa45-30.key
python3 -Bu play.py p3-company "$KEY"
```

p3-company 自动取仓库根目录 config.json 的 companyModel。缺少公司模型配置且已获授权时，可用 `python3 -Bu play.py company "$KEY"` 手动输入可用的完整 w3/... ID。两个命令选一个。

这里故意让本机私有拨测连续失败。Local private probe failed as planned 是预期现象，不会使公司的真实部门服务故障。等待约 40–60 秒，直到 POLICY company 和 READY company。若未切换就停止排查。若没有运行 B，现在按第 5 步启动。

**7.4 Windows 启动公司模式**

```powershell
Set-Location -LiteralPath 'C:\Users\你的Windows用户名\Desktop\ora-space\ora-p3-testkit\demo45v32'
$ora = 'D:\Users\你的Windows用户名\AppData\Local\ora\ora-desktop.exe'
$key = 'C:\Users\你的Windows用户名\pa45-30.key'
node .\start.mjs company "$ora" "$key"
```

核对模型名再输入 W3。这里确认的是本次真实调用，与导入登录时的 W3 用途不同。公司请求由 Windows CLI 直连 W3，不受部门模式的 20 次上限保护。按第 6 步使用本次打印的目录体验。

**切回私有**　先彻底退出 Ora，再在 A 按 Ctrl+C 等 STOPPED。执行第 4 步，看到 READY private 后在 PowerShell 执行第 6 步的私有启动命令。B 保持运行。

## 8　结束、保留和清理

1. 先正常退出 Ora，包括托盘，等待 PowerShell 返回。
2. WSL A 按 Ctrl+C，等 STOPPED。WSL B 按 Ctrl+C，等 Monitoring stopped。原生监控由 B 管理，无需运行旧 Docker 停止命令。
3. 默认保留本机测试目录、登录、HTTP 加密配置和缓存。WSL 数据在 ~/.local/share/ora-p45-models，Windows 数据在 %LOCALAPPDATA%\OraP45Models。系统浏览器和凭据管理器仍可能共享。
4. 需要移除本次演示 HTTP 缓存时，停掉 A，在 demo45v32 运行 `python3 -B play.py forget-http`。更换地址、IP 或 Key 时，重跑 setup-http。清除本地配置不会撤销服务端授权。按公司规定回收短期 Key，使用官方 CLI 注销测试账号。不要删除原 P3 配置。

## 9　日常启动速查

已完成上述首次配置时使用。除确认允许 W3 消费外，无需重新输入有效的模型配置。

**WSL A**　进目录、定义 KEY，下面示例启动私有模式。若要公司模式，把最后一行换成 `python3 -Bu play.py p3-company "$KEY"`。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/demo45v32
KEY=/mnt/c/Users/你的Windows用户名/pa45-30.key
python3 -Bu play.py private-http "$KEY"
```

**WSL B**　等 A 显示 READY，只启动一次。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit/demo45v32
bash monitor-native.sh
```

**PowerShell**　对应私有模式。若要公司模式，把最后一行换成 `node .\start.mjs company "$ora" "$key"`。

```powershell
Set-Location -LiteralPath 'C:\Users\你的Windows用户名\Desktop\ora-space\ora-p3-testkit\demo45v32'
$ora = 'D:\Users\你的Windows用户名\AppData\Local\ora\ora-desktop.exe'
$key = 'C:\Users\你的Windows用户名\pa45-30.key'
node .\start.mjs private "$ora" "$key"
```

## 10　排障和反馈

| 现象 | 处理 |
|---|---|
| 找不到 monitor-native.sh 或提示需要 Docker | 执行 2B，使用 bash monitor-native.sh |
| P3 allowReal is not true | 核对根目录 config.json 和真实调用授权，不能用字符串代替布尔值 |
| 缺少包密钥或解密失败 | 核对 pa45-30.key 和压缩包校验值，两端应指向同一个文件 |
| Windows DPAPI unavailable | 检查 WSL 能否调用 Windows PowerShell，确认 Windows 用户与首次配置一致 |
| HTTP destination changed 或多个 IPv4 | 向部门确认唯一、已批准的目标，再执行 setup-http |
| 401、403、429 或连接超时 | 核对测试授权、网络、真实模型名、请求次数与额度。避免连续重试 |
| ORA_PATH 或 CLOSE_ORA | 确认 D 盘 exe 路径，退出残留 Ora 窗口及托盘 |
| WSL_BRIDGE、MODE_MISMATCH | A 已显示对应 READY，两端模式相同，检查包密钥路径 |
| HTTPS_POLICY 或 DENO_TLS | 检查 localhost 转发、代理排除和本机证书。不要关闭 TLS 校验 |
| P3_LOGIN、NO_TEST_LOGIN、RUN_LOGIN_FIRST | 在测试目录执行 node .\start.mjs login，使用专用测试身份 |
| 端口冲突或监控已运行 | 先看是否存在 B，能打开看板时不需要再开一个。日志在 ~/.local/share/ora-p45-models/native/logs/ |
| Grafana 无数据 | 打开 Targets 查看两个目标，运行 python3 -B play.py status 对照。公司用量还受异步上报影响 |
| 新会话报错但已有会话可用 | 先复用已有会话，避免反复新建。不需要删除会话来继续演示 |

**本次体验不要求回传文件。** 如需排障，只提供模式、失败步骤、脱敏错误码、是否收到回复及面板是否变化。请勿发送 config.json、settings.json、.credentials.json、密钥、真实内网地址或完整日志。验证范围为本地模拟上游、合成用量、实际网关和原生监控；公司真实网络、账号授权和推理效果以本机体验为准。
