# #2076 RC4 多版本启动验证

先退出日常 Ora 和旧测试 Desktop。若上一轮的 WSL 网关仍在跑，在它自己的窗口按 Ctrl+C，等到 STOPPED。不要停止来源不明的程序。

从 Windows 盘的 ora-p3-testkit 仓库根目录打开 WSL，执行下列命令。它会解压到独立目录，保持当前分支和已有目录不变。

```bash
(
  set -eo pipefail
  git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-gray-sdk-rc4
  out=$(mktemp -d ./gray4-XXXXXX)
  git archive FETCH_HEAD Gray-2076-rc4.zip Gray-2076-rc4.sha256 Gray-2076-guide.md | tar -xf - -C "$out"
  cd "$out"
  echo '13c8bb049e01e6d1518bec5efb2678a77b0f43008e70560162ff5d736ab72844  Gray-2076-rc4.zip' | sha256sum -c -
  python3 -m zipfile -e Gray-2076-rc4.zip .
  wslpath -w "$PWD"
  bash verify.sh
)
```

## 验证步骤

- 使用已获准的测试环境和原 P45 解包密钥。需要 Windows x64、Windows Node 22 或更高、Deno、CodeAgentCLI、WSL 和 OpenSSL。默认读取 Windows 用户根目录中的 pa45-30.key 或 p45-30.key。自定义位置可在解压目录运行 `bash verify.sh 'C:/path/p45-30.key'`。请不要粘贴密钥内容。
- 运行的是此前的未签名隔离测试 Desktop 和 RC4 插件。若公司策略阻止启动，请保留错误分类并停止。测试只在 127.0.0.1:26430 提供一次性 HTTPS 策略，端口占用会停止。无需登录、导入插件或发送消息。测试不调用私有模型，不做账本核对。
- 程序会自动运行两次 Desktop。每次都在 %LOCALAPPDATA%\Ora2076GrayRC2 下建立各自的临时目录，内含测试配置、隔离的用户安装根、数据库和解包文件。它不会向实际 CLI 安装目录写入模拟版本，不改变用户 PATH。测试目录仅供本机使用，不要转发或再从中启动程序。
- 等待退出。请只回传解压目录中最新的 `return-multi-*.txt`，正常为三行。REVIEW 表示需要看摘要，脚本会返回非零退出码。无需上传日志、账号、路径或目录。若准备阶段未生成文件，只反馈终端的固定错误分类。

## 如何读三行结果

1. matrix 五位依次表示单版本直启并带 CA、跨目录新旧版本、旧 bin 与另一目录新版、同目录双版本、无安装。后四项应优先选择 codeagent.bat，且没有额外注入安装 CA。1 表示符合预期，0 表示不符，- 表示未取得证据。这五项由安装包中的插件在临时布局上发起请求，探针只记录首个启动候选，不执行临时文件。
2. BASE 使用系统安装与隔离的用户目录。预期与 RC3 相同，系统目录里有单个版本，pick=NATIVE、native 至少 1、model=1。若系统目录本身已经有多个版本，BASE 也可能走 PATH，此时会标为 REVIEW。
3. MULTI 在本轮空白 APPDATA 下放入两个零字节版本占位文件，迫使插件把选版交还 PATH。预期 pick=PATH、sdk 至少 1、acp=0、model=1。它验证现有启动器在该环境能否正常发现模型。未真实安装两个完整 CLI，不判定启动器最终选择的版本。

pick 来自同一插件在相同目录布局下单独截获的首个启动请求。native 是只读观测到的测试 Desktop 直接启动 codeagentcli.exe 的峰值个数，0 表示未采到，- 表示不可观测。bin 和 ca 仅报告布局、版本和安装证书是否存在。orax 和 iso 分别代表安装入口哈希一致、隔离插件与数据库存在。sdk、acp、srv、ready、disc 来自本轮日志，model=1 要求实际发现唯一的部门托管模型。若出现 pick=PATH 但 model=0 或 acp 大于零，说明选版与 SDK 可用性需要分别看。
