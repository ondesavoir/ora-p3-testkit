# 独占 SDK 真机验证 v2

本次验证取消应答与事件顺序、停止转发、取消后立即续发、只读工具调用次数。真机使用本地 CodeAgent CLI，策略与模型由环回服务模拟。请在符合公司规定、允许环回并限制非必要外联的 Windows 环境中运行。原生 CLI 的网络访问不受 Deno 权限约束。无需启动 Ora、Docker 或真实模型。

## WSL 下载

在 Windows 盘上的 `ora-p3-testkit` 仓库根目录运行以下命令，origin 应指向 `ondesavoir/ora-p3-testkit`。每次创建新目录，保留当前分支和旧报告。

```bash
(
  set -eo pipefail
  git fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-v2
  out=$(mktemp -d ./exclusive2525v2-XXXXXX)
  git archive FETCH_HEAD Exclusive-2525-v2.zip Exclusive-2525-v2.sha256 Exclusive-2525-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo 'a0f500185cd1df264b9f4962213a38c95a08d9eec02fcdc20cf46dbefd1a712b  Exclusive-2525-v2.zip' | sha256sum -c -
  python3 -m zipfile -e Exclusive-2525-v2.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## Windows 运行

1. 沿用上次的 Windows x64、Node.js 22+、Deno 2.9.x、CodeAgent CLI 和本地 P4.5 密钥。在新打开的 `run` 目录中双击 `start.cmd`，预留 5–10 分钟。若资源不足或需要停止，在该目录创建 `STOP.txt`，等待回收。
2. 程序优先查找版本目录中的原生 CLI。若启动异常，先用 `node run.mjs locate` 检查路径。也可以按包内 `README.txt` 给 `start.cmd` 指定原生程序和本地密钥路径。
3. 先执行 20 组离线自检，随后自动执行 14 组真机采集。自检会刻意让旧轮的 504 影响续发，核验防重放。真机里的 `RELOAD` 只在临时测试会话内关闭原进程，再用原 ID 加载历史，未启用产品自动换进程。
4. 只需私下回传最新的 `return-2525-*.txt`。摘要过长时按空行拆分。若停在自检阶段，只发最新的 `check-2525-*.txt`。请将 `detail-*.json`、密钥和原始日志留在本机。程序不自动上传。
5. `COLLECTED` 表示采集完成，仍需根据各组观测判定。摘要字段说明见包内 `README.txt`。
