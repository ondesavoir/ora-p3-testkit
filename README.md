# Ora P3 联调台

在 Windows 上观察真实 CodeAgent ACP，在 WSL 里验证部门网关与 PostgreSQL。控制台内嵌在程序中，无需安装浏览器扩展或使用外部 Agent。向外反馈时只复制经批准的诊断文本。仓库未包含任何公司模型凭据、公司程序或网关源码。

## v1.0.19 真实上游缓存专项

在 Windows 仓库目录运行 `git pull --ff-only`。沿用已完成 setup 的默认 WSL。先执行 `.\lab.cmd cache-check`，该命令仅使用合成响应，不消耗真实额度。模拟第二次命中 4096，预期净输入 54、总输入 4150，CACHE_END reason=HIT calls=2。

真实测试使用 `.\lab.cmd cache`（HTTPS）或 `.\lab.cmd cache-http`（显式选择明文 HTTP）。对应 WSL 命令为 `python3 -B wsl/live.py --cache` 或 `python3 -B wsl/live.py --cache-http`。目标和认证要求沿用下方 v1.0.18，HTTP 仅限已批准的网络和短期测试 Key。不会自动从 config.json 或个人配置读取凭据。真实测试会消耗额度。

每次只选一个档位，回车取消。每次运行预算独立，重复启动会重新计数并生成新的测试前缀。建议先选 1，未命中后先分析报告，避免逐档重复消耗。

| 选择 | 同一轮实验内的发送顺序 | 最多请求 | 预估预算 Token |
| --- | --- | ---: | ---: |
| 1 | 约 4K 输入，5 秒后原样重复 | 2 | 9500 |
| 2 | 包含 1，第二次完成后再等 30 秒，仅改变结尾 | 3 | 14000 |
| 3 | 包含 2，追加约 8K 的另一前缀，5 秒后原样重复 | 5 | 32000 |

每次请求指定 max_tokens=64。按历史样本估算输入长度，后续结合已返回用量并预留余量，预计超预算不再发送。请求数受硬限制；输入实际分词、服务端隐藏提示、输出限额执行和供应商计价可能不同，预算不是硬扣费上限。需要硬限额请在上游配置。发生异常不自动重试。

CACHE_END 中 calls 为尝试次数，known 为收到有效总量的次数，accounted 为已知请求的保守累计，不能代表实际费用。HIT 表示发现非零读取且账本算术匹配。NO_HIT_REPORTED 只表示样本未报告命中。BUDGET、INCOMPLETE、NO_CACHE_FIELDS、CHECK_MAPPING、CHECK_EXTRA_CACHE、ERROR 均会提前停止。NUMERIC 展示经过字段名筛选的 usage 数值，排除文本、原始响应及敏感字段。只复制 ORA-P3 到 END。缓存命中对账仍需结合内部供应商口径。

## v1.0.18 可选的 HTTP 测试入口

默认命令 live 仍要求 HTTPS。仅在部门明确允许明文 HTTP、确认 WSL 实际路由至正确的部门服务、并有短期测试 Key 时使用 `.\lab.cmd live-http`。HTTP 不加密请求、回复或 Bearer 凭据，也无法验证对端身份。不要使用日常账号密钥。WSL 的等效命令为 `python3 -B wsl/live.py --http`。

按提示输入 `http://IPv4:端口/v1` 或完整的 `/v1/chat/completions` 地址。核对工具显示的完整目标，输入 HTTP 确认，再输入 API 模型 ID、请求次数和不带 Bearer 前缀的临时 Key。不会从个人配置自动读取地址或密钥。此入口不跟随重定向、不使用系统代理。不要将地址或密钥提交至仓库。只回传 ORA-P3 到 END 的结果。其他步骤与下方 v1.0.17 用量核对相同。

## v1.0.17 部门用量核对与 Desktop 托管验收

两个入口独立执行，仍使用此前完成 setup 的默认 WSL 实验环境和 0.7.2-p3.2 插件包。关闭旧版联调台，执行 `git pull --ff-only` 和 `.\ora-p3.exe --version`。无需重跑 p3、取消传播或故障注入。请在获准的单用户测试环境中使用。

### 核对真实上游与网关用量

1. 先在 Windows 仓库目录执行 `.\lab.cmd live-check`。全程本机合成数据。预期 RAW 为 12 输入、5 输出，含缓存读取 4、推理 2。LEDGER 净输入 8、净输出 3、总量 17，missing=0。
2. 仅在已有获准的部门测试接口和测试额度时运行 `.\lab.cmd live`。若 Windows 终端不支持交互，在 WSL 仓库目录执行 `python3 -B wsl/live.py`。WSL 必须能直接访问部门服务，并信任其 HTTPS 证书链。此版本不通过系统代理，不支持跳转、客户端证书或非 Bearer 鉴权。不关闭证书验证。
3. 在本机输入完整的 OpenAI 兼容 HTTPS chat/completions 接口地址和部门 API 实际 model ID。不要猜测 CLI 选择器别名对应的 API 名称。确认目标后选择 1（单次短算术请求）或 2（重复两次相同的合成长前缀请求，以观察缓存）。随后在隐藏提示中输入测试 Key 本身，无 Bearer 前缀。每次请求 max_tokens 为 128，可能产生真实费用。输入回车取消选择。不要把地址、凭据、原始内容或配置粘贴到外部。
4. 真实部门请求由前台 WSL 适配器发出。网关只传递一次性标记，适配器只发送固定的合成请求，不转发其他本机请求或监控拨测。测试 Key 不写入配置、日志或 Git。适配器将上游 SSE 缓冲后交由实际实验网关解析入账。此路径比较原始用量字段与数据库增量，不测流式时延、公司入口认证、CLI 请求体或实际扣费。监控仍走模拟服务。
5. 只复制 ORA-P3 到 END 的数字报告。-1 表示字段缺失或类型不符。ARITHMETIC_ONLY 仅说明本次字段相加与入账一致。如缓存、推理字段均未出现或为零，相关口径仍待确认。请在内网用供应商文档或用量账单核对 completion 是否含 reasoning、prompt 是否含 cached_read_tokens；只回传可公开的结论。若失败，反馈 LIVE FAIL 的类型、状态和调用次数，避免盲目重试。

