# D1+ 单机联调与 Linux 服务器交付

公司电脑上使用现有 WSL2 和原生程序。服务器上使用 Docker Compose。网关、SDK 插件、隔离版 Desktop 和数据库格式均沿用已验证的 D1。

## 公司机首次下载

先退出日常 Ora Desktop，上一轮联调若还在运行，按 Ctrl+C 等 STOPPED。用之前跑通 D1 的普通 WSL 账号，在 Windows 用户目录里的 ora-p3-testkit 仓库或任意子目录整段执行。无需 sudo、Docker 或重新跑压测。

```bash
cd "$(git rev-parse --show-toplevel)" &&
git -c http.version=HTTP/1.1 fetch --no-tags origin refs/heads/codex/2076-wsl-native-server-docker &&
out=$(mktemp -d ./d1plus-XXXXXX) &&
git show FETCH_HEAD:Deploy-2076-D1plus.zip > "$out/kit.zip" &&
cd "$out" &&
echo '811d2f391b67691e82cdef6214d21bde583e1da34b3c5e09af3da9fd5e55d642  kit.zip' | sha256sum -c - &&
python3 -m zipfile -e kit.zip . &&
wslpath -w "$PWD" &&
bash deploy.sh start
```

终端会打印新目录的 Windows 路径。记下此目录。只想导出服务器包时，把末行改成 `bash deploy.sh docker`。仅做离线演练时用 `bash deploy.sh local`，走模拟模型。需要原 P45 包密钥，脚本沿用 Windows 用户目录中的 pa45-30.key 或 p45-30.key。

## 公司机日常使用

1. 在新目录双击 **start-wsl.cmd**，或回到该目录执行 `bash deploy.sh start`。双击使用默认 WSL 发行版。若与 D1 所在发行版不同，在原发行版执行 Bash 命令。首次下载的末行已经启动，无需启动两次。
2. 只有已批准的 P45 私有 HTTP 测试配置仍适用时才输入 LIVE。HTTP 为明文，单轮最多 20 个上游请求，可能计费。保持 WSL 窗口打开。它会复用 D1 的隔离 PostgreSQL 库，启动原生网关和本机测试入口。仅供单人联调，使用模拟员工身份，端口只监听回环地址。
3. READY 后脚本会请求 Windows 打开隔离版 Desktop。若没有自动打开，双击同目录的 **desktop.cmd**。沿用 D1 单版本 CLI 1.2616.02、Node 22+、Deno 和原 P45 测试环境。不要在日常 Desktop 导入插件，不要登录个人账号或挂载实际项目。
4. 在 Gray RC2 测试项目选 CodeAgent 和托管模型，发一次“请只回复 GRAY-OK，不调用任何工具”。收到回复后等 WSL 出现 COLLECTED 和 usage=1/1/1/0 再退出 Desktop。若 30 秒仍未采集到，不要重复发请求。等 Windows 窗口显示 HOST 后在 WSL 按 Ctrl+C，等 STOPPED。只回传当前目录新生成的 return-2076D1-*.txt 和是否收到 GRAY-OK。
5. 跳过自动拉起可以用 `bash deploy.sh private`。端口占用时检查先前的验证窗口，等旧实例正常停止。不要强杀其他程序或删除数据库。

## Linux x86_64 服务器

在解包后的公司 WSL 目录执行以下命令。导出只解密和校验压缩包，无需在 WSL 安装 Docker，也不会启动模型或网关。

```bash
bash deploy.sh docker &&
wslpath -w "$HOME/Gateway-D1-Compose-amd64.tar.gz"
```

仅将输出的 tar.gz 经批准的内部渠道传到目标服务器的家目录。密钥、测试数据库、测试插件都留在原机。旧的 `bash deploy.sh export` 仍导出 systemd 版。服务器需有 Docker Engine、Compose 插件和管理员权限。先执行以下命令，校验、解包并创建配置模板。

```bash
cd "$HOME" &&
echo '839f2d876cebd7bfa9f6944a3c33edb5aeedac0e38b40226c98597738e1928bb  Gateway-D1-Compose-amd64.tar.gz' | sha256sum -c - &&
umask 077 &&
work=$(mktemp -d "$HOME/d1-compose-XXXXXX") &&
tar -xzf Gateway-D1-Compose-amd64.tar.gz -C "$work" &&
cd "$work/docker-d1" &&
sudo bash gateway.sh init &&
pwd &&
cat README.md
```

按包内 README.md 配置 PostgreSQL、可信员工 HTTPS 入口、证书、上游、拨测凭据和独占卷。无需联网拉镜像。配置后在同一目录运行以下命令。

```bash
sudo bash gateway.sh start-a
sudo bash gateway.sh status
```

从管理网核验就绪、拨测、路由、身份和账本后再接流量。备用实例按包内手册配置自己的卷。首批员工使用实际 HTTPS 入口构建的正式候选插件。WSL 回环入口与测试身份仅用于本机。
