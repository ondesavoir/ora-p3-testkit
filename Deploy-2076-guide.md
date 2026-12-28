# 网关 D1 单机部署与首批灰度候选

在原 P45 公司机的 WSL 使用。无需重新安装 Go、Docker 或重新配置 P45。准备 Windows x64、已验的机器级单版本 CLI 1.2616.02、Node 22+、Deno、Ubuntu WSL2、Python 3、cryptography、OpenSSL 和原有 PostgreSQL 工具。压测需 ext4 主目录和至少 4 GiB 可用内存。先退出日常 Ora Desktop 及之前的演练进程，等旧 WSL 显示 STOPPED。不要终止其他程序。

## 下载及联调

从 Windows 用户目录下的 ora-p3-testkit 仓库或任意子目录整段执行。命令在新目录内工作，保留旧验证结果。

```bash
cd "$(git rev-parse --show-toplevel)" &&
git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-deploy-d1 &&
out=$(mktemp -d ./deploy1-XXXXXX) &&
git archive FETCH_HEAD Deploy-2076-D1.zip Deploy-2076-D1.sha256 Deploy-2076-guide.md | tar -xf - -C "$out" &&
cd "$out" &&
echo '5ba46891853edd07793f3fe49eb31fbd9f9456584203e777928a98edefbe0fa7  Deploy-2076-D1.zip' | sha256sum -c - &&
python3 -m zipfile -e Deploy-2076-D1.zip . &&
{
  pwd
  explorer.exe "$(wslpath -w "$PWD")" || true
  bash deploy.sh run
}
```

1. 先离线校验新网关。自动跑 10 路预检、2,000 路两轮及 2,000 路突发，使用本机模拟模型与临时库，约 2 分钟。出现 REVIEW 或 INCOMPLETE 时停止并查看摘要。不会向真实模型加压。
2. 进入联调前再次确认之前的 P45 私有 HTTP 测试授权，明文且可能计费，只有仍获批准才输入 LIVE。单轮最多 20 个上游请求。WSL 使用独立的持久化库和回环测试入口，仅供单人验证。不会打开对外端口或替换原有 Ora 配置。
3. 等 READY，双击本目录 desktop.cmd。不要在日常 Desktop 手动导入。使用隔离项目 Gray RC2，选 CodeAgent 和部门托管模型，只发一次“请只回复 GRAY-OK，不调用任何工具”。不要挂载工作仓库，不登录个人或企业账号。
4. 收到回复后保持 Desktop 打开。等 WSL 显示 COLLECTED 和 usage=1/1/1/0 后再退出。若 30 秒未到则不要重发，保留本轮目录。等 Windows 显示 2076D1 HOST 后在 WSL 按 Ctrl+C，等 STOPPED。
5. 只回传本轮 return-2076D1-*.txt 和是否收到 GRAY-OK。勿发送配置、密钥、证书、日志、原始账本或整包。FOLDED 表示输出与推理合并后匹配。extra 为额外网关请求数、Token 及其中推理量。selected 选取网关私有非拨测与插件公司量。额外请求用途需单独确认。

## 常用命令

| 命令 | 用途 |
|---|---|
| `bash deploy.sh start` | 仅启动单人私有联调，不再跑压测。重复启动复用 D1 库，只计当前增量 |
| `bash deploy.sh local` | 模拟模型联调，回复 OK，无真实调用 |
| `bash deploy.sh https` | 单独使用已授权的 HTTPS 模型测试地址 |
| `bash deploy.sh verify` | 仅做默认离线容量验证 |
| `bash deploy.sh long` | 模拟模型 2,000 路十轮，约 5 分钟 |
| `bash deploy.sh export` | 仅导出供运维转移的离线服务器包 |
| `bash deploy.sh release` | 仅导出指向正式入口的内部候选包构建和核对脚本 |

服务在当前 WSL 窗口前台运行。数据位于 ~/.local/share/ora-2076-deploy1，宿主每轮独立创建测试目录。回环端口为 26430、26431、26433、26434。如需自定义 P45 密钥，紧跟模式参数传入密钥文件路径，Windows 同时将对应的 Windows 文件路径作为 desktop.cmd 第一个参数。默认读取原 Windows 用户目录中的 pa45-30.key 或 p45-30.key。

## 公司 Linux 服务器

在解压目录另行执行，不需启动 WSL 模型联调。

```bash
bash deploy.sh export
pkg="$HOME/Gateway-2076-D1-linux-amd64.tar.gz"
grep '  Gateway-' Deploy-2076-D1.sha256 | (cd "$HOME" && sha256sum -c -)
tar -xOf "$pkg" server/SERVER.md > SERVER.md
```

按 SERVER.md 操作。只将导出的 tar.gz 经内部受控渠道转移到授权的 Linux x86_64 主机，并独立核对 SHA256。文件包含实际网关、systemd 服务、环境模板、部署手册、监控配置、数据库预检和日报。解包不自动启动。先启动 A，再按手册配置同机 B 作为备用。WSL 现有密钥、模拟身份与 .orax 不随服务器包转移。

## 员工候选插件

首次确认公司员工 HTTPS 入口后执行 `bash deploy.sh release`。在受控构建机按 ~/Ora-2076-D1-release/release/README.md 操作，使用已审核插件仓库和新版本号，构建后按 client/README.md 进行单版本准入。禁止向员工分发回环联调插件。先验证真实身份、W3 续期、权限隔离、切换与回滚、告警和账本，再安排 5–10 人灰度。此包没有完成正式计费签收。
