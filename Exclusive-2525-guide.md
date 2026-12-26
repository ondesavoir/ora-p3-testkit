# 独占 SDK 插件集成候选版 RC1 验证

在安装 CodeAgent CLI 的 Windows x64 机器运行。沿用 Node.js 22+、Deno 2.9.x 和 Windows 用户目录的 P4.5 密钥。沿用上次经公司允许的本机环回测试环境。原生 CLI 及子进程不受 Deno 网络限制，请限制非必要外联。无需启动 Ora、Docker、部门网关或真实模型。

## WSL 下载

在 Windows 盘的 `ora-p3-testkit` 仓库内执行。origin 指向 `ondesavoir/ora-p3-testkit`。使用独立目录，保留已有分支和报告。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2525-exclusive-sdk-rc1
  out=$(mktemp -d ./exclusive2525rc1-XXXXXX)
  git archive FETCH_HEAD Exclusive-2525-rc1.zip Exclusive-2525-rc1.sha256 Exclusive-2525-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo 'f89ed945ccce6f34d1de93fd09d31286e3da860a8a80192acf439885b10d84ed  Exclusive-2525-rc1.zip' | sha256sum -c -
  python3 -m zipfile -e Exclusive-2525-rc1.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 运行与回传

1. 在打开的 Windows 目录双击 `start.cmd`，预留约 4–8 分钟。若需指定密钥文件或 CLI 绝对路径，请看 `README.txt`。提前停止时在运行目录新建 `STOP.txt`，等待进程回收。
2. 先跑 37 组离线自检，含 10 轮连续换代和 12 轮快速续发。通过后自动运行 15 组真机对照。重点看故障后的单次原文重放、MCP 遇到 409 后的实际工具调用，以及 REISSUE 的上下文重复计数。模型和策略由本机环回服务模拟，备用模型调用在 SDK 发送前拦截。REISSUE 单独用本机模型测重复提交，不能证明真实备用模型会去重。
3. 仅私下回传最新 `return-2525-*.txt`，可按空行分段。若自检未通过则发最新 `check-2525-*.txt`。详细 JSON、密钥和个人配置请保留在本机。程序不会上传。COLLECTED 代表完成采集，需逐项判断结果。
