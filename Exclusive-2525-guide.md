# 独占 SDK 插件集成候选版 RC2 验证

在安装 CodeAgent CLI 的 Windows x64 机器运行。沿用 Node.js 22+、Deno 2.9.x 和 Windows 用户目录的 P4.5 密钥。沿用上次经公司允许的本机环回测试环境。原生 CLI 及子进程不受 Deno 网络限制，请限制非必要外联。无需启动 Ora、Docker、部门网关或真实模型。

## WSL 下载

在 Windows 盘的 `ora-p3-testkit` 仓库内执行。origin 指向 `ondesavoir/ora-p3-testkit`。使用独立目录，保留已有分支和报告。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-rc2
  out=$(mktemp -d ./exclusive2525rc2-XXXXXX)
  git archive FETCH_HEAD Exclusive-2525-rc2.zip Exclusive-2525-rc2.sha256 Exclusive-2525-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '1533d735da83ad9835313295d47973e7b42c7c4426704ac87a8b8ea93d71e1f4  Exclusive-2525-rc2.zip' | sha256sum -c -
  python3 -m zipfile -e Exclusive-2525-rc2.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 运行与回传

1. 在打开的 Windows 目录双击 `start.cmd`，预留约 3–6 分钟。若需指定密钥文件或 CLI 绝对路径，请看 `README.txt`。提前停止时在运行目录新建 `STOP.txt`，等待进程回收。
2. 先关闭不需要的高内存应用。37 组离线自检通过后自动运行 12 组真机短测。前三组分别验证换进程后的短续答、直接重发原文对照和同进程故障自动续答。随后验证带 MCP 的原会话启动、工具保护和故障降级。策略、模型为环回模拟，CONTEXT 将插件生成的续答交给真实 CLI 和本机模型，其他降级请求在 SDK 发送前拦截。不会调用真实 W3。
3. 仅私下回传最新 `return-2525-*.txt`，可按空行分段。若自检未通过则发最新 `check-2525-*.txt`。详细 JSON、密钥和个人配置请保留在本机。程序不会上传。COLLECTED 代表完成采集，需逐项判断结果。