### 真实 Desktop + 模拟私有上游

- 确认已解密的 p3.2 包位于仓库根目录，使用获准的 Windows 测试身份。先完全退出日常 Desktop（包括托盘）。启动器给子进程设置独立 HOME、USERPROFILE、用户数据、WebView 和测试策略地址，不改变系统设置；Windows 凭据管理器、注册表和单实例机制仍可能共享。若打开的是日常会话、要求使用真实账号或要求输入真实 Key，请停止测试，不要输入。不要在该实例中导入业务项目。
- 在 Windows 仓库目录执行 `.\lab.cmd desktop "C:\实际安装目录\Ora.exe"`，也可将实际可执行文件绝对路径写入 config.json 的 desktop 字段后执行 `.\lab.cmd desktop`。保留终端直到退出；以固定测试目录 %LOCALAPPDATA%\ora-p3-testkit\desktop-p32 保存会话。测试工作目录为其 workspace 子目录。
- 从本地安装仓库根目录中的 ora-space.codeagent-v0.7.2-p3.2.orax。若提示需要重启，彻底退出后重新执行上一条命令，安装阶段没有请求会显示 CHECK。只在这个测试实例操作。确认模型为托管模型，观察是否禁止手动切换。若出现日常私有模型或 W3 选择器且能切换，不要发送消息。记录现象后退出。
- 新建会话，依次发送三次“只回复 OK”，应各收到一次 OK。等 12 秒后彻底退出，回传控制台摘要。再次执行同一命令，确认会话历史和托管状态，发送一次“只回复 OK”，再退出。反馈 Desktop 版本、模型能否手动切换、回复数、重启恢复情况和两段 DESKTOP 摘要。模拟服务固定回复 OK，不能用来验证真实语义或上下文理解。
- 该测试使用固定实验身份和模拟私有上游，不能替代真实可信入口、员工身份、W3 续期和正式发布包验收。可独立于真实用量测试执行。异常退出后可用 `.\lab.cmd stop` 停止实验服务。

## v1.0.16 新版托管插件、取消传播与故障切换

用已完成 setup 的默认 WSL 实验环境。在 Windows 仓库目录执行 `git pull --ff-only`。本版的托管用例只接受 0.7.2-p3.2 主程序哈希。用之前的 WSL GPG 流程解密新的 .orax.gpg 到仓库根目录，口令单独传递。旧包可以保留。网页的普通模式仍读取 config.json 中的 pluginPath，如要测新版，请自行改成解密后的 p3.2 绝对路径。不要启动日常 Desktop 连接实验入口。实验使用虚构身份、临时配置和本地模型，不部署至生产。

```powershell
.\ora-p3.exe --version
.\lab.cmd p3
```

p3 依次运行以下命令。每项单独启动实验栈，任一失败会保留失败结果并尝试后续用例。也可用 `.\lab.cmd <名称>` 单独运行。请只回传各段 ORA-P3 到 END，勿传配置、密钥或解密包。

| 名称 | 验证内容 |
| --- | --- |
| managed | 真实插件 + 模拟 CLI。检测临时令牌、虚构 Key 无明文副本、直接用上游测试 Key 请求本机代理返回 401、合法请求在实验入口恢复为托管测试 Key |
| trace | 同一 Windows Deno 客户端直连 WSL 和经过真实插件代理各一次。请求发送约 2.5 秒后取消，观察 5 秒时 WSL 入口的断开状态。入口模拟等待发生在网关前。closed=0 且 open_at_5s=1 时，连接未及时关闭，实验会继续转发产生合成用量。不能据此推断真实扣费 |
| fault | WSL 入口模拟允许降级的策略并注入 504，验证真实插件切换一次且无工具时只重放一次 |
| no-replay | 同上，但先发送模拟 tool_call 事件，验证切换后不重放原提示，无实际文件操作 |
| refuse | 模拟禁止降级，验证 504 后取消一次，未切换也未重放 |
| real | 真实 CLI + 新插件三轮私有模型回复与对账，旧版的 Provider 兼容条件保留 |
| fault-cli | 对真实 CLI 的第一个带工具定义的请求注入一次 504。策略禁止切换，检查插件取消、保持私有模型、立即重新发起推理和用量。记录额外请求，不触发真实 W3 |
| cancel | 真实 CLI 取消后立即重发并观察 10、30 秒残留 |

前五项由工具模拟 ACP 子进程。授权故障测试中的公司回复与 11 Token 也是合成样例，策略改写只存在于专用模拟入口用例。后三项沿用 allowReal、cli、deno 配置及 v1.0.11 的网络限制。若 CLI 要求登录，请中止，不输入个人凭据。测试工具不会改写产品安装或系统设置。真实 W3 的凭据续期、真实私有模型用量、正式可信身份、Desktop 托管故障恢复需另验。

## v1.0.15 项目配置与取消恢复

沿用此前的测试插件、config.json、默认 WSL 实验网关。关闭旧版工具，在 Windows 仓库目录执行 `git pull --ff-only` 和 `.\ora-p3.exe --version`。无需重新 setup，不修改个人配置，不启动 Desktop。真实 Windows CLI、真实插件、本机网关、模拟私有模型和虚构凭据，网络限制见 v1.0.11。请勿输入真实凭据。

在 PowerShell 中逐项执行，各命令自动启停服务。某项失败仍可继续下一项。请保留每段 ORA-P3 到 END 的汇总。

```powershell
.\lab.cmd project
.\lab.cmd cancel
.\lab.cmd cancel3
```

