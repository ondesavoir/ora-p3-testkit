# 共享 serve 定向恢复验证 v1

Windows x64。使用上一轮验证的 Node.js 22+、Deno 2.9.x、CodeAgent CLI 和 P4.5 本地密钥。无需启动 Ora、Docker 或真实模型。测试使用临时目录、环回模型和模拟策略。真实 CLI 是独立原生进程，请按公司政策在允许环回、限制非必要外联的环境中运行。

## WSL 下载

在 Windows 盘上的 `ora-p3-testkit` 仓库目录运行。需要 Python 3。只提取三个文件至新目录，不切换分支。

```bash
(
  set -eo pipefail
  git fetch --no-tags origin refs/heads/codex/2511-sse-recovery-v1
  out=$(mktemp -d ./recovery2511-XXXXXX)
  git archive FETCH_HEAD Recovery-2511-v1.zip Recovery-2511-v1.sha256 Recovery-2511-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '7e0442bcb819a7c3afd9d45428e4bcc7fd1490454c7fcec5fe8d5649270a6ff6  Recovery-2511-v1.zip' | sha256sum -c -
  python3 -m zipfile -e Recovery-2511-v1.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 在 Windows 运行和回传

1. 在打开的目录双击 `start.cmd`。若路径不同，按包内 README.txt 指定 CLI 和密钥位置。
2. `SELF_OK` 后自动跑 13 组真实 CLI 验证，通常预留 4–10 分钟。需要提前结束时在此目录创建 `STOP.txt` 并等待清理。
3. **只需复制最新的 `return-2511-*.txt`**，文本按空行分成两段。即便显示 `INCOMPLETE` 也请保留摘要。若自检失败就发送最新的 `check-2511-*.txt`。完整的 `detail-*.json` 保留在本机。请勿公开上传报告、密钥或日志。

## 实验边界

- 检查本地代理错误的随机标记能否出现在 SDK 事件中，对比仅按会话事件触发的行为。记录策略刷新、故障取消、SDK 应答、同轮辅助请求是否仍在途、旧轮迟到事件和工具调用后重放风险。
- 三个 EVENT 对照不附带随机标识。模拟授权、W3 切换和重放均止于本地实验程序，不能证明生产降级或真实计费正确。
- `COLLECTED` 只表示完成采集。缺少真实工具调用、迟到事件、并发辅助请求或可匹配标记时，需按证据不足处理。摘要各列和收尾方式见包内 README.txt。
