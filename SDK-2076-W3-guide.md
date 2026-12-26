# SDK 2076 · W3 验证 v1

公司 Windows 测试机专用，沿用 P3 测试仓库及已授权的 W3 登录。请在 WSL 中进入 Windows 盘的 ora-p3-testkit 根目录，保留本地 config.json。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-orax-sdk-w3-v1
  out=$(mktemp -d ./sdk2076-XXXXXX)
  git archive FETCH_HEAD SDK-2076-W3-v1.zip SDK-2076-W3-v1.sha256 SDK-2076-W3-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo 'bbc19171a9c1718d5c3334a26a5f64a36d44b195c6224221ea50b1f8cbc13a3e  SDK-2076-W3-v1.zip' | sha256sum -c -
  python3 -m zipfile -e SDK-2076-W3-v1.zip .
  wslpath -w "$PWD"
  explorer.exe "$(wslpath -w "$PWD")" || true
)
```

只获取本次分支并在独立子目录解压。沿用此前的解包密钥和 Windows 测试环境。无需在日常实例中安装插件。先阅读 README.txt，双击 start.cmd，离线自检通过后按 Y 会访问真实 W3，可能产生费用。等待冷却和回切约 3 分钟，全程通常 4–6 分钟。

只私下回传最新的 return-2076-*.txt。若自检失败，回传 check-2076-*.txt。请勿上传登录信息、密钥、配置或详细日志。
