# #2076 RC3 原生 CLI 与私有用量验证

从 Windows 盘的 ora-p3-testkit 仓库根目录打开 WSL。以下命令会将验证包解压到新目录，保留现有工作区。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-gray-sdk-rc3
  out=$(mktemp -d ./gray3-XXXXXX)
  git archive FETCH_HEAD Gray-2076-rc3.zip Gray-2076-rc3.sha256 Gray-2076-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '98da8facc5956f3f574a7dc93d395423d5c155d3a65aa62c7f2d9ad71cf23ad6  Gray-2076-rc3.zip' | sha256sum -c -
  python3 -m zipfile -e Gray-2076-rc3.zip .
  wslpath -w "$PWD"
  explorer.exe "$(wslpath -w "$PWD")" || true
  bash desktop/live.sh private
)
```

仅供已获批准的测试环境使用。需要 Windows x64、WSL2、Node 22 以上、Deno、CodeAgentCLI、原 P45 解包密钥和测试配置。保留上轮隔离 Desktop，它是未签名测试版。若终端策略阻止运行，请停止并反馈。请勿导入日常 Ora。

## 一轮验证

1. 退出日常 Ora（包括托盘）。在旧实验的 WSL 窗口按 Ctrl+C，等 STOPPED。新包检测端口 26430、26431、26433、26434。若出现 PORT_数字_EADDRINUSE，请确认旧测试服务退出后，在同一解压目录重试。不要停止未知进程或删除锁文件。
2. 从 Windows 盘的解压目录在 WSL 执行 bash desktop/live.sh private。沿用已获准的 P45 测试端点和密钥。仅在该 HTTP 明文传输仍获批准时输入 LIVE。请求可能产生费用，最多 20 次上游调用。需要 HTTPS 时用 bash desktop/live.sh https 并输入获准的信息。模拟上游用 local，结果标记 LOCAL。
3. 看到 READY 后双击 desktop.cmd。无需手动安装插件。此包使用 PR #51 的 RC3 插件，项目名保留 Gray RC2。新建一条对话，选择 CodeAgent，确认显示“部门托管模型 (自动路由)”。仅发一次“请只回复 GRAY-OK，不调用任何工具”。不要登录云、挂载个人项目或启用工具。若看到日常资料，请立即退出。如果模型一直未加载，等待约 60 秒再收尾。
4. 退出测试 Desktop，等待 Windows 窗口输出 2076G3 HOST。保持 WSL 运行约 20 秒，随后按 Ctrl+C，等待 STOPPED。只回传本轮解压目录的 return-live-*.txt 两行和是否收到 GRAY-OK。启动失败也按这个顺序收尾。若 WSL 已提前退出，可另附本轮 rc3-host-*.txt。请勿上传整个目录、原始日志、账号、配置或密钥。

默认从 Windows 用户根目录取 pa45-30.key 或 p45-30.key。自定义位置时，两端使用同一文件，例如 WSL 的 bash desktop/live.sh private /mnt/c/path/p45-30.key 和命令提示符的 desktop.cmd "C:\path\p45-30.key"。

## 结果怎么看

- 第一行来自 WSL 的本轮非拨测账本。reqG/P/W 和 usageG/P/W 分别为网关私有、插件私有、插件公司三类的行数与 Token。selected 取网关私有加插件公司，插件私有只用于核对。
- match=EXACT 表示仅一条网关记录的输入、输出、缓存读写、推理和总量与插件一致。FOLDED 表示合并输出与推理后唯一匹配。UNKNOWN 需要核查。main 是匹配行的 Token，extra 是其他网关请求的行数/Token/其中推理量，unexpl 是未解释差额，gap 是原始差额。分量吻合不证明业务用途。tools 只表示携带工具定义的请求数。
- 第二行来自 Windows。本次直接由插件定位 CLI，不添加 PATH 桥接，也不代设 CLI 的 CA。测试程序只读查询本轮 Desktop 的直接子进程，native 表示匹配标准安装布局的 codeagentcli.exe 峰值数量，0 表示未采到，- 表示不可观测。bin 是安装类型和版本，ca1 仅表示找到了安装证书。不会回传路径、进程号和命令行。即使账本为 COLLECTED，native 为 0 或 - 时仍缺直启证据。
- orax=1 表示安装入口哈希匹配，iso=1 表示本轮隔离插件与数据库存在。sdk/acp 为传输选择计数，srv/ready/disc 为服务就绪、运行时就绪和发现计数。HOST MISSING 表示本轮未采集 Windows 摘要。
- 安装于 Program Files 的 CLI 对测试宿主可见。测试使用独立用户目录，不映射个人 AppData 或旧会话。若只有用户级安装，隔离环境可能无法发现该安装。多版本保留安装器选择。
- 继续使用专用 Desktop 要求的 %LOCALAPPDATA%\Ora2076GrayRC2\run-* 新目录，WSL 使用 ~/.local/share/ora-2076-gray3。测试流量经本机网关，使用统一测试身份。此包不可用于生产或正式结算。
