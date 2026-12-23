# P4.5 单人演示 v2 | 先做一轮，回传一个文件

**Windows 启动补丁 v2.1**　原 ZIP 的引导器只认 `Ora.exe`。安装文件名为 `ora-desktop.exe` 或 `Ora Desktop.exe` 时，首次解压后或遇到 ORA_PATH 时，在 WSL 测试仓库根目录执行以下命令。补丁只增加一个文件，WSL 服务和已安装的插件无需更新。

```bash
git fetch origin codex/p45-local-demo-v1 &&
git show FETCH_HEAD:guide-v2.1.mjs > demo45v2/guide-v2.1.mjs &&
echo '5efe66bf616576735dd32b88c80f2103154452f089ada39a285c27847bda23a2  demo45v2/guide-v2.1.mjs' | sha256sum -c -
```

校验成功后，第 3 步在 Windows PowerShell 中改用 `node .\guide-v2.1.mjs`，或在命令后加带引号的实际程序完整路径。第 2 步仍使用原来的 `guide.py`。若已用 `desktop.mjs` 打开测试窗口，请继续当前体验，退出后用 `node .\guide.mjs report` 填写问卷，下次启动再使用补丁。

第一轮只用模拟模型，约 5–10 分钟。准备现有的 Windows 测试账号、Ora Desktop、CodeAgent CLI、Node 22.20+、Deno 2.9.5、WSL2 Ubuntu 和原来的 pa45-30.key。电脑上要有之前 P3 的 PostgreSQL 工具或本机 PostgreSQL、Python 3.10+、python3-cryptography、OpenSSL。无需启动 Docker、输入真实账号或公司模型 Key。分支里的 P3 安装包、旧版 lab.cmd 以及 README.md 的进阶操作本轮都不用。

**已经用 v1 做过体验**：下面只做第 1 步。到第 3 步的 PowerShell 目录，执行 `node .\guide.mjs report`。按实际记得的现象回答，没做过选 0。跳到第 6 步。旧版没有自动采集，本次问卷不追溯旧日志。

## 1. WSL 获取同一个目录