- project 串行运行四个独立临时项目。也可单独执行 `project-model`、`project-url`、`project-key`、`project-all`，分别设置项目模型及 mainModel、项目地址、项目虚构 Key 或这三类配置的组合。每组同时观察带工具定义和不带工具定义的请求，后者只作为候选辅助请求。未观察到时记录 CHECK。
- 初始模型可短暂出现 project。以最终托管模型、PROJECT_ENDPOINT 的实际生成请求数、INGRESS 观察到的凭据类别与网关用量共同判断。discovery 单列模型列表访问。项目模拟服务收到生成请求、WSL 入口收到项目 Key 或项目模型均判失败。other_key 表示未识别，不能确认 Key 隔离。只计数，不保存认证头。入口统计位于插件代理之后，不能反推 CLI 发往代理前的所有内部状态。
- 项目首轮及取消确认后单独兼容 provider 缺失。要求插件启动时检查通过、切模锁已验证、当前 CLI 与配置中的两个模型标识均为托管私有模型，代理地址及虚构 Key 不变。此例外不接受显式 null、空字符串或任意其他值。严格模式仍可单独运行。
- cancel 取消一次随即恢复，cancel3 同会话连续三次取消再恢复。模拟入口对带有各轮测试标记的带工具请求延迟 5 秒，2.5 秒后宿主发送取消。ack_ms 是发送取消至得到确认的耗时，gap_ms 是确认至下次请求的间隔。记录最后一次取消确认后约 10 秒、30 秒的入口与迟到消息。每组通常需要 40 秒以上。
- closed 表示延迟期结束时入口已观察到断开。stale / open_at_5s 表示当时仍未观察到断开，实验会继续转发到模拟上游，可能额外产生合成用量。late_updates 表示恢复轮结束后收到的文本或工具调用更新。pending=0 仅说明采样时入口无在途请求。若未命中延迟、出现重试或延迟期后仍连接，需结合 CHECK 复核。CANCEL_LEDGER 对照取消缺失记录和恢复轮用量，缺失条数偏离预期需结合 CLI 实际 usage 判断。实验不证明正式计费或真实 Desktop 的取消行为。

## v1.0.14 Provider 兼容与崩溃补报

沿用 v1.0.13 的 Windows 配置、WSL 网关和 0.7.2-p3.1 包。退出旧联调台，进入仓库执行 `git pull --ff-only` 和 `.\ora-p3.exe --version`。无需重新部署、设置策略地址、替换插件或登录。默认 WSL 发行版需与部署时一致。逐条运行，每次使用新的临时目录。

```powershell
.\lab.cmd real
.\lab.cmd replay
.\lab.cmd strict
```

- real 连续三轮。首次启动和首轮发出前保持严格检查。只在上一轮回复符合预期、ACP 增量为 17 且本机实验网关用量至少增加 17 后启用有限兼容。Provider 字段缺失、null、空白、config 的大小写或空格变体、openai 可参与兼容。要求 CLI 当前模型、配置的 model 和 enterprise.mainModel 均为托管私有模型，虚构 Key 与固定回环代理地址不变。未知值、非字符串非空值和公司模型仍拦截。只观察配置，不改写 CLI 的 Provider。判断是否放行以 CONFIG before、BLOCK 和 ROUTE 为准。首轮 CONFIG after 发生在账本核对之前。
- replay 在一轮成功且有一条未发送的用量记录落盘后，强制终止本次实验启动的插件和 CLI。用同一个临时数据目录重启插件，重新建立 CLI 握手，不发起新推理。等待约 12 秒后正常停止。比较崩溃前后本地队列、用量上报幂等键的摘要、网关回执与账本。摘要只在本机比较。same_record=true、remaining=0、accepted=1、duplicate=0、plugin=17 且网关私有用量不再增加才符合预期。phase=running 表示运行期间已补报，phase=shutdown 表示停止时才确认。NO_PENDING_WINDOW 表示已提前上报或没有捕获落盘窗口，本轮不能证明恢复能力。此测试不覆盖整机断电或真实 Desktop 重启。
- strict 为严格对照，保留 Provider 必须等于 config 的要求。若发生改写，预期出现 PROVIDER_CHANGED 和 CLI_INCOMPLETE。预检拦截后会尝试正常停止插件。其他命令不受该次失败影响。
- route 可选，首轮等待约 12 秒再发送第二轮。project、cancel 沿用此前的独立测试。兼容逻辑不修改产品或正式路由策略。使用合成上游，辅助请求也会计入网关。若三轮 ACP 和插件为 51、网关为 68，请保留 LEDGER CHECK 和 HTTP 分类结果，不据此推断正式扣费。
- 只需回传各段 ORA-P3 到 END。沿用下文的临时身份与网络限制。若 CLI 意外要求登录，请停止，不输入真实凭据。

## v1.0.13 托管路由与用量诊断

沿用下方 v1.0.11 的环境及已解密插件包，先在 Windows 仓库目录执行 `git pull --ff-only`。短时间内连续启动时 Windows 可能暂时无法连接 WSL，自动重试成功即可继续。逐条运行，每条独立启停本机网关。

| 命令 | 观察目标 |
| --- | --- |
| `.\lab.cmd real-one` | 一轮后立即正常退出，比较 before_stop 与 after_stop |
| `.\lab.cmd usage` | 一轮后保持运行约 12 秒，比较 turn1、wait2、wait12，覆盖当前插件默认 10 秒定时上报 |
| `.\lab.cmd real` | 三轮连续请求，复现快速重发 |
| `.\lab.cmd route` | 首轮后等待约 12 秒再发第二轮，比较延迟与快速重发的 BLOCK 和账本 |

若 real 在第二轮被拦截，仍请独立运行 route。CONFIG 的 changed 仅表示托管配置文件字节有变化。guard 和 BLOCK reason 给出具体检查结果。MODEL 只报告模型类别，managed_short 和 managed_full 是允许的两种标识。配置中 key、地址、完整模型名和日志原文不会输出。缺少用量、缺少前值或计数回退时 delta 为 NA。

SAMPLE 为采样时的账本增量与队列行数。queue 和 dead 含事件及用量记录，不能视为 Token 数。posts 是实验入口收到的用量上报次数，http 是最后一次网关响应码（0 表示尚未观察到响应），accepted 和 duplicate 来自上报回执。stop_ack 指插件成功回复停止请求。被拦截后宿主可能已终止，此时以 after_stop 和最终 DELTA 为准。CLI_INCOMPLETE 表示缺少完整轮次，避免把未执行轮次算成丢失用量。仅复制四段 ORA-P3 到 END，无需提供配置或队列文件。

