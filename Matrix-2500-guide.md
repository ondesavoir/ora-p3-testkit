# CodeAgent 三种模式统一对照 v1

适用于 Windows x64、Node.js 22+、Deno 2.9.x 和本机 CodeAgent CLI。使用上一轮的 P4.5 解包密钥。实验只连接本机模拟模型，真实 CLI 不受 Deno 网络权限限制。请按公司安全要求在允许环回且限制非必要外联的环境运行。

## 从 WSL 下载

在 Windows 盘上的 `ora-p3-testkit` 克隆目录执行。需要 Python 3。以下命令不切换分支，不修改已有工作区文件，在新目录完成解压。

```bash
(
  set -eo pipefail
  git fetch --no-tags origin refs/heads/codex/2500-mode-matrix-v1
  out=$(mktemp -d ./matrix2500-XXXXXX)
  git archive FETCH_HEAD Matrix-2500-v1.zip Matrix-2500-v1.sha256 Matrix-2500-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo 'f76ff0f542b11c834474b8d8dafb0cfab7a098d8e85c468d6d92ce2990d807fd  Matrix-2500-v1.zip' | sha256sum -c -
  python3 -m zipfile -e Matrix-2500-v1.zip run
  wslpath -w "$PWD/run"
  explorer.exe "$(wslpath -w "$PWD/run")" || true
)
```

## 在 Windows 运行

1. 打开显示的目录，双击 `start.cmd`。正常情况无需管理员权限。密钥和 CLI 在其他路径时见包内 README.txt。无需部署 Ora 或修改日常配置。
2. `SELF_OK` 后自动依次执行 ACP 独占、SDK 独占和 SDK 共享。预计 6–12 分钟，取决于 CLI 启动时间。按需在解压目录创建 `STOP.txt` 提前停止，等待自动清理。
3. `COLLECTED` 表示数据已采集，须逐项检查。将最新 `return-2500-*.json` 作为附件私下交给安排实验的人。`INCOMPLETE` 也请保留结果。若自检失败，只交最新的 `check-2500-*.json`。请勿公开上传报告、密钥、原始日志或用户配置。

## 测试边界

三个模式使用同样的双会话、故障和计量场景，另有共享模式的两项会话事件对照。模拟策略和模型均在本机，授权切换与重放在发送到公司模型前由模拟端应答。真实 W3 和网关未接入，无法据此确认真实账单、正式切换或生产灰度。详见包内 README.txt。
