# 2076 灰度前验证 RC1

此包仅供获准的测试机使用，包含同一份候选 .orax 的自动验证和独立 Desktop 验证。请从 Windows 盘 ora-p3-testkit 根目录在 WSL 执行。不要提交密钥、登录、原始历史或详细回传。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-gray-sdk-rc1
  out=$(mktemp -d ./gray2076-XXXXXX)
  git archive FETCH_HEAD Gray-2076-rc1.zip Gray-2076-rc1.sha256 Gray-2076-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '4a9a74bd6ffbe12e948a149d9018955964279923b4d3200f4270c32c9d518476  Gray-2076-rc1.zip' | sha256sum -c -
  python3 -m zipfile -e Gray-2076-rc1.zip .
  wslpath -w "$PWD"
  explorer.exe "$(wslpath -w "$PWD")" || true
)
```

- 先关掉上次的本机网关。双击 `start.cmd`，自检通过后按 Y。沿用原测试解包密钥、父目录配置和 P45 公司测试登录。真实 W3 会产生用量，冷却约 3 分钟。回传 `return-2076-*.txt`。WSL 使用隔离测试数据库核对脱敏回放。
- 如需独立 Desktop 与真实私有网关验证，请读解压目录中的 README.txt。只用获准的测试端点。此步骤另生成 `return-live-*.txt`。
- 若有授权的旧测试会话副本，README.txt 另附可选只读检查。旧记录上声明的版本和账号字段不能单独证明原始归属。

请保持日常环境不变。此包固定使用本机验证地址，不用于生产。
