# CodeAgent WSL2 · 连续运行，双降级与 P45 监控

适用于已经跑通 WSL1 的 Windows x64、Ubuntu WSL2 和普通安装版 Ora。沿用原来的插件、账本、P45 包密钥和本机用户的 DPAPI 配置。无需 Docker、sudo 或手工导入监控配置。网关以本机测试身份记账，只供单机联调。请不要将端口转发给其他人。

## 下载和启动

完成任务后退出 Ora（包括托盘）。在原网关窗口按 Ctrl+C，等到 STOPPED。在 Windows 用户目录下的本仓库任意子目录中，用原来的 WSL 用户执行以下整段命令。

```bash
cd "$(git rev-parse --show-toplevel)" &&
git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-wsl-ora2-continuous &&
out=$(mktemp -d ./ora-wsl2-continuous-XXXXXX) &&
git show FETCH_HEAD:Ora-2076-WSL2.zip > "$out/kit.zip" &&
cd "$out" &&
echo 'c4c61f8f844b30b419ef070a69d7e9ad8d6e85ce6d341e6ae355e4c58d914959  kit.zip' | sha256sum -c - &&
python3 -m zipfile -e kit.zip . &&
wslpath -w "$PWD" &&
ORA_MONITOR_OFFLINE=1 bash gateway.sh start
```

- 记下输出的解压目录。看到 `REUSE P45 prometheus 3.5.0` 和 `REUSE P45 grafana 12.2.1` 即表示两项直接复用。无需先启动 P45。上面的命令禁止额外下载监控组件，网关仍可在确认后访问真实模型。
- 脚本逐项检查 P45 安装目录 `~/.local/share/ora-p45-models/native` 下的 `.verified` 标记、可执行文件和 Grafana 资源。其次使用已装的 WSL2 组件，或从 `~/.cache/ora-p45-native` 中校验并解压 P45 原包到 WSL2。也支持下文的 vendor 原包。如果均不可用，启用禁止下载模式时会指出缺少哪一项。允许下载缺失组件时，在解压目录中执行 `bash gateway.sh start`。
- 只借用程序文件。WSL2 独立启动进程，使用自己的看板、数据源、规则、日志和监控数据。P45 组件写入 `~/.local/share/ora-2076-wsl2/{live,local}/` 下的 `history-3.5.0` 和 `grafana-db-12.2.1`。不会写入 P45 历史，也不会用旧版程序打开此前新版 WSL2 的数据库，原有监控历史保留在原目录中。
- **仅在确认本次授权范围与费用后输入 LIVE**。脚本沿用已批准的 P45 私有 HTTP 上游。WSL 到上游是明文 HTTP，密钥、项目提示、工具结果和上下文可能通过这段链路传输。仅使用已授权项目。无需输入或发送密钥。
- **启动脚本不限制业务请求次数、主动拨测次数或运行时长。** 网关启动时立即拨测，随后每 20 秒一次，空闲时每小时也会发出约 180 次请求，可能持续计费。拨测内容为 ping 和空操作工具定义，max_tokens 为 16，不附带项目内容。业务和拨测分别计数，上游服务自身的配额和限流仍然生效。
- 结束使用后在网关窗口按 Ctrl+C，等到 STOPPED。原有本机临时证书仍有效 2 天，长期运行请在证书到期前退出 Ora，重启网关，再打开 Ora。
- 看到 READY LIVE 后保留窗口。打开正常安装的 Ora，在项目中选择 **CodeAgent WSL → 部门托管模型（自动路由）**。已有 WSL1 插件可直接用。若首次安装，使用终端 ORA PLUGIN 行给出的 Windows 路径导入 CodeAgent-WSL.orax。
- 以后直接双击解压目录中的 **start-gateway.cmd**（默认 WSL 发行版为原来的 Ubuntu），或运行 `bash gateway.sh start`。每次重启前先退出 Ora，以刷新临时访问令牌。只想在本地演练可执行 `bash gateway.sh local`，此模式不读 P45 模型凭据、不调用真实模型，监控历史独立。仅导出插件可执行 `bash gateway.sh export`。

## 确认降级策略

输入 LIVE 前请确认项目也允许使用公司 W3。切换后项目上下文可能发往公司模型，符合条件的请求会自动重发一次。公司模型使用 CodeAgent 自身的登录和权限，用量单独记录。脚本不修改或复制个人登录凭据。

- `FALLBACK gateway=ON plugin=ON` 表示真实模式已核验网关下发的本地降级权限，备用模型为 `w3/GLM-5.3`。模拟模式保留 `plugin=OFF (mock)`。
- `POLICY private` 是正常启动状态。单次 504、超时或连续服务故障可触发插件自主切换，网关全局路由仍可为 private。插件在约 3 分钟后重新按策略选路。涉及工具调用或无法确认取消的请求可能只切换而不重发，请确认任务执行情况。
- `POLICY company` 表示网关统一切换。网关仍按原有业务 SLA 和主动拨测规则判断降级与恢复。W3 模型是否能实际响应取决于公司机的 CodeAgent 会话登录和模型权限。