## v1.0.12 策略预检

在 Windows 仓库目录运行 `.\lab.cmd policy`，自动启动实验、对照 WSL 与 Windows 侧策略并停止。无需 CLI、插件或 config.json。Windows 对连接失败和暂时不可用的网关最多等待 15 秒，拒绝跳转、错误策略及缺失字段。若 WSL_POLICY 和 WIN_POLICY 均通过，再运行 `.\lab.cmd real`。真实 CLI 启动前也执行相同的 Windows 检查。

## v1.0.11 真实 CLI 接本机模拟私有模型

已完成 v1.0.10 的 setup 和 verify 时，无需重建网关。先退出旧联调台，在 Windows 仓库目录执行 `git pull --ff-only`。使用默认 WSL 发行版。保留原先的 config.json，确认 allowReal 为 true、cli 指向获准的 Windows CodeAgent、deno 指向 Deno 2。根目录优先使用已解密的 ora-space.codeagent-v0.7.2-p3.1.orax，否则读取 pluginPath。只支持此前验证的主程序哈希。

在 PowerShell 中逐项运行。先确认 real 能启动并得到三次正确回复，再跑后两项。每项自行启停网关，禁止并行，异常中断可运行 `.\lab.cmd stop`。

```powershell
.\lab.cmd real
.\lab.cmd project
.\lab.cmd cancel
```

- real 由轻量宿主启动真实插件和 CLI，在同一会话验证两种切模请求被拒、三轮固定 OK 回复和累计用量。每次模拟响应 17 Token，主请求的 ACP 参考值为 17、34、51。额外辅助请求可造成网关与插件账本差值。只核对合成用量。
- project 在临时项目放入 .cac/settings.json，指向第二个本机模拟服务。project_seen 表示曾观察到项目模型，project_hits 表示该服务收到生成请求。blocked=true 表示测试宿主拒绝了未确认的路由，不能据此判定插件独立通过。实验结束删除临时目录。
- cancel 在 WSL 入口将第一个带工具定义的请求延迟 5 秒，宿主发提示后 2.5 秒发送取消，收到取消确认后立即重发。如果 delayed=0，该次未覆盖预设延迟。closed 表示等待期间观察到连接关闭，pending 为采样时入口未完成数。以上指标不能证明 CLI 内部资源全部释放。原插件包未包含 #1980 修复。
- acp=-1 表示没有可读取的总量。HTTP tools/plain 仅按请求是否带工具定义分类。gap 为私有网关减插件私有用量。gateway_missing 和 plugin_missing 分开报告。取消轮无用量时可能出现 CHECK。请复制每段 ORA-P3 到 END 的文本，保留 CHECK 和 FAIL。
- 实验仅用临时用户目录、虚构企业 Key、本机策略和模拟私有上游。无需修改 Desktop、个人配置或设置策略变量。不会主动发起 W3 推理。CLI 仅接收筛选后的环境，本机以外代理指向不可用端口。外部程序可能忽略代理，未实施操作系统级断网。只在获准的测试环境使用。若出现登录提示请停止，不要输入真实凭据。故障切换到真实公司模型、长时间残留和真实费用需另验。

## v1.0.10 独立网关与托管插件

先阅读 [WSL 实验步骤](wsl/README.md)。依次运行 `.\lab.cmd setup`、`.\lab.cmd verify`、`.\lab.cmd managed`。这三步不使用 config.json，不启动 Desktop 或真实 CLI。模拟身份和上游仅用于隔离测试。

## 首次启动

在获准使用此工具的 Windows x64 电脑上打开 PowerShell。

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
- 在右侧选择 L1 汇总、L2 单项或 L3 全量数字，审核预览后勾选并复制。优先只发送 L1，再按需补允许披露的 L2。L1–L3 只包括固定用例 ID、状态码、整数计数及耗时。v1.0.9 另有独立的本机原始日志，详见末节。应用不负责决定公司哪些信息允许外传。不要发送控制台地址、屏幕截图、原始报错、公司域名、密钥或登录信息。
- 建议附上一行人工说明，例如“轻量诊断，真实 CLI，使用本机模拟模型；请按用例编号判断下一步”。不要把真实身份或内网项目名写进说明。

### 常见结果

| 状态码 | 在内网检查 |
|---|---|
| CLI_NOT_FOUND / SPAWN / WRAPPER_ARGS | 确认路径、启动方式、包装器参数和企业应用许可 |
| INIT_CLI_EXIT / INIT_RPC_ERROR | 核对 CLI 的 acp 入口、版本和应用握手要求 |
| LOCAL_NOT_LISTED / LOCAL_UNVERIFIED / NO_LOCAL_REQUEST | 检查模型 ID、配置来源和 CLI 对本机 OpenAI 兼容服务的支持 |
| EARLY_RESULT / EARLY_RPC_ERROR | 在取消前返回，未能确认取消路径。分别核对请求次数、耗时和 CLI 日志 |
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

## v1.0.2 请求时间线与取消后复测

更新前先关闭旧程序。在仓库中执行 `git pull --ff-only`，再运行 `.\start.cmd`。旧配置不必替换。建议先执行轻量诊断，再执行故障注入。分别选择 **L3 · 仅当前组**，检查预览后按公司规定复制。无需开启真实服务。

### 请求发生在哪个阶段

点击“查看”可见本机模拟端的 HTTP 时间线。L1 不含时间线，L2、L3 最多展示每项前 32 个请求，超出数量在 trace_omitted 中。仅统计本机模拟服务接到的 Chat Completions POST，未覆盖 CLI 的所有网络活动。请求体仅用于内存中统计结构，不记录原始提示、回复、请求头、用户、模型名或会话 ID。

```text
#2 T1 25..42ms n2 sample m3 u1 tools0 s1 http200
```

