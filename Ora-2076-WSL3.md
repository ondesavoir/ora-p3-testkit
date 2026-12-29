# CodeAgent WSL3 使用手册

适用于已跑通 WSL2 的公司 Windows 单机，沿用 Ubuntu WSL、P45 包密钥、企业批准的私有 HTTP 模型和已安装的 Ora。无需 Docker。只在本机回环地址运行，不要开放端口。此包使用单机测试身份记账，未接入正式员工计费。

## 首次启动与升级

1. 先确认 Windows 的 CodeAgent CLI 已登录且账号有权使用公司 W3 的 GLM-5.3。不要在 WSL 中粘贴密钥或登录文件。
2. 完成手头的任务，退出 Ora（包括托盘），在旧网关窗口按 Ctrl+C，等到 `STOPPED`。无需卸载旧插件或手动清数据库。
3. 用原来的 WSL 用户进入 Windows 用户目录下的 ora-p3-testkit 仓库，任意子目录都可以。整段执行下列命令，默认先验证。首次只想正常使用，可把最后的 `verify` 换成 `start`。

```bash
cd "$(git rev-parse --show-toplevel)" &&
git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-wsl-ora3 &&
out=$(mktemp -d ./ora-wsl3-XXXXXX) &&
git show FETCH_HEAD:Ora-2076-WSL3.zip > "$out/kit.zip" &&
cd "$out" &&
echo '6fbee04fb7e50401a41cdaa04f7febe1f86b0177e3aedeeabb21c35602e069aa  kit.zip' | sha256sum -c - &&
python3 -m zipfile -e kit.zip . &&
wslpath -w "$PWD" &&
ORA_MONITOR_OFFLINE=1 bash gateway.sh verify
```

4. 记下打印的解压目录和 `ORA PLUGIN` 的 Windows 路径。确认费用和使用范围后输入 `LIVE`，等到 `READY LIVE`。本机默认复用 P45 的 Prometheus 3.5.0 和 Grafana 12.2.1。上面的命令只禁止额外下载监控程序，真实模型仍会联网。
5. 从开始菜单打开正常安装的 Ora，在插件管理中导入 `ORA PLUGIN` 指向的 **CodeAgent-WSL.orax**，确认 **CodeAgent WSL 0.8.1-wsl.2076.3** 已启用。保留官方 CodeAgent。旧 WSL 插件使用相同标识，需要更新一次。如果仍显示旧版本，退出 Ora 后重新打开，暂时保持网关运行。
6. 在项目中使用 **CodeAgent WSL → 部门托管模型（自动路由）**，新建会话。确认终端的 `v3/login/catalog`。旧的 WSL2 会话文件保留，WSL3 联网模式使用单独的插件数据目录，历史不会自动迁移。

## 真实降级验证

`verify` 专用于空白测试项目。不要用真实代码仓执行，不要同时发送其他会话。使用终端 `EMPTY PROJECT` 指定的新空目录创建本地项目。始终使用同一个新会话。

每次只把终端 `STEP n/3` **下一行的完整中文提示**复制到 Ora，发一次。每次生成的编号不同。等模型回复、终端出现下一条 STEP 再继续。

| 提示 | 预期行为 |
| --- | --- |
| STEP 1/3 | 真实私有模型回答 `ORA3_PRIVATE_…`，脚本等待私有用量到账 |
| STEP 2/3 | 脚本仅对带本轮标记且含工具定义的主请求返回一次测试 504。插件按既有策略降级，符合条件时自动重放一次。确认收到 `ORA3_W3_…`，不要自己重发 |
| STEP 3/3 | 第二步触发后等待至少 185 秒，且全局路由恢复 private，脚本才显示第三行提示。发送后确认收到 `ORA3_RETURN_…` |

三轮均要求模型只回复标记，不请求工具操作。如果发生工具活动或无法确认取消，插件仍按原规则阻止重放。正常业务、拨测和无本轮标记的请求不会被注入 504。验证的故障由脚本注入，W3 推理和私有模型首尾两轮在公司机发起真实请求。网关全局策略可一直是 private。

看到 `VERIFY PASS` 后退出 Ora，在网关窗口按 Ctrl+C，等到 `STOPPED`。若提示错误、已收到回复但超过一分钟未进入下一步且没有等回切的提示，保留现场，无需重发。检查 `POLICY`、`v3/login/catalog` 和 `why`，退出后同样可回传。中间阶段的 REVIEW 可能只是用量还未到齐，以停止后文件为准。