## 在 Windows 浏览器查看

| 地址 | 用途 |
| --- | --- |
| [Grafana · 网关 SLA](http://127.0.0.1:3000/d/ora-wsl-sla/) | 本机只读，无需登录。自动配置数据源和中文看板 |
| [Prometheus · 采集](http://127.0.0.1:9090/targets) | 检查 dept-gateway 的抓取状态 |
| [Prometheus · 告警](http://127.0.0.1:9090/alerts) | 查看 7 项本地告警，无外发通知 |

每 5 秒抓取和刷新。默认显示最近 30 分钟，业务指标使用 5 分钟滚动窗口。先看运行模式、指标采集、当前路由、最近一次拨测。在 Ora 发送一次任务后等两次刷新，再看有效请求、成功率、首输出时间 P95、输出速度、失败分类、Token 和写账情况。

- 业务可用率按成功次数除以成功与上游失败次数之和计算。主动拨测、客户端取消和网关排除的请求不计入。没有样本时保持空白或显示无样本。直方图分位数是估计值，小样本请结合平均值。重启边界附近的数据受抓取时间影响。单机短窗口用于排查，长期 SLA 需要持续采集。
- 看板显示网关全局路由，单个插件自主切换时看板可以仍为私有。指标采集正常只表示采集链路通畅。上游 HTTP 200 也可能缺少及时有效的输出，需检查最近一次拨测。业务、拨测 Token 分列，用量结算以账本为准。
- 仅在回环地址提供监控，本机其他用户也可能查看指标。监控历史在 `~/.local/share/ora-2076-wsl2/{live,local}`，Prometheus 设置保留 7 天、512 MB。原网关在 `~/.local/share/ora-2076-wsl1`。本机管理和转发端口 26430、26431、26433、26434 需要空闲。Grafana 或 Prometheus 端口冲突可运行 `ORA_GRAFANA_PORT=26400 ORA_PROM_PORT=26490 bash gateway.sh start`，按终端输出的地址访问。

## 停止和回传

最后一次回复后留约 30 秒等用量上报。退出 Ora，在网关窗口按 Ctrl+C，等 STOPPED。脚本关闭本轮启动的服务，清理临时连接配置，保留历史。只需回传解压目录中的 `return-2076WSL2-*.txt` 两行摘要。不要发送原日志、项目内容、配置或密钥。

- `MON live prom/graf/dash/rules/scrape=1/1/1/1/1` 表示本次已通过 Prometheus、Grafana、看板、规则与本轮抓取检查。`src=P45/P45` 分别表示 Prometheus 和 Grafana 来自 P45 安装目录。`P45-cache` 表示使用旧版归档恢复的组件，`WSL2` 表示使用新版组件。
- `probe=REAL/尝试次数/账本条数/HTTP成功数/鉴权失败数/最近状态/拨测Token`。最近状态 1 表示成功，0 表示未成功，短横线表示尚无结果。selected 不含拨测。
- `fb=启动切换/已重发/未重发/被拒绝` 统计本次收到的插件事件。启动切换不能证明 W3 已成功响应。查看 `reqG/P/W` 和 `usageG/P/W` 的第三项了解 W3 上报，`match=W3_ONLY` 表示只有公司模型上报。私有请求发生错误仍会保留 REVIEW 和异常原因，即使后续 W3 成功也请一起检查。
- 仅看监控而没在 Ora 发请求时，可能出现 NO_POLICY 或 NO_MODEL。NO_USAGE 表示未收到插件用量。多轮 AGGREGATE 仅用于观察总量。

## 公司网络不能下载监控组件时

可通过获准的渠道取得下面两份原包。将文件原样放进解压目录新建的 `vendor/`，不用解压，重新运行 `bash gateway.sh start`。脚本使用相同的校验值。

- [prometheus-3.13.7.linux-amd64.tar.gz](https://github.com/prometheus/prometheus/releases/download/v3.13.7/prometheus-3.13.7.linux-amd64.tar.gz) · SHA-256 `69b8fa6c5edd912da5f5ad1d8a89520c325cd859a0838b30bf98621e593dac89`
- [grafana_13.4.1_50820429376_linux_amd64.tar.gz](https://dl.grafana.com/grafana/release/13.4.1/grafana_13.4.1_50820429376_linux_amd64.tar.gz) · SHA-256 `b5b19a018c5cd20bb94b6fdbe248a1572a04a51b060e9cf4ee16275ccc8f32ba`
