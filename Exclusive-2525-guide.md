# 独占 SDK 取消与换代验证 v3

在已安装 CodeAgent CLI 的 Windows x64 设备上使用，沿用 Node.js 22+、Deno 2.9.x 和上次保存在 Windows 用户目录的 P4.5 密钥。无需启动 Ora、网关、Docker 或真实模型。请使用符合公司规定、允许环回并限制非必要外联的环境。原生 CLI 不受 Deno 网络权限限制。

## 下载

在 Windows 盘上的 `ora-p3-testkit` 仓库目录中打开 WSL，确认 origin 指向 `ondesavoir/ora-p3-testkit`。命令创建新目录，保留当前分支和旧报告。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-v3
  out=$(mktemp -d ./exclusive2525v3-XXXXXX)
  git archive FETCH_HEAD Exclusive-2525-v3.zip Exclusive-2525-v3.sha256 Exclusive-2525-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '416fc03f245984deaf57880da7623ba48f592cba39714bbf703f477622581afb  Exclusive-2525-v3.zip' | sha256sum -c -
  python3 -m zipfile -e Exclusive-2525-v3.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 运行

1. 在新打开的 Windows 文件夹内双击 `start.cmd`，预留 6–12 分钟。需要人工指定 CLI 或密钥文件时参考 `README.txt`。若要中止请在本目录新建 `STOP.txt`，等待回收。
2. 先进行 27 组离线自检和连续 10 次换代检查。通过后自动换成真实 CLI，采集 18 组双会话对照和最多 10 次连续换代。若无法核验安全退出和载入，连续换代会中断并记录原因。
3. 私下回传最新的 `return-2525-*.txt`，可按空行分段。若未通过启动自检，请发最新的 `check-2525-*.txt`。保留本地 `detail-*.json`，不要分享原始日志、密钥、用户配置。程序不自动上传。

## 如何理解结果

比较 LATE、WAIT、RELOAD 的同代立即发送、同代等时等待、进程换代三种结果。CYCLE 检查独占进程池、账号和工作目录绑定、历史、设置、上下文、发送次数与健康会话。FAULTLOAD 是模拟策略重新授权后只发一条新消息的显式重载对照。公司模型发送在测试接口处截获。COLLECTED 仅表示采集已结束。完整说明请看包内 README。
