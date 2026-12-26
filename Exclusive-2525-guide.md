# 独占 SDK 插件集成候选版 RC3 验证

在安装 CodeAgent CLI 的 Windows x64 机器运行。沿用 Node.js 22+、Deno 2.9.x 和 Windows 用户目录的 P4.5 密钥。沿用上次经公司允许的本机环回测试环境。原生 CLI 及子进程不受 Deno 网络限制，请限制非必要外联。无需启动 Ora、Docker、部门网关或真实模型。

## WSL 下载

在 Windows 盘的 `ora-p3-testkit` 仓库内执行。origin 指向 `ondesavoir/ora-p3-testkit`。使用独立目录，保留已有分支和报告。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-rc3
  out=$(mktemp -d ./exclusive2525rc3-XXXXXX)
  git archive FETCH_HEAD Exclusive-2525-rc3.zip Exclusive-2525-rc3.sha256 Exclusive-2525-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '27d72228e3261dc9d44dd4eb888fbfc7cda5f993e0a762a665ca656275912638  Exclusive-2525-rc3.zip' | sha256sum -c -
  python3 -m zipfile -e Exclusive-2525-rc3.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 运行与回传

1. 在打开的 Windows 目录双击 `start.cmd`，预留约 3–5 分钟。若需指定密钥文件或 CLI 绝对路径，请看 `README.txt`。提前停止时在运行目录新建 `STOP.txt`，等待进程回收。
2. 先关闭不需要的高内存应用。40 组离线自检通过后自动运行 10 组真机验证。重点查看 CONTEXT 自动续答与 NEXT 下一轮的原文次数。RESUME 对比 SYNTH，AFTERTOOL 对比 TOOLFAIL，另测普通 SDK 的 MCPDEFAULT 加载路径。策略和模型都在本机模拟，CONTEXT 与 NEXT 通过真实 CLI 发给本机模型，其他降级请求在 SDK 发送边界拦截。不会调用真实 W3。
3. 仅私下回传最新 `return-2525-*.txt`，可按空行分段。若自检未通过则发最新 `check-2525-*.txt`。详细 JSON、密钥和个人配置请保留在本机。程序不会上传。COLLECTED 代表完成采集，需逐项判断结果。
