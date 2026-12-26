# #2076 RC5 多版本启动与独占 SDK 会话

从 Windows 盘的 ora-p3-testkit 仓库根目录打开 WSL。退出日常 Ora 和上轮隔离 Desktop，若上轮测试网关仍占用 26430，请在原窗口按 Ctrl+C 等待退出。不要停止未知进程。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-gray-sdk-rc5
  out=$(mktemp -d ./gray5-XXXXXX)
  git archive FETCH_HEAD Gray-2076-rc5.zip Gray-2076-rc5.sha256 Gray-2076-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '27aa2936aebd5d7d159d1de842b0621e3d40e683b9e08bd146c73f49f8f307b2  Gray-2076-rc5.zip' | sha256sum -c -
  python3 -m zipfile -e Gray-2076-rc5.zip .
  wslpath -w "$PWD"
  bash verify.sh
)
```

## 本轮怎么跑

1. 在已获准的 Windows x64 测试环境运行。需要 WSL、OpenSSL、Windows Node 22 或以上、Deno 和 CodeAgentCLI。沿用 Windows 用户根目录中的 pa45-30.key 或 p45-30.key。自定义位置用 `bash verify.sh 'C:/path/p45-30.key'`。密钥只在本机读取。若公司策略阻止未签名测试 Desktop，请停止并反馈。
2. 程序自动运行三个隔离 Desktop，不手动装插件，不登录，不发送对话。它使用 127.0.0.1:26430 的临时 HTTPS 策略和模型目录，拒绝推理请求，不连接正式网关。BAT 对照在启动器提前退出时可能需要等待重试。让三个场景全部退出。
3. 只回传当前解压目录最新 `return-multi-*.txt` 的四行。REVIEW 时仍回传，勿上传日志、配置、路径、密钥或解压目录。若准备阶段提前停止，回传已生成的固定分类即可。
4. 如刚做过正常 CLI 升级，可说明这一点。若后续有计划内升级，可在升级前后各执行一次相同的验证，比较 installed。不要为测试手动改动实际安装目录或安装另一套 CLI。

## 结果如何判断

- 汇总 candidate=PASS 要求 BASE、MULTI 和五项矩阵通过。BAT 是单独对照，不计入候选结论。installed 的两项是本机标准安装目录可读的原生程序文件数、不同版本目录号数量，仅统计非空且非符号链接的文件，按实际路径去重。单次采样无法判断升级前后变化。cli 是本轮隔离环境可见的非空候选数，隔离用户目录可能看不到实际用户安装。
- BASE 使用本机系统安装与空白隔离用户目录。MULTI 在该轮隔离 APPDATA 加入两个空的版本文件作为冲突条件。测试不写入真实 CLI 目录，不更改用户 PATH。两个候选场景均使用未改写的 RC5 插件。只有一个候选时直接启动，存在多个候选时尝试由宿主运行 codeagent.bat --version，只有成功报告并唯一匹配安装目录时才直接启动，未匹配或冲突时回到 PATH。
- BAT 是单独标记的测试包，只跳过原生候选查找，使用同一隔离环境和原有 PATH 顺序，无版本占位。它检验启动器本身能否完成模型发现。CONTROL reason=MODEL_LIST 表示对照失败。MULTI 通过而 BAT 失败可证明该布局下原生路径有效，不能据此承诺所有安装器都兼容。
- bat、ver、hit、ca 是独立探针检查标准启动器、版本、唯一匹配及证书存在的结果。ACTIVE 来自插件成功选择的日志，PATH 是交回启动器，NATIVE 来自独立入口探针。native 是 Desktop 直接启动版本化或标准 bin 原生子进程的采样峰值，0 表示未采到，- 为不可观测。orax、iso 分别是入口哈希和隔离检查，model=1 要求 Desktop 实际发现唯一的托管模型。
- session=成功/原生服务启动数/退出数/版本查询数。Desktop 自动发现结束后，独立受限测试宿主使用同一安装入口执行 initialize 和 session/new，检查管理与会话服务同时存活，随后关闭。该检查仅运行已核对的原生程序和固定版本查询，不允许 PATH 上的未知程序或实际 BAT serve。BASE 单版本期望 1/2/2/0，MULTI 期望 1/2/2/2。BAT 对照不执行此项。会话创建不代表已有真实推理、身份或账单证据。
- matrix 五位依次覆盖单版本和证书、跨目录版本、旧 bin 混装、同目录多版本、无安装。矩阵不给启动器提供版本回应，核对未能确定唯一版本时仍交还 PATH，且不带旧安装证书。此处拦截启动请求，不运行占位文件。

本次仍使用 %LOCALAPPDATA%\Ora2076GrayRC2 下各自独立的 run 目录。仅用于本机测试，不要把解包后的插件或宿主用作日常版本。

## 运维附件

ops=1 表示独立运维附件 acceptance.zip 已在解压目录生成且哈希通过，无需为本轮 CLI 测试执行里面的任何命令。经授权的验收人员可以用 `python3 -m zipfile -e acceptance.zip acceptance` 单独解开，分别阅读 deploy/README.md 和 ledger/README.md。附件不包含生产地址、账单、真实凭据或自动发布步骤。