打开 Ubuntu 终端。以下示例用 Windows 桌面下的 ora-space/ora-p3-testkit，替换自己的 Windows 用户名。若已按聊天命令下载并解压，直接做第 2 步。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit
git fetch origin codex/p45-local-demo-v1 &&
git show FETCH_HEAD:P45-guide-v2.zip > P45-guide-v2.zip &&
git show FETCH_HEAD:P45-guide-v2.sha256 | sha256sum -c - &&
python3 -m zipfile -e P45-guide-v2.zip demo45v2
```

看到 P45-guide-v2.zip: OK 后才往下走。不要切分支。若这里就报错，发回命令名和第一条已去掉路径的错误即可。

## 2. 同一个 WSL 窗口启动服务

先正常退出之前的测试 Desktop，若旧版 WSL 窗口仍在跑 lab.py up 或 live，在那个旧窗口按 Ctrl+C 等到 STOPPED。下列命令只需运行一次。

```bash
cd demo45v2
python3 -B guide.py "/mnt/c/Users/你的Windows用户名/pa45-30.key"
```

会依次检查依赖、启动服务、注入一次 504 做恢复与去重验证。**等到 WSL PASS 200 / 504 / 200**，仅显示 READY mock 时还不能继续。出现一次 504 正常。不要关窗口，也不要额外运行 lab.py test、fault、drill 或手工改数据库，否则会混入本轮账本。
若显示 STOP 并生成 return45-wsl-数字.json，就停在这里。只发这个文件，见第 6 步。若没有文件，发当前的步骤编号和最后一条去掉个人信息的错误。

## 3. 另开 Windows PowerShell

先保存日常工作。如果 Ora 正在运行，启动器会尝试读取路径，提示后正常退出 Ora，包括任务栏右下角托盘，再到 PowerShell 按回车。若没运行，会弹出文件选择框。选择实际安装目录中的 Ora.exe，不能选桌面快捷方式或安装程序。找不到时，可右击开始菜单内的 Ora，打开文件位置，在快捷方式属性的“目标”中查看。也可使用 `node .\guide.mjs "D:\实际安装目录\Ora.exe"`。

```powershell
cd "$HOME\Desktop\ora-space\ora-p3-testkit\demo45v2"
node .\guide.mjs
```

预期看到 READY mock HTTPS + Deno OK，随后弹出测试用 Ora。PowerShell 保持打开。若直接出现 JSON，请跳到第 6 步。如果要求个人登录、输入密钥、看到日常工作区或出现可切换模型的入口，请停止发送消息、正常退出，在问卷中选择对应现象。

## 4. 安装和体验

1. 在测试 Ora 中进入插件管理，找到从本地文件安装的入口。若已有同版本且已启用，无需重复安装。在文件选择框的“文件名”处粘贴 PowerShell 打印的完整 .orax 文件路径。默认位于 `%LOCALAPPDATA%\OraDemo2423\mock\ora-space.codeagent-v0.8.0-demo.2423.orax`。确认安装的是 CodeAgent 0.8.0-demo.2423。安装后若要求重启，请正常退出应用和托盘，回到原 PowerShell，看到提示后输入 R 回车。
2. 打开 PowerShell 打印的 workspace 目录，通常为 `%LOCALAPPDATA%\OraDemo2423\mock\workspace`。该目录有示例文件 rollup.mjs。不要打开日常项目，不导入历史会话，不切换账号，不批准工具命令。
3. 选择 CodeAgent，新建会话甲，检查模型选择器是否隐藏或不可切换。若一直显示“正在获取部门策略”，等约 30 秒，仍未恢复就退出并在问卷选择对应项。
4. 在甲发“只回复 OK”，等回复后新建乙，再发同一句。切回甲再发一次，切回乙再发一次。一共 4 次。记录是否每次都有 OK。模拟服务固定回复 OK，不用于评估模型能力。
5. 保持甲乙都在运行，尝试新建第三个会话丙。如延迟到第一次发送才启动，可发一次同样的消息。预期提示名额已满。若能找到停止会话的入口，停止甲后再新建会话并试发一次。不要删除会话或强杀进程。无法确认就选未测。
6. 正常退出测试 Ora，包括右下角托盘。回到原 PowerShell 窗口。若控制台已提前返回导致没有问卷，使用第 5 步的补填命令。

## 5. 回答问卷

看到“输入 R 重新启动”时直接按回车，按每个问题旁边的数字输入后再按回车。没有测试、没看到入口或不确定，一律选 0。只记录真实观察。会询问安装、模型锁定、四次回复、第三个名额和停止后的恢复。启动失败时自动生成失败报告，不必填完整问卷。

若关闭了 PowerShell 或忘了回答，在 WSL 仍运行时从第 3 步的目录执行 `node .\guide.mjs report`。该入口只填写问卷，不启动应用。选模拟环境，监控和恢复若没做就填 0。

## 6. 只回传一个文件

等终端打印“已生成”。在 PowerShell 运行

```powershell
cd "$HOME\Desktop\ora-space\ora-p3-testkit\demo45v2"
Get-ChildItem -File return45-*.json | Sort-Object LastWriteTime -Descending | Select-Object -First 1
explorer.exe .
```

按修改时间找本轮最新 return45-数字.json。WSL 启动失败时用 return45-wsl-数字.json。先打开核对，按公司允许的方式直接拖到当前对话输入框或点附件上传，发送即可。不要传到 GitHub。若不方便传文件，用下面的命令显示最新报告，复制从左大括号到右大括号的全部内容粘贴到当前对话。不要附带命令提示符或本机目录。

```powershell
Get-Content -Raw (Get-ChildItem -File return45-*.json | Sort-Object LastWriteTime -Descending | Select-Object -First 1).FullName
```

该报告只含固定选项、阶段、版本、时间、本轮 HTTP 状态和汇总数值，不上传任何东西。wsl-state.json 是中间状态，不用发。不发密钥、配置、账号、内部地址、截图、插件包、工作区或原始日志。公司电脑不允许传文件或复制时，只需按允许的方式转述“第几步 / 终端阶段 / 界面现象 / 哪项未测”。

## 7. 停止

确认报告已生成，回 WSL 按 Ctrl+C，等 STOPPED。后续要测试真实模型或监控才看 README.md 的进阶步骤。不要在本轮问卷期间混跑其他测试。