- #2 表示按到达顺序排列的第二条请求。T1 表示到达时测试宿主正在进行第一轮；T0 表示首次提示前，故障用例中的 T2 表示进入恢复阶段。该标记不证明 CLI 内部的请求归属。
- 起止时间以首次提示为零点；若启动期间已有请求，则从首条请求计时。open 表示采集截止时处理尚未结束。n2 表示同时有两个 HTTP 处理器在途，peak 是整个用例的峰值。毫秒取整导致的相同时间不能单独证明并发。
- sample / resume 表示最后一条用户消息包含工具固定测试提示或恢复标记。other 未命中，unknown 缺少可识别消息。m、u 和 tools 分别统计消息、用户消息、工具定义数。工具实际调用另看主行 tools。s1 为流式，s0 非流式，s-1 未声明。http0 表示未发响应头。IDLE 会先发 200 再停顿。
- 结构特征只能辅助归因。不要仅凭请求数推断重试、标题生成或实际扣费。

### 401、403 与取消

- EARLY_RESULT 是在发出取消前收到 ACP 结果，EARLY_RPC_ERROR 是提前收到 JSON-RPC 错误。它们保持 CHECK。stop_ 开头的字段仅报告已知结束类别。usage_missing、usage_unknown、usage_zero、usage_nonzero 分别表示无用量对象、无可解析计数、全零和非零。
- cancel_ms 是发送取消的相对时刻。cancel_ack_ms 从实际发出取消计到收到原轮次 cancelled 结果。active_cancel、active_ack、active_end 分别为发送时、确认时、观察结束时仍在途的 HTTP 请求数。new_after_cancel 和 new_after_ack 均统计到观察结束，前者包括后者。late_updates 是观察期间同一会话的迟到更新数。
- 收到取消确认后默认观察 2000 ms。可在 config.json 设置 observeMS（200–15000）。timeoutSec 包含 CLI 启动、初始化、原轮次、观察和恢复。测试宿主主动发取消，不能据此确认插件自动降级。
- 观察后在原会话发送一条固定恢复提示，仅带恢复标记的本机请求返回正常内容。resume_hits 为标记命中数，resume_chunks 为恢复期间新增的 ACP 消息块数。收到正常结束、观察到输出和恢复标记才记录 resume_ok=1。故障用例主行 requests 仍按第一轮结束时计数。未确认取消时不追加恢复轮。
- RESIDUAL_HTTP 表示取消后仍有新请求或观察结束仍有在途请求，即使恢复成功也保留 CHECK。REFUSE 先关闭监听，确认取消后尝试在同端口恢复，无法观测原始拒连次数，保留 CHECK。RESTORE_BIND_FAILED 表示端口不能重新绑定。若 CLI 改写或省略固定标记，恢复请求可能无法识别。

## v1.0.3 辅助计费与取消残留

关闭旧程序，执行 `git pull --ff-only` 和 `.\start.cmd`。选择“辅助计费与取消残留”并运行整组。沿用已有 config.json，默认三轮，预计需要 3 至 5 分钟。四项测试都使用 CLI 和本地模拟模型，无需启用 allowReal。按公司规定审核后，只复制允许分享的“L3 · 仅当前组”文本。

### Token 对照

BILL7 和 BILL13 分别启动新会话。模拟端给带工具定义的请求返回 17 Token，给无工具定义的候选辅助请求分别返回 7 和 13 Token。时间线 tok 表示模拟返回量。hint 的三位依次表示系统或开发者指令中命中标题、摘要、分类关键词，无命中时省略。只保留布尔值。关键词与工具定义数都不能单独证明请求用途。

逐轮比较 aux、main 与 ACP 的 t。若三轮中只有一次辅助请求和三次主请求，http_sum 应分别为 58 和 64。若两次 acp_sum 都为 51，gap 分别为 7 和 13，说明 ACP 上报值只匹配主请求。MAIN_ONLY 保留 CHECK，ALL 表示匹配全部请求。CUMULATIVE 表示累计，PER_TURN 表示逐轮。证据不足或不匹配时需查看时间线。此测试仅核对模拟用量与 ACP 上报，无法确认公司账单或实际扣费。

### 连续取消

TAIL_HANG 在响应头前挂起，TAIL_IDLE 在流式响应开始后停顿。默认同一会话连续取消三轮，每轮在取消确认后 2 秒采样。r1_open 为首轮采样时仍在途的 HTTP 处理器数，aux 和 main 按工具定义拆分，new 记录确认后观察期内新到达的请求。末轮额外在 10、30、60 秒采样。tailSec 默认 60，可设为 30 缩短观察。之后用同一会话验证恢复，默认 T4 为恢复阶段。

CROSS_ROUND_RESIDUAL 表示不同轮次到达的请求同时在途。RESIDUAL_HTTP 表示采样时仍有请求或确认后又收到请求。对照 at10_open、at30_open、at60_open 和时间线结束时刻判断何时清理。resume_ok=1 仅表示恢复成功。即使观察截止仍有请求，也无法据此认定永久泄漏。时间线最多保留 32 条，截断时不判通过。

## v1.0.4 辅助请求归因、十轮残留与最终回收

关闭旧程序，在仓库目录执行 `git pull --ff-only` 和 `.\start.cmd`。旧 config.json 可继续使用。无需启用 allowReal。三个组均由本机 CLI 连接本地模拟服务。依次选择各组，点击“运行本组”。每组完成后选“L3 · 仅当前组”，按公司规定审核后再分享获准的文本。无需上传日志、配置、截图或内网文件。

### 1. 辅助请求归因（约 1–2 分钟）

三个用例各使用独立会话，连续执行三轮。SPLIT_OK 全部正常，SPLIT_AUX 只挂起无工具定义请求，SPLIT_MAIN 只挂起带工具定义请求。未在 cancelSec 内完成的轮次会尝试取消。若主回复受阻则记录 MAIN_NOT_FINISHED 并提前结束。对比每轮的 aux_calls、main_calls、reply、cancelled 和 open。观察候选辅助请求正常完成后是否停止重复，以及候选辅助请求挂起是否影响主回复。