## 日常启动

验证结束后，在同一个解压目录执行下列命令。日常模式不注入故障。以后也可以双击 `start-gateway.cmd`（使用默认 WSL 发行版及原有监控查找顺序）。

```bash
ORA_MONITOR_OFFLINE=1 bash gateway.sh start
```

每次确认 `LIVE`，等 `READY LIVE` 再开 Ora。无需反复导入插件。保留网关窗口。最后一次回复后等约 30 秒让用量到账，退出 Ora，再按 Ctrl+C 停止并生成本轮摘要。再次启动网关前请退出 Ora，以刷新本机短期凭据。

- 真实模式支持统一降级与插件自主降级。不限制业务请求次数、拨测次数或运行时长。网关首输出超时 60 秒，插件首字节超时 65 秒，流式输出后的空闲超时仍为 25 秒和 30 秒。上游自身限流仍然有效。
- 真实拨测在启动时立即发出，此后每 20 秒一次，空闲也约 180 次/小时，可能持续计费。本机临时证书有效期仍为 2 天，连续运行请在到期前退出 Ora、重启网关，再打开 Ora。
- 监控数据和看板复用 WSL2 独立目录，P45 程序文件只读复用。可以访问 [Grafana SLA](http://127.0.0.1:3000/d/ora-wsl-sla/)、[Prometheus 抓取](http://127.0.0.1:9090/targets) 和 [告警](http://127.0.0.1:9090/alerts)。原看板分位数为估算值，30 秒以上的首输出延迟应结合 `ttft60` 和账本判断。
- 仅导出插件可执行 `bash gateway.sh export`。本地模拟执行 `ORA_MONITOR_OFFLINE=1 bash gateway.sh local`，不启用个人登录继承、不调用真实模型，监控与真实模式分开。

## 登录和数据范围

确认 LIVE 后，Windows 插件从 `%USERPROFILE%\.cac\.credentials.json` 单向同步 CodeAgent 登录到插件托管目录，用于公司 W3，保留较新的续期，不写回个人 CLI 目录。登录副本保存在 Windows 插件数据目录内，不发送给 WSL 网关，不装进回传文件。仅在授权的个人电脑使用。若更换账号，请先退出 Ora 并确认 Windows CLI 当前登录用户，再启动网关和 Ora，新建会话。

WSL 网关密钥仍通过原 P45 本机配置使用，不读取个人 CLI 的私有模型配置。WSL 到 P45 私有模型使用明文 HTTP，可能包含密钥、提示词、上下文与工具结果。自动降级时项目上下文可能发往 W3。只对获准使用两类模型的内容确认 LIVE。

## 只回传两行

停止后在解压目录执行下列命令，贴两行摘要，并说明三轮是否分别收到了对应标记。不要发送原始日志、路径、配置或账号。

```bash
cat "$(ls -t return-2076WSL3-*.txt | head -n 1)"
```

- `v3/login/catalog=1/1/1` 表示识别到新版插件、托管登录含账号、最近一次 SDK 模型清单包含目标 W3。0 表示未满足，短横线表示未观测。登录文件和模型列表本身不能证明在线调用成功。
- `inj/504=1/1` 代表一次注入及一条 504。 `fb=1/1/1/0/0/0` 在验证模式依次表示私有故障、启动降级、自动重放、阻止重放、拒绝降级和切换失败的次数。日常模式沿用 WSL2 的四项统计。
- `path=PWP` 或 `PpWP` 代表私有、W3、私有。小写 p 是故障取消时的零增量记录。 `same=1` 表示同一会话。 `tags=111` 表示三个标记均命中。
- `tokens=G/P/W` 依次是网关私有、插件私有、插件 W3。 `selected=G+W`，私有用量不重复相加。 `match` 两个字符分别表示首轮和回切，E 为各分量相等，F 为合并推理后相等。 `extra` 表示两笔匹配主请求以外的成功请求数及用量。 `miss/exp` 的 1/1 是注入故障预期缺少一笔用量。PASS 说明本机账本与事件符合预期，不包含供应商账单核对或对回复正文的检查。
- `ttft60` 表示本次首输出超时次数。 `switchErr` 中 MISSING 表示指定模型未列出，TIMEOUT 表示切换超时，UNAPPLIED 表示没有应用，ERROR 表示其他切换错误。
- `MON live prom/graf/dash/rules/scrape=1/1/1/1/1` 表示监控、导入和采集正常，`src=P45/P45` 表示两项均复用已有安装。
