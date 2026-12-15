# Ora P3 联调台

在 Windows 上观察真实 CodeAgent ACP，在 WSL 里验证部门网关与 PostgreSQL。控制台内嵌在程序中，无需安装浏览器扩展或使用外部 Agent。向外反馈时只复制经批准的诊断文本。仓库未包含任何公司模型凭据、公司程序或网关源码。

## 首次启动

在获准访问此私有仓库的 Windows x64 电脑上打开 PowerShell。

```powershell
git clone https://github.com/ondesavoir/ora-p3-testkit.git
cd ora-p3-testkit
.\ora-p3.exe --self-test
.\start.cmd
```

仓库内含未签名的 Windows x64 可执行文件，按公司软件政策使用。可运行 `Get-FileHash .\ora-p3.exe` 与 [SHA256SUMS](SHA256SUMS) 核对，或用 `.\start.ps1` 自动比对后启动。若要求内部构建，见下文。无需管理员权限。程序只监听随机的 127.0.0.1 端口。若浏览器没有自动打开，在本机打开终端中打印的完整地址，不要分享该地址。关闭终端或按 Ctrl+C 结束控制台。单独启动的 WSL 栈需另行停止。

**第一步看 SELF。** 默认运行三轮，期望出现 `PASS CUMULATIVE_SAMPLE`，三个累计值为 17、34、51。这只证明工具自己的模拟闭环可用。建议随后按下列顺序执行，避免把环境缺失误当作产品问题。

| 分组 | 前提 | 如何判断 |
|---|---|---|
| 工具自测 | 只需 Windows x64 | SELF 通过即可继续。CLI、Desktop 和 WSL 分开检查 |
| 轻量诊断 | 本机已安装真实 CodeAgent | 先点 INIT，再点 MOCK。两项通过后测多轮、项目配置与仅用户配置 |
| 故障注入 | MOCK 已通过 | 逐项检查 401、403、502、首输出挂起、流中停顿、连接拒绝。每次独立启动 CLI |
| 真机与用量 | 有获准的测试身份和配置 | 建会话、多轮、私有→公司→私有切换、单次 HTTP 用量检查 |
| 完整链路 | WSL 测试栈或已部署的获准测试环境 | 分别核对策略、管理口、模型请求、账本和重复写入 |
| Desktop 人工验收 | 实际 Desktop 和插件 | 在真实 UI 操作后点选通过、失败、跳过。人工结果会标 MANUAL |

“运行本组”不自动启动、停止 WSL 或写入模拟账单。重跑本组失败项只执行 FAIL。再次执行同一用例可查看前后状态和耗时。刷新网页将清空结果，先在内网保存需要的文本。

## 真实 CLI 配置

如果命令在 PATH 中，先直接运行轻量诊断。找不到程序或要改参数时：

```powershell
Copy-Item config.example.json config.json
notepad config.json
```

修改后重启。已有 config.json 时不要重复复制。该文件已被 Git 忽略。路径可写成 `C:/Tools/codeagent.cmd`。可先用 `Get-Command codeagent -All` 核对启动文件。支持原生 exe 和 Windows bat/cmd 包装器。不要在配置文件中放密钥。

| 字段 | 作用 |
|---|---|
| cli / desktop | CLI 路径或命令名；Desktop 路径留空时查本机常用安装目录 |
| cliArgs | 默认仅 acp，按实测版本调整，第一项必须为 acp。USERONLY 会追加 --setting-sources user |
| rounds | 2–10 轮，默认 3 |
| timeoutSec / cancelSec | 整条用例超时 5–300 秒；故障用例在发送 prompt 后多少秒主动发 cancel。默认 45 / 5，后者必须更小 |
| allowReal | 默认 false。只有批准进行真实联调后才开启 |
| realConfigDir | 公司内网专用的、已登录的 CodeAgent 测试配置目录绝对路径，CLI 可能在其中续期或写入状态 |
| privateModel / companyModel | CLI 实际返回的完整模型 ID，分别带 config/ 和 w3/ 前缀 |
| gateway / management | 不带 /v1 的入口及回环管理地址。远端入口必须使用 HTTPS；默认指向内置 WSL 实验环境 |
| wslDistro | 留空用默认发行版，可填 Ubuntu |
| wslStart / wslLedger / wslStop | 默认 bundled。也可分别指定经检查的 WSL 脚本绝对路径或留空跳过 |

若企业版本要求应用握手参数，程序读取当前进程的 `ORA_CODEAGENT_APP_ID` 和 `ORA_CODEAGENT_APP_API_KEY`，按 CLI 约定附加 --appId 和 --apiKey。仅按内网批准方式注入。此方式会让参数出现在子进程命令行，若企业禁止，改用企业提供的已授权启动程序。不要将它们贴到报告或提交到仓库。批处理包装器遇到特殊字符会拒绝启动，优先指定原生可执行文件。

轻量模式在临时目录生成模拟配置，用 CODEAGENT3_CONFIG_DIR 指定，并将 HOME 和 USERPROFILE 指向临时根目录。工具会尝试确认本机测试模型，必要时在临时会话显式选择 config/p3-local。没有确认成功时不会发送测试 prompt。工具不授予 ACP 工具执行权限。真实 CLI 是独立程序，临时目录不提供操作系统沙箱，CLI 可能自行访问公司登录或更新服务。请使用获准的测试环境。若真实 CLI 模拟模式要求登录，请记录 INIT/SESSION 的结果，在公司内查明支持的登录方式，不要把真实凭据复制到工具目录。

## 真实调用和计数

