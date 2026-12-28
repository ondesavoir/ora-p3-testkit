# 在已安装的 Ora 中使用 WSL 本机网关

适用于此前已跑通 P45 与 D1 的同一台 Windows x64 电脑、同一用户和 Ubuntu WSL2。用正常安装的 Ora Desktop（以 v0.9.0 为基线）、可用的 Deno 和机器级单版本 CLI 1.2616.02。脚本不会启动或替换 Desktop。无需 Docker。

此包仅供本人在本机进行已授权项目的联调。Windows 与 WSL 通过本机 HTTPS 互通，WSL 到 P45 上游仍为明文 HTTP。提示、工具定义、代码上下文和工具结果可能传到该上游并计费。请核对项目和上下文的授权，避开密钥与无关目录。每次启动最多转发 20 个真实上游请求，包括辅助请求，多步骤任务可能消耗多次。到达上限时返回 HTTP 429。

## 第一次使用

1. 退出 Ora，包括托盘进程。先前的 D1 或 Pilot 联调窗口若还开着，在原窗口按 Ctrl+C，等 STOPPED。
2. 在 Windows 用户目录下的 ora-p3-testkit 仓库或任意子目录，用普通 WSL 用户执行下方命令。保留解压目录。已有 P45 包密钥以及已批准的本机上游配置会继续使用。

```bash
cd "$(git rev-parse --show-toplevel)" &&
git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-wsl-ora1 &&
out=$(mktemp -d ./ora-wsl-XXXXXX) &&
git show FETCH_HEAD:Ora-2076-WSL1.zip > "$out/kit.zip" &&
cd "$out" &&
echo '6c24a42784b1ff8be66097d63810e63e65ce48edd197513c10a56ff7a60adc58  kit.zip' | sha256sum -c - &&
python3 -m zipfile -e kit.zip . &&
bash gateway.sh start
```

3. 终端的 ORA PLUGIN 行是 Windows 可用的完整路径。只有在确认本次项目已获准使用该上游后才输入 LIVE。看到 READY LIVE 后保持窗口打开。仅需离线检查导入时，可将最后一行改为 `bash gateway.sh local`，模型只回复 OK。只取文件时用 `bash gateway.sh export`。
4. 从 Windows 开始菜单正常打开自己的 Ora。进入 **设置 → 插件 → 导入插件**，选择刚才输出的 **CodeAgent-WSL.orax**。确认本地包 **CodeAgent WSL** 已启用。根据 Ora 版本，导入入口可能在管理插件菜单。无需卸载 CodeAgent 或更改个人配置。若提示同版本已安装，直接使用已导入的 WSL 插件。
5. 点侧栏 **新建项目**，填写名称并选择项目文件夹，使用本机项目。不要选择本验证包目录。已有项目可以直接打开。先使用项目中的 **新建任务** 或 **新建会话**，Agent 选择 **CodeAgent WSL**，模型选择 **部门托管模型 (自动路由)**（dept/managed-auto）。普通 CodeAgent 和已有会话仍沿用自己的路径。需要独立工作树时再选择已有基础分支的 Git 仓库。
6. 建议首条任务为“只阅读项目根目录的 README，列出启动命令和测试命令，不修改文件，不执行命令。”若没有 README，换成一个明确获准读取的文件。确认工具权限时检查路径。随后可在这个会话中继续工作。

## 使用与退出

- 终端的 LIVE request 会随真实上游请求增加。model 的三项依次是聊天请求、实际向上游提交、成功响应。usage 的四项是上报批次、成功批次、接受记录、重复记录。只有策略请求增加时还不能证明模型实际经过网关。
- 最后一轮回复后留出约 30 秒上报时间。观察 usage 有无新增，完成任务并退出 Ora 后再在 WSL 按 Ctrl+C，等待 STOPPED。回传当前目录中本次生成的 return-2076WSL1-*.txt 即可。多轮 AGGREGATE 为总量观察，不保证每笔匹配。不要回传实际提示、凭据、代码或日志。
- 以后只需双击 **start-gateway.cmd**，或在该目录执行 `bash gateway.sh start`。双击使用默认 WSL 发行版。每次先开网关，确认 LIVE 并等待就绪，再启动正常安装的 Ora。不用反复导入。重启网关会更换本机证书和临时令牌，建议先退出 Ora。
- 看到 NO_POLICY 时检查是否选中 CodeAgent WSL、工作区是否在本机，以及是否在 READY 后启动了 Ora。端口 26430、26431、26433、26434 需要空闲。模型持续加载时优先核对单版本 CLI 和插件启用状态，不要向系统证书库安装测试 CA。
- 本地插件标识为 `ora-lab.codeagent-wsl`，与正式插件并存。网关只在本机监听，单独使用 WSL 的 ~/.local/share/ora-2076-wsl1。Windows 用户目录下的 .ora-2076-wsl/settings.json 只存本轮临时访问令牌和证书，正常退出后清理。原 .cac 的个人凭据不会写入该文件。插件仅为本机网关请求信任临时 CA。
- 本机入口按测试身份记账，拨测为模拟。此包不验证员工身份计费或 W3 自动回退。保留普通插件处理其他项目。停用时结束该插件的任务、关闭网关并在插件管理中停用 CodeAgent WSL，保留其会话数据。