无工具定义请求成功时返回固定字符串 P3TitleCheck104，主请求返回 OK。title_hits 只统计本会话 ACP session_info_update 的 title 与标记完全相同的次数。不会导出标题文本。匹配说明至少有一条候选请求的结果用于标题。未匹配可能是 CLI 未上报、标题经过变换或超出观测期。每轮额外观察 1 秒。单靠 tools0 或 hint100 无法确认具体用途。

### 2. 十轮残留上限（约 3 分钟）

SCALE_HANG 和 SCALE_IDLE 分别模拟响应前挂起、流中停顿。每项固定同一会话取消 10 轮，默认每轮 5 秒后取消，确认后 2 秒采样，最后发送恢复提示。按数字顺序读取 r1_open 至 r10_open，并对照每轮 aux_calls 和 main_calls、rounds_done、peak、resume_ok。若仍逐轮增长，只能说明在十轮内未见上限。若出现平台期，结合新请求是否仍抵达、旧请求何时结束和恢复是否成功再判断。时间线按到达轮次标记，超过 32 条会提示截断。

### 3. 最终回收（约 11 分钟）

REAP_HANG 和 REAP_IDLE 各取消一次。默认观察 300 秒，使用原有 observeMS 首次采样，随后在 10、30、60、120、180、240、300 秒采样。可在 config.json 设置 `"reapSec": 180` 缩短至每项 3 分钟。观察期间不发送恢复提示。

- natural_open 为等待结束时的在途数。对照请求起止时间及 atN_open 可判断是否自行结束或有新请求补入。
- CLI 声明支持会话关闭才发送 session/close。close_supported=0 表示跳过。close_ok=1 表示收到了成功回复，closed_open 为随后等待 2 秒的结果。
- pre_exit_open 为关闭 CLI 标准输入之前的采样。exited_open 和 post_exit_open 分别为进程退出时和 1 秒后的采样。此时模拟服务仍运行。forced=1 表示等待 4 秒仍未退出，工具强制终止了本次启动的测试进程。请结合 exit_ok 判断。
- CHECK 可表示残留、证据不足或仅在关闭会话或退出后观察到清理。观察窗口有限，不能据此推断永久泄漏。HTTP 处理器结束也不能证明上游实际计费已停止。

## v1.0.5 W3 回复与用量

关闭旧程序，执行 `git pull --ff-only` 和 `.\start.cmd`。沿用已通过 AUTH 的配置。需要 allowReal 为 true、已登录的 realConfigDir 和完整 companyModel（w3/ 前缀）。两个切换用例还需要 privateModel（config/ 前缀）。建议 timeoutSec 设为 180，覆盖一个用例的完整三轮。无需 P3_MODEL_KEY、WSL 或本地网关。

在“W3 回复与用量”中逐项点击，避免重复收费。每项单独启动 CLI 和新会话，最多三轮，不受 rounds 影响。整组最多主动发送九轮，CLI 可能另发辅助请求。只使用获准的测试身份和额度。

1. W3_ONLY 连续三轮 W3。若出现 SWITCH_NOT_CONFIRMED 或 REPLY_UNVERIFIED，先保留该项结果，检查登录及模型可用性。
2. W3_FIRST 按 W3、私有、W3 顺序检查切回 W3 后的读数。
3. SWITCH_VERIFY 按私有、W3、私有顺序复测。重点对照第二轮的 r2_match、r2_end、r2_delta 和 input2、output2。

每轮都要求模型拼接两段随机字符串。工具只核对同一会话 agent_message_chunk 中的文本，忽略首尾空白。回复不匹配时提前结束，额外解释、格式变化或缺少文本都可能导致未匹配。未匹配不能直接证明模型不可用。模型冲突、切换无法确认或意外工具调用也会停止。逐轮回复和用量检查已内置在上述三项中，无需额外发送提示。

| 字段 | 含义 |
|---|---|
| rN_w3、rN_selected | 目标是否为 W3、ACP 是否已确认该选择。首轮及未切换时可沿用当前选择 |
| rN_match、rN_end | 随机答案是否精确匹配、是否正常 end_turn |
| verified、w3_verified | 通过回复与结束检查的总轮数及其中 W3 轮数 |
| rN_usage、rN_missing、rN_null、rN_empty、rN_invalid | result.usage 是对象、缺字段、显式 null、空对象或存在非法值 |
| tN、inputN、outputN、readN、writeN、reasonN | 仅记录识别到的非负整数。tN 只取显式总量，不用分量累加补齐 |
| rN_delta | 相邻显式总量之差，缺失则省略。跨模型或单轮计数时不能直接当作本轮消耗 |
| rN_updates、rN_context_used | 本轮收到的 usage_update 数和最后一次可读的 used，单独记录上下文使用情况 |

REPLY_VERIFIED 表示三轮回复验证完成且显式总量为正并逐轮增加。CHECK 时对照各轮数据。USAGE_INCOMPLETE 表示用量或总量不完整，ZERO_TOTAL 表示明确为零，TOTAL_UNCHANGED 表示相邻总量相同，COUNTER_DECREASE 表示读数下降。相同值也可能来自相同的单轮消耗。只有服务端路由记录和计量证据才能最终确认实际提供方与扣费。

选择“L3 · 仅当前组”，在公司规定范围内审核后仅分享获准的文本。报告不含随机题目、原始回复、模型 ID、会话 ID 或凭据。

## v1.0.6 W3 切换诊断

关闭旧联调台，执行 `git pull --ff-only` 和 `.\start.cmd`。沿用 v1.0.5 的真实配置。交互式 CodeAgent 与测试工具应使用相同 CLI、获准配置目录和账号。先在交互模式选好目标 W3，确认可用后退出交互进程，避免并发写配置。选择“W3 切换诊断”，点击“运行本组”。每项单独启动一个 CLI 进程，共用 realConfigDir。选择模型可能写入持久配置，测试后检查默认模型，必要时在交互模式重新选择。