1. 在专用测试配置完成公司登录，填 realConfigDir、privateModel 和 companyModel，开启 allowReal 并重启。真实用例有二次确认，可能产生费用。固定提示只要求回复 OK，不发送项目内容。
2. AUTH 只验证会话能否创建。用 LIVE 获取各轮计数，再用 SWITCH 检查跨模型变化。工具要求模型切换返回可确认的当前模型，否则停止。模拟用量每轮 12 输入、5 输出。真实用量不能直接套用这一数值。
3. USAGE / CHAT 使用 `gateway` 和单独的 `P3_MODEL_KEY` 环境变量发一条 Chat Completions 流式请求，模型取 privateModel 去掉 config/ 前缀。只有在获准的 HTTPS 入口或受控本机测试代理上启用。内置实验端口使用 ROUNDTRIP，不需要真实 Key。GATE 不调用模型；若启用真实模式且 HTTPS 策略接口需要 Bearer 认证，可在本地提供 `P3_INGRESS_TOKEN`。工具不代替公司 SSO，不关闭 TLS 校验，不自动跟随跳转。
4. USAGE 只显示计数，不推测 completion 是否含 reasoning、prompt 是否含缓存。结合获准的内网原始口径核实后再确定计费规则。L2 的 t1、t2 等优先使用显式总数；缺失时用输入、输出、读写缓存求和，不额外叠加 reasoning。COUNTER_DECREASE 只表示出现回落。无 usage 不会当零值处理。

## WSL 完整模式

详见 [WSL 部署与对账](wsl/README.md)。没有 WSL 也能执行轻量诊断。若控制台的 WSL 子进程返回 WSL_FAILED，而普通终端可运行 WSL，直接用仓库自带的 `lab.cmd`。此方式使用默认发行版。无需改变系统安全策略。

## 人工收尾与文本反馈

- 在获准的空白工程中用真实 Desktop 和对应渠道的 CodeAgent 插件。先检查托管模型唯一性，再测试项目配置覆盖、模型命令、凭据续期及工具调用后的取消。不要在真实工作项目注入故障。
- 直接 ACP 测试不经过 Desktop 插件。故障组由工具在规定时间主动取消，单独记录从 cancel 到 ACK 的耗时。它不能作为插件自动止损或安全重放的验收证明。
- 在右侧选择 L1 汇总、L2 单项或 L3 全量数字，审核预览后勾选并复制。优先只发送 L1，再按需补允许披露的 L2。报告只允许固定用例 ID、状态码、整数计数及耗时。没有自动上传、原始对话或文件导出。应用不负责决定公司哪些信息允许外传。不要发送控制台地址、屏幕截图、原始报错、公司域名、密钥或登录信息。
- 建议附上一行人工说明，例如“轻量诊断，真实 CLI，使用本机模拟模型；请按用例编号判断下一步”。不要把真实身份或内网项目名写进说明。

### 常见结果

| 状态码 | 在内网检查 |
|---|---|
| CLI_NOT_FOUND / SPAWN / WRAPPER_ARGS | 确认路径、启动方式、包装器参数和企业应用许可 |
| INIT_CLI_EXIT / INIT_RPC_ERROR | 核对 CLI 的 acp 入口、版本和应用握手要求 |
| LOCAL_NOT_LISTED / LOCAL_UNVERIFIED / NO_LOCAL_REQUEST | 检查模型 ID、配置来源和 CLI 对本机 OpenAI 兼容服务的支持 |
| EARLY_OR_ERROR | 错误提前返回，未能确认取消路径。分别核对请求次数、耗时和 CLI 日志 |
| CANCEL_UNCONFIRMED | 未收到 cancelled 结果。检查 CLI 内部重试是否仍在运行 |
| WSL_FAILED | 运行 wsl --list --verbose，再用 lab.cmd；查看内网专用实验目录的 lab.log |
| RECONCILE | 核对测试范围、拨测剔除、缺失用量、队列补发。不能重复计算私有来源 |

## 更新与构建

关闭旧程序后执行 `git pull --ff-only`。仅当检查过本地脚本和变更后再执行。程序只用 Go 标准库，不需要 Node、第三方大模型或在线生成服务。Windows x64 构建步骤：

```powershell
go test ./...
go vet ./...
go build -trimpath -buildvcs=false -ldflags="-s -w" -o ora-p3.exe .
.\ora-p3.exe --self-test
```

本地重编译会改变哈希，直接运行自行构建的 exe。此仓库的 Git 版本可用于定位测试工具版本。公司真实 CLI、W3、SSO、Desktop 正式包及真实计费结果仍需在公司环境验证。

## v1.0.1 模型诊断

首次复测请在“轻量诊断”点“运行本组”，然后选“L3 · 仅当前组”。全量报告保留本页所有已经运行的用例。每个编号只保留最近一次结果。两项配置观察用例只读建会话时的模型选择，不主动切换，避免影响观测。

- init_ms 和 new_ms 分开显示初始化与建会话耗时。option_count、model_options、catalog 分别为配置项数、模型选择器数和候选 ID 数。via_option、via_models 和 update 表示在响应或对应会话的通知里观察到了哪些字段。
- bare 表示收到短名称，resolved 表示可唯一还原。local、project、other_config、company、other、missing 仅表示分类，不会输出原始名称。local_listed 表示存在本机候选。
- select=1 表示向临时会话发起本机模型选择，after_ 表示选择后的回报。LOCAL_SELECT_UNCONFIRMED 表示选择响应仍未确认模型。MODEL_CONFLICT 或 MODEL_AMBIGUOUS 表示不同来源冲突或多个候选同名，此时不向模型发起提示。
- requests 为本机模拟服务观测到的请求数。对照 PROJECT 和 USERONLY 的分类可以判断项目设置是否影响本轮选择。不能由 UNCONFIRMED_MODEL 直接判定配置覆盖或用量错误。
