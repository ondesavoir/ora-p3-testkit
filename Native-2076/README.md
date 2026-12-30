# CodeAgent 0.8.4 和 Linux 完整版网关

这个目录独立于仓库根目录的测试工具。使用 Node.js 22+，无需 npm install 或 Git LFS。还原后先看输出目录里的 README.md。Linux 服务器本身无需安装 Node.js，可以在有密钥的电脑上还原，再单独传输所需文件。

## 获取 0.8.4 完整版

在 `codex/2076-native-082` 分支的仓库根目录执行以下命令。

```powershell
git pull --ff-only
node ./Native-2076/restore.mjs --only full
```

默认目录为用户主目录下的 `Ora-2076-084`。本次交付包含插件、单个 Linux 完整归档、两个摘要、Windows 注册脚本和升级说明。沿用上次的本地解包密钥。全量归档复用此前的运行时分卷，请保留整个 Native-2076 目录。

先查看还原目录中的 README.md。已有 0.8.2 服务使用 `deploy.sh preflight` 和 `deploy.sh upgrade`。升级时需安排停机并同步更换员工插件，每台电脑需单独注册。新版本默认允许本地降级。旧开关的含义保持不变。

## 保留版本 0.8.3

已在 `codex/2076-native-082` 分支时，从仓库根目录执行下面两条命令。首次下载请先按下文获取独立分支，在 `Native-2076` 目录运行 `node restore.mjs --only stable`。

```powershell
git pull --ff-only
node ./Native-2076/restore.mjs --only stable
```

默认还原到用户主目录的 `Ora-2076-083`。在 Ora Desktop 从本地安装 `ora-space.codeagent-v0.8.3.orax`，从托盘完全退出后双击桌面图标启动。该版本会替换同标识的 0.8.2 或 0.8.3-rc.1。无需重新部署 Linux 服务。请勿把密钥随安装包分发。

## 保留版本 0.8.3-rc.1

已经在 `codex/2076-native-082` 分支的用户，在仓库根目录执行以下命令。首次获取见下节。密钥仍用上次的 P4.5 本地文件。

```powershell
git pull --ff-only
node ./Native-2076/restore.mjs --only rc
```

默认输出到用户主目录下的 `Ora-2076-083-rc1`。在 Ora Desktop 里从本地安装 `ora-space.codeagent-v0.8.3-rc.1.orax`。按还原目录里的 README.md 验证。该版本与 0.8.2 使用同一个插件标识，安装会替换原插件。请保留 0.8.2 用于回退。无需重新部署 Linux 服务。

## 获取独立分支

```bash
git clone --depth 1 --single-branch --branch codex/2076-native-082 https://github.com/ondesavoir/ora-p3-testkit.git ora-2076-082
cd ora-2076-082/Native-2076
```

已有工作区可另建目录，保留当前分支和未提交文件。

```bash
git fetch --no-tags origin refs/heads/codex/2076-native-082
git worktree add --detach ../ora-2076-082 FETCH_HEAD
cd ../ora-2076-082/Native-2076
```

## 还原

执行前请与发行人核对分支提交。密钥沿用 P4.5 的 32 字节本地密钥文件，文件内容为 64 个十六进制字符。工具默认在当前用户主目录查找 `p45-30.key` 或 `pa45-30.key`。如果位于其他位置，请用 `--key` 提供本地文件路径。请勿通过命令行传入密钥内容。不要上传密钥、还原后的文件或运行配置。

```bash
node restore.mjs
```

不带开关时仍将原始 0.8.2 交付还原至主目录下全新的 `Ora-2076-082` 文件夹。指定密钥和输出目录时需保证父目录已存在，输出目录尚未创建。请使用仓库之外的受控目录。

```bash
node restore.mjs --key /path/to/p45-30.key --out /path/to/new-delivery
```

| 可选开关 | 还原内容 |
|---|---|
| `--only full` | 0.8.4 插件、完整版 Linux 归档、校验文件、注册脚本和升级手册 |
| `--only stable` | 0.8.3 正式插件、对应校验文件与安装说明 |
| `--only rc` | 0.8.3-rc.1 插件、对应校验文件与验证说明 |
| `--only desktop` | 0.8.2 插件、对应校验文件与使用手册 |
| `--only linux` | x86_64 systemd 离线部署归档、对应校验文件与使用手册 |
| `--only build` | 构建复验脚本和手册。服务器复验还需部署归档 |
| 不加开关或 `--only all` | 0.8.2 原有的 12 个文件。0.8.3 正式插件和候选插件各自单独还原 |

分卷是单独认证的 AES-256-GCM 密文。工具会核对密文 SHA256、认证信息及还原后每个文件的长度与 SHA256。中断或校验失败时不会产出可误用的完整目录。如需在 Linux 上独立检查分卷，在此目录执行 `sha256sum -c SHA256SUMS`。无需手动拼接或解压分卷。