| 顺序 | 测试 | 观察内容 |
|---|---|---|
| 1 | W3_CURRENT | 不切换。建会话后等待 1 秒，当前模型与 companyModel 匹配时发一轮随机拼接题。CURRENT_NOT_TARGET 表示未发提示 |
| 2 | W3_SELECT | 显式请求选择配置的 W3，即使已经选中。只核对响应及异步更新 |
| 3 | W3_FROM_PRIVATE | 先确认或选中 privateModel，再明确切回 W3。若失败可能停留在私有模型 |
| 4 | W3_REOPEN | 读取新的 CLI 进程和会话初始选择，不发切换命令。对照前一项判断选择是否延续 |

本组最多主动发送一轮，可能计费。CLI 仍可能自行发起后台请求。无需设置 P3_MODEL_KEY 或启动 WSL。旧“W3 回复与用量”组三项也会采集新版诊断字段，建议先看本组结果，避免重复消耗。

### 解读 L3 仅当前组

- new_ 代表刚建会话，private_ 代表准备私有模型，set_ 代表明确切换，r1_prompt_ 代表首轮回复过程。target 指该步骤的目标。initial_w3=1 表示启动后匹配目标 W3。listed=1 表示候选目录有完整目标 ID，0 表示非空目录无精确匹配，目录未知时省略。
- before、reply、after 分别记录操作前、直接响应及观察结束时的模型类别。other_w3 表示另一个 W3 标识。unknown 表示缺少可识别标识。conflict 或 ambiguous 提示模型状态来源有冲突或短名有歧义。after 可能沿用前值，单凭这一项不能证明切换成功。
- duringN 和 lateN 记录调用中和响应后同会话的模型更新，附相对毫秒数，每阶段至多列出 8 次。切换后观察 1.5 秒，回复后观察 600 毫秒。SET_NO_MODEL 表示没有取得明确的模型确认。SET_RPC_ERROR 请结合 rpc_params、rpc_unsupported 等判断。重启后匹配目标只能证明新会话选择一致。
- r1_match=1 表示当前会话随机答案匹配。r1_hint_ 后缀 auth、permission、quota、unavailable、network、other 分别提示认证、权限、额度或限流、模型不可用、网络或其他。关键词可能误判。MODEL_CHANGED 包括标识冲突和歧义，结合时间线核对，不能单独判定模型发生回退。
- 不报告原始回复、异常文本、地址、模型名、账号或会话 ID。仅复制经公司审核允许分享的文本。真实提供方和实际结算仍需服务端证据。

## v1.0.7 W3 标识兼容与真实回复复测

关闭旧程序，执行 `git pull --ff-only` 和 `.\start.cmd`。沿用 v1.0.6 的 config.json。使用同一获准配置和账号，先在交互模式确认目标 W3 可用并退出。运行“W3 回复与用量”，逐项点击，避免重复计费。

1. 先单跑 W3_ONLY。初始选择已经确认时直接验证三轮。若有不一致或未确认的短名，先保留当前组文本。可用“W3 切换诊断”单独运行 W3_SELECT、W3_FROM_PRIVATE 和 W3_REOPEN，这三项不主动发送提示，可能改变默认模型。
2. 确认 W3 能正常回复后，再分别运行 W3_FIRST（W3 → 私有 → W3）和 SWITCH_VERIFY（私有 → W3 → 私有）。每项新会话，最多三轮。无需再次点击“运行本组”。结束后检查默认模型。
3. 选择“L3 · 仅当前组”，检查后只分享公司允许外发的文本。无需额外模型 API Key 或 WSL。新增字段只含固定类别与数值。

### 标识判断

兼容逻辑用于“W3 切换诊断”和“W3 回复与用量”。按当前会话和步骤核对完整 W3 ID 与短名。只接受去掉 w3/ 后完全相同的单段短名，不做大小写转换或模糊匹配。切换时必须有该操作的完整目标 ID 佐证。回复期间可以沿用本轮已确认的完整选择。候选目录不列目标时仍可核对，目录本身不能代替选择确认。

- full 表示有完整 ID 佐证，short_exact 表示短名相同，equivalent 表示短名核对通过。short_matched 统计通过核对的步骤数。若 CLI 始终返回完整 ID，则不需要出现该计数。
- short_other 表示观测到不同的短名。SHORT_UNCONFIRMED 表示短名缺乏完整 ID 佐证。SHORT_AMBIGUOUS 表示存在同名候选或私有配置冲突。SELECT_CONFLICT 表示模型来源仍有矛盾。保留这些状态，避免通过猜测模型名称发送请求。
- rN_match、rN_end、w3_verified 用于核对随机回复和结束状态。rN_input_delta、rN_output_delta、rN_delta 分别记录相邻轮次的原始输入、输出和总量之差。缺少读数时省略。w3_zero、w3_unchanged、w3_decreased、w3_incomplete 只对成功验证回复的 W3 轮次分类，按不完整、零、正值持平、下降优先判定。不能把相邻读数差直接当成费用。真实路由和结算需服务端证据。

## v1.0.8 官方插件与应用握手

本组支持真实的 Ora CodeAgent 插件及直连对照。轻量宿主实现插件注册、agent/start、受限子进程桥接、agent/acp 和停止流程。只验证普通模式下的启动、建会话、W3 单轮回复和用量。没有运行 Desktop 的 UI、托管策略、凭据同步、代理和遥测。原有 W3 分组仍为直连。

### 公司电脑准备

1. 关闭联调台，执行 `git pull --ff-only`。保留原 config.json 的 cli、allowReal、realConfigDir 和 companyModel。使用与日常 Ora 相同的受信任 CLI 和专用已登录测试配置。默认 cli 为 codeagent 时，新组优先采用 ORA_CODEAGENT_BIN，随后按 .bat、.exe、.cmd、裸命令查找。显式 cli 路径优先。新组采用插件启动参数，忽略自定义 cliArgs。
2. 使用公司允许的 Deno 2 运行时和可信官方普通版插件。测试工具不下载或分发这两项。插件可以是根目录包含 main.js 的 .orax、已解包目录或独立打包的 main.js。不要加载来源不明的文件，工具不会代验发行签名。企业托管版需要网络或策略目录时，请使用正式 Desktop 验收。
3. 在已有 config.json 的大括号内合并下面两个字段，和相邻项目之间保留英文逗号。路径示例仅供替换。Deno 已在 PATH 时可省略 deno。修改后执行 `.\start.cmd`。

