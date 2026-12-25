# 共享 serve 双会话检查 v1

Windows x64，Node.js 22 以上、Deno 2.9.x 和本机 CodeAgent CLI。沿用之前的 P4.5 解包密钥，无需配置个人模型。工具在临时目录启动单个真实 CLI，连接本机模拟模型。先在允许环回并限制非必要外联的环境中操作，原生 CLI 不受 Deno 的权限约束。遵守公司安全策略。

## WSL 下载

进入 Windows 盘上的 ora-p3-testkit 克隆目录运行。只取新分支的文件到新目录，不切换分支。需要 Python 3。也可直接下载同一提交的 ZIP，在 Windows 校验 SHA-256 后解压。

```bash
(
  set -eu
  git fetch --no-tags origin refs/heads/codex/2498-shared-serve-v1
  out=$(mktemp -d ./shared2498-XXXXXX)
  git archive FETCH_HEAD SharedServe-2498-v1.zip SharedServe-2498-v1.sha256 SharedServe-2498-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '46a4662d16b2ca2acaa760893740708e3d63f54764e473db8266864c72822ec7  SharedServe-2498-v1.zip' | sha256sum -c -
  python3 -m zipfile -e SharedServe-2498-v1.zip run
  wslpath -w "$(pwd)/run"
  explorer.exe "$(wslpath -w "$(pwd)/run")" || true
)
```

## 运行和回传

1. 保持电脑唤醒，使用普通用户。打开上面显示的 Windows 目录，双击 `start.cmd`。不需要开启 Ora、Docker 或网关。
2. 自检通过显示 `SELF_OK`，随后自动采集。采集结束显示 `COLLECTED`，遇到问题显示 `INCOMPLETE`。通常需要 1～3 分钟，上限 7 分钟。需要提前停止时在解压目录新建空文件 `STOP.txt`。
3. 仅将最新的 `return-2498-*.json` 私下交给安排测试的人。若自检失败则只交 `check-2498-*.json`。**请勿公开上传报告、密钥、历史、配置或日志。** CLI 或密钥在其他目录时参见包内 README.txt。

`COLLECTED` 表示采集已结束。是否能区分故障归属、是否跨会话以及工具隔离情况，需按各场景的观测分别判读。
