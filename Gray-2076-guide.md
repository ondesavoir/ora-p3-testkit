# #2076 专用 Desktop 验证 RC2

在 Windows 盘的 ora-p3-testkit 仓库根目录打开 WSL。下载不需要切换当前分支。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-gray-sdk-rc2
  out=$(mktemp -d ./gray2-XXXXXX)
  git archive FETCH_HEAD Gray-2076-rc2.zip Gray-2076-rc2.sha256 Gray-2076-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '0699b36dcba3d20e574baf3eaa0e38da4bcfefb0ee62f16c19d630affdefb825  Gray-2076-rc2.zip' | sha256sum -c -
  python3 -m zipfile -e Gray-2076-rc2.zip .
  wslpath -w "$PWD"
  explorer.exe "$(wslpath -w "$PWD")" || true
  bash desktop/live.sh private
)
```

1. 关闭先前的测试服务及日常 Ora。本机须允许运行未签名的专用 Windows x64 验证宿主。它在单独目录自动安装插件并建立测试项目。同一份候选包不需要导入日常 Desktop。仅用于授权测试。
2. private 会复用 P45 的私有 HTTP 测试配置，密钥和请求经 HTTP 明文传输，可能产生费用。仅在网络、目标、密钥仍获批准时输入 LIVE。需要 HTTPS 时请把最后一行改成 bash desktop/live.sh https。离线联调可用 local。
3. 显示 READY 后在打开的目录双击 desktop.cmd。在 Gray RC2 项目中新建对话，选择 CodeAgent，确认模型显示正常。仅发送一次“请只回复 GRAY-OK，不调用任何工具”。
4. 退出测试应用，等 Windows 输出 HOST。约 20 秒后在 WSL 按 Ctrl+C，等 STOPPED。只回传本轮 return-live-*.txt 两行和是否收到预期回复。遇到启动问题也按此收尾。不要提交配置或原始日志。

细节和非默认密钥路径见压缩包中的 README.txt。模拟上游输出 LOCAL，真实私有模型输出 LIVE。候选构建固定使用本机网关，不可用于正式发布。