```json
{
  "pluginPath": "C:/Tools/Ora/ora-space.codeagent.orax",
  "deno": "C:/Tools/Deno/deno.exe"
}
```

### 建议逐项点击

| 用例 | 实际操作 |
|---|---|
| APP_CHECK | 只检查本机路径和环境变量是否存在。plugin_file 和 deno 只表示路径检查结果。NO_ENV_PAIR 仍可继续真实插件测试 |
| PLUGIN_INIT | 启动插件及 CLI，经插件完成 ACP 初始化和建会话，不主动发送提示。PLUGIN_SESSION 不能证明真实推理成功 |
| PLUGIN_W3 | 重启真实插件，在同一测试配置选择目标 W3，发送一轮随机拼接题。检查 r1_match、r1_end、w3_verified、t1 和 r1_hint_* |
| APP_W3 | 不经插件，使用获准的 ORA_CODEAGENT_APP_ID 和 ORA_CODEAGENT_APP_API_KEY 直连 CLI 做一轮对照。缺少时跳过。无需从插件提取任何凭据 |

真实插件通过自己的启动逻辑生成握手参数。开发版可能使用环境变量覆盖。只配一个变量时新组停止，避免混用应用身份。若公司未分配独立应用凭据，保留两项未设置即可使用带内置身份的普通插件。不要把凭据放入配置文件、报告或仓库。握手参数会进入 CLI 进程命令行，仅在公司允许的环境运行。API 参数与私有模型 Key 分开管理。

本组使用空工作目录和 realConfigDir。子进程通道开启，插件侧只运行本地打包入口，不授予网络、直接创建进程或任意读写权限。仅接受单个标准 CodeAgent ACP 子进程。模型选择可能改变默认模型。整组最多主动发送两轮，可能产生费用。若只做插件侧验证，依次执行前三项即可。按公司要求审核“L3 · 仅当前组”并只分享允许的内容。

- plugin_started=1 表示宿主已接通插件并完成 ACP 初始化。app_args=1 表示 CLI 启动带有成对应用参数，env_pair=1 仅说明本机环境提供了参数。permission_requests 为观察到的 ACP 权限请求数，工具不会自动授权。
- PLUGIN_SETUP 或 PLUGIN_PATH 请检查两个本地路径。PLUGIN_ARCHIVE 或 PLUGIN_ENTRY 请确认包内根目录的 main.js。PLUGIN_EOF 或 PLUGIN_START 请确认 Deno 能运行及插件是兼容的普通版。PLUGIN_ENV、PLUGIN_HANDSHAKE、PLUGIN_COMMAND 代表插件要求超出本宿主支持的启动方式。WRAPPER_ARGS 表示 Windows 批处理包装器无法安全传参，可改用获准的原生 CLI。
- 对照结论只适用于测试配置。即使插件通过，也需对照 CLI 版本、启动入口、配置和服务端证据，再判断原先异常的原因。

## v1.0.9 Desktop 环境对照与原始日志

关闭联调台，执行 `git pull --ff-only` 和 `.\start.cmd`。沿用 v1.0.8 的普通版插件、Deno 和专用登录配置。开始前确认公司默认 CodeAgent 身份也获准用于测试。若只能使用专用配置，跳过 ORA_DEFAULT，分别点选其余两项。每项新建会话，最多主动发送一轮真实 W3 提示，可能产生费用、更新登录状态及默认模型。

参考 Desktop 4be71a72 的 crates/agent-runtime/src/connection/startup.rs，普通插件 d1907ad。选择“Desktop 环境对照”。建议先单跑 ORA_DEFAULT，查看原始回复后再按需补测。旧用例 PLUGIN_W3 位于“官方插件与应用握手”。

| 用例 | ACP 初始化 | agent/start 及 CLI 工作目录 | CODEAGENT3_CONFIG_DIR |
|---|---|---|---|
| ORA_DEFAULT | Desktop | 当前系统用户主目录 | 从 CLI 子进程环境移除，由 CLI 自行查找 |
| ORA_PROFILE | Desktop | 当前系统用户主目录 | 指定 realConfigDir |
| ORA_HELLO | Desktop | 临时空目录 | 指定 realConfigDir |
| PLUGIN_W3 | v1.0.8 基线 | 临时空目录 | 指定 realConfigDir |

Desktop 初始化使用协议版本 1、clientCapabilities.session.configOptions 和 clientInfo.name=ora。hostVersion 与 clientInfo.version 默认取该源码工作区版本 0.0.0。若实际构建版本不同，可在 config.json 写入 desktopVersion。各项 session/new 均使用临时空目录，不加载实际工程。轻量宿主继续拒绝授权请求，未复现 Desktop 全部权限、MCP、托管策略、配置同步或发布包环境。模型选择和回复匹配不能证明服务端路由或实际扣费。

### 原始日志

网页默认勾选“本机保留真实 ACP 测试的原始日志”。可在运行前取消。对真实 ACP 会话生效。运行后点“查看”，展开“本地原始回复、模型标识与日志”。选“回复与模型”可查看拼接回复、模型目录、实际标识及工作目录。选“完整日志”可查看采集的 ACP 请求、响应、更新、错误、用量、CLI 和 Deno 标准错误文本。支持选中项、当前组、所有已运行项，点“复制所选原文”即可复制。

原文不做脱敏。日志按解析后的消息重新序列化，时间为本机相对毫秒数。每项最多 4 MiB，达到限制会标记。不会主动转储进程参数、应用密钥、环境变量列表或凭据文件。消息和标准错误本身可能含敏感内容。只在授权范围内复制，不要外发密钥、登录信息或内网敏感内容。L1–L3 保持独立，不会自动附带原文。

日志仅随当前请求返回本机页面，不自动上传或另存日志文件。每个用例保留最后一次结果，可点“清除全部原始日志”保留数值报告，或点“清空记录”移除全部结果。刷新也会清除页面记录，已复制的系统剪贴板需另外管理。CLI 自身的正常配置和会话写入不由此选项控制。
