# #2076 WSL Pilot 1

从 ora-p3-testkit 的根目录或子目录在 WSL 中执行，校验成功后自动做离线压测。真机私有模型联调另行启动。

```bash
(
  set -eo pipefail
  cd "$(git rev-parse --show-toplevel)"
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-wsl-pilot1
  out=$(mktemp -d ./pilot1-XXXXXX)
  git archive FETCH_HEAD Pilot-2076.zip Load-2076.zip Pilot-2076.sha256 Pilot-2076-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '8e8c5e228fc07fed55e6ba5ba48ba263dfb1c5834911486b8263b473aacbb127  Pilot-2076.sha256' | sha256sum -c -
  sha256sum -c Pilot-2076.sha256
  for f in Pilot-2076.zip Load-2076.zip; do python3 -m zipfile -e "$f" .; done
  echo "cd '$PWD'"
  wslpath -w "$PWD"
  explorer.exe "$(wslpath -w "$PWD")" || true
  bash pilot.sh verify
)
```

## 使用范围

在原有 P45 测试机上做单机 WSL 网关与隔离 Desktop 验证。所有监听都在 127.0.0.1。沿用已合入的插件 #51，保留原登录设计。测试入口使用固定测试身份。此次不验证真实员工归属、W3 扣费、Ora Cloud 登录、公司统一入口和双机切换。不得面向其他员工开放此入口或用本包正式计费。

- 沿用原 Windows x64 + WSL2 Ubuntu、P45 解包密钥、Python 3 和 cryptography、OpenSSL、WSL 的 PostgreSQL 工具和 libpq。解压位置放在 /mnt/c/Users/用户名/ 下的测试仓库。用普通用户执行。压测使用 Linux 主目录的 ext4，需有至少 1 GiB 磁盘余量，2000 路建议给 WSL 留 4 GiB 以上可用内存。不要在承载其他业务的机器上压测。无需安装 Go 或 Docker。
- 默认读取 Windows 用户目录里的 pa45-30.key 或 p45-30.key。自定义位置可用 bash pilot.sh verify /mnt/c/path/p45-30.key。Windows 与 WSL 启动时都要指定同一密钥文件。
- 返回摘要只需本次 return-load-*.txt 和 return-live-*.txt，另告知是否收到 GRAY-OK。不要上传密钥、日志、原始账本、账号、配置或整个目录。不要上传其他实验生成的文件。

## 第一步　只测本机容量

在解压目录运行 `bash pilot.sh verify`。约 3 分钟。自动测 100、500、1000、2000 路和突发 A/B。即使 A 报 REVIEW，仍会继续测 B。若爬坡阶段出现 REVIEW，先查看摘要，不自动加压。压力大时可按 Ctrl+C 结束。无需登录，不读取真实模型配置，不消耗模型额度。每个场景使用新临时目录、测试证书、独立的临时 PostgreSQL、一个实际网关和模拟模型，结束后清理。

- smoke 为 10 路预检，steps 仅逐级，peak 仅 2000 路两轮，compare 为 2000 路集中发起的主干与实验版对照。long 单独测试主干 2000 路连续 10 轮，约 5 分钟。高负载命令请分开运行。
- 主干使用原生连接池。仅 compare 的 B 试验程序限制账本连接上限为 16。它不参与第二步。传输使用 HTTP/1.1 与入口侧 mTLS，模拟上游按约 100 ms 后首字、20 个片段/秒返回。每请求约 64 KiB，上报一次模拟插件用量，无客户端重试，无真实 LLM 推理。
- n/sec/ramp/x 为客户端数、单流目标秒数、加压秒数、轮数。active/up/ms 为客户端同时收到首片而未结束的峰值、模拟上游峰值、所有客户端都处于接收状态的累计毫秒。ttft 为毫秒 P50/P95/P99/最大值。ok 表示流式完成且遥测也成功。post503 为模型回复完整但上报第一次收到 503。
- cores/cpu/rss/fd 为网关限定逻辑核数、网关平均 CPU 百分比（100 为占满一个逻辑核）、网关峰值常驻 MiB 和采样最多文件描述符。ledger 为非拨测网关行/模拟插件行/网关请求 ID 数/异常用量行/用户数/行数不符用户数。slots/left/drain/bad 为峰值槽位、结束未排空槽位、尾部观察毫秒、错误计数合计。pg/denied/53300 为临时库连接上限、PG 拒绝连接日志数、网关 53300 日志数，各日志可能重叠，不能相加。
- 仅 OK 表示本轮流接满、回复完整、首传成功、双源检查一致、积压已排空。容量测试绕开测试用的 Windows Desktop 和 Python 转发层。结果不代表正式上游、入口和真实存储的服务能力。

## 第二步　公司机单人联调

1. 回到刚刚解压的 pilot1-XXXXXX 目录，退出日常 Ora（含托盘）。关闭之前的实验并等 STOPPED。需要机器级唯一 CodeAgentCLI 1.2616.02、Windows Node 22+、Deno，以及获准使用的未签名隔离测试宿主。切勿手动导入日常 Ora 或改动企业安全策略。
2. `bash pilot.sh private` 在本机启动主干网关、隔离数据库和测试入口。沿用此前 P45 经用户 DPAPI 保存的私有 HTTP 地址和 Key。HTTP 明文，只有确认仍获批准才输入 LIVE。真实请求可能收费，每次启动最多 20 次上游调用，主动拨测走本机模拟端。若使用经批准的 HTTPS 则运行 `bash pilot.sh https`，只使用模拟模型则运行 `bash pilot.sh local`。
3. 看到 READY 后双击本目录 desktop.cmd。使用原隔离测试宿主的 Gray RC2 演示项目，选择 CodeAgent 和部门托管模型。只发一次“请只回复 GRAY-OK，不调用任何工具”。不挂载工作项目，不在隔离宿主登录个人或企业账号。如出现个人资料立即退出。模拟上游只回复 OK。
4. 退出测试 Desktop，等 Windows 输出 2076P1 HOST。约 20 秒后到 WSL 按 Ctrl+C，等 STOPPED。检查本轮 return-live-*.txt。LIVE 或 LOCAL 说明是否使用真实模型，HOST 是 Windows 状态。match=EXACT 表示主行分量吻合，FOLDED 表示输出与推理合计吻合。extra 为其余网关请求数、Token、推理 Token，不能据此推断用途。未捕获 Windows 行可附本轮 pilot1-host-*.txt。
5. 入口绑定 26430，管理口 26431，业务口 26433，测试适配器 26434。遇端口占用时优先确认上一次试验是否仍在运行，不关闭未知程序。数据库及网关运行数据保留于 WSL 用户目录下的 .local/share/ora-2076-pilot1。重新运行仍按本轮新增量统计。Windows 每轮独立创建 Ora2076Pilot1 下的演练目录。

可选的 `bash pilot.sh ops` 只解出内部部署参考资料至 ops，不会启动服务。公司机首次试验无需此步。
