# 独占 SDK 恢复验证 v4

在安装 CodeAgent CLI 的 Windows x64 机器运行。沿用 Node.js 22+、Deno 2.9.x 和 Windows 用户目录的 P4.5 密钥。沿用上次经公司允许的本机环回测试环境。原生 CLI 及子进程不受 Deno 网络限制，请限制非必要外联。无需启动 Ora、Docker、部门网关或真实模型。

## WSL 下载

在 Windows 盘的 `ora-p3-testkit` 仓库内执行。origin 指向 `ondesavoir/ora-p3-testkit`。使用独立目录，保留已有分支和报告。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-v4
  out=$(mktemp -d ./exclusive2525v4-XXXXXX)
  git archive FETCH_HEAD Exclusive-2525-v4.zip Exclusive-2525-v4.sha256 Exclusive-2525-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '0a57ad4ec84d20e0ab73278a7e2f6096f9858b3ce3f11ae2e1c0b3f0696f16d5  Exclusive-2525-v4.zip' | sha256sum -c -
  python3 -m zipfile -e Exclusive-2525-v4.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 运行与回传

1. 在打开的 Windows 目录双击 `start.cmd`，预留约 6–12 分钟。若需指定密钥文件或 CLI 绝对路径，请看 `README.txt`。提前停止时在运行目录新建 `STOP.txt`，等待进程回收。
2. 离线自检通过后自动进入真实 CLI 采集。16 组双会话对照，另有 CYCLE 连续 10 次换代和 STRESS 快速续发 12 次。关键项未通过时保留失败阶段。MCPLOAD 与 MCPFIRST 比较两种工具恢复顺序。模型和策略来自本机模拟，公司模型调用在 SDK 发送前拦截。
3. 仅私下回传最新 `return-2525-*.txt`，可按空行分段。若自检未通过则发最新 `check-2525-*.txt`。详细 JSON、密钥和个人配置请保留在本机。程序不会上传。COLLECTED 代表完成采集，需逐项判断结果。
