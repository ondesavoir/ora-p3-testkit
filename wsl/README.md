# WSL 本机实验环境

此部分可选。轻量诊断、真实 CLI 和 Desktop 人工清单可独立使用。

## 准备

Windows 端克隆本工具，默认 WSL 发行版使用 Ubuntu 普通用户。实验程序需要 Python 3.10+、OpenSSL、PostgreSQL（服务端工具及 psql 或 libpq），以及经批准获取的 Linux 部门网关二进制。示例在 PostgreSQL 17.11 上验证。按公司允许的方式准备依赖，无需外部 AI。无需启动系统 PostgreSQL 服务。

**网关另行提供。** 本仓库不携带私有网关源码、二进制、部署配置或密钥。若已有获准的网关 Linux 构建，可把它安装到 `~/.local/share/ora-p3-lab/gateway`。若公司环境有网关代码访问权限及 Go 工具链，也可在 WSL 内执行：

```bash
mkdir -p -m 700 ~/.local/share/ora-p3-lab
git clone https://github.com/ora-space/dept-llm-gateway.git
cd dept-llm-gateway
go build -o ~/.local/share/ora-p3-lab/gateway ./cmd/gateway
```

构建需要对应 Go 版本和依赖。没有权限或不能取得网关时跳过此栈，不要复制生产凭据。也可由内网团队提供已部署的测试入口和聚合查询脚本。

## 使用

回到 Windows 的工具仓库目录，在 PowerShell 中运行：

```powershell
.\lab.cmd start
.\lab.cmd test
.\lab.cmd ledger
.\lab.cmd stop
```

也可在控制台“完整链路”分组单独选择 START → GATE → SLA → ROUNDTRIP → LEDGER → STOP。命令行脚本使用默认发行版，网页可用 wslDistro 指定发行版。在 WSL 内直接使用时，从工具仓库根目录执行 `bash wsl/start.sh`、`bash wsl/roundtrip.sh`、`bash wsl/ledger.sh`、`bash wsl/stop.sh`。Windows 到 WSL 需要 localhost 转发。

| 组件 | 测试端点 |
|---|---|
| 固定测试身份入口 | 127.0.0.1:25430 |
| 网关管理口 | 127.0.0.1:25431 |
| PostgreSQL | 实验目录 socket，端口号 25432，禁用 TCP |
| mTLS 网关 | 127.0.0.1:25433 |
| 模拟 SSE 模型 | 127.0.0.1:25434 |

启动会在当前 WSL 用户的 `~/.local/share/ora-p3-lab` 新建独立数据库及短期本地证书。数据仅用于本机测试。入口使用固定测试工号与部门，忽略客户端凭据，向本地 mTLS 网关发送模拟请求。仅限可信单用户测试机。不要接生产流量、修改监听地址或导出证书。服务端不使用现有 PostgreSQL 数据目录。

ROUNDTRIP 只向内置实验栈发一笔模拟私有请求，再模拟插件向遥测接口发送私有对账和公司用量，重发一次验证幂等。每次使用独立模拟轮次，期望增量为 17、17、11，重复记录 2 条。只有网关私有和插件公司计入，新增合计 28 Token。此测试不经过真实 CLI、公司认证或 Desktop 插件。不要并行写入实验库。LEDGER 输出五个整数，依次是网关私有、插件私有对账、插件公司、拨测记录数和缺失用量记录数。它读取此实验库自创建以来的累计值，拨测数会随时间增长。

STOP 停止本次测试服务，数据库与日志保留在实验目录，不删除任何数据。启动失败时检查本机 `lab.log`、`pg.log` 和端口占用，不要外发这些文件。若控制台启动 WSL 时报访问被拒，先在正常 Windows 终端检查 `wsl --list --verbose`。可以直接从已获准的 WSL 终端运行上述脚本并在 Windows 控制台检查 GATE 与 SLA，不需要修改系统权限。

## 使用已部署的测试服务

在 Windows 本地 config.json 修改 gateway 和 management。可将 wslStart、wslStop 设为空字符串，以免管理其他服务。wslLedger 可设为你们审核过的 WSL 只读聚合脚本绝对路径，输出一行五个空格分隔的非负整数，字段次序同上。脚本需自行限制到获准的测试工号和时间窗。若仍用 bundled 则查询的始终是本机实验库。ROUNDTRIP 始终只测内置本机环境。公司真实 mTLS 入口需由内网提供正常认证链路。
