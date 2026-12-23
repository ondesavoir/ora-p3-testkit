# P4.5 v3 / v3.1 在 WSL 里直接启动 Grafana

窗口 A 保持运行，等到 READY private 或 READY company。窗口 B 只负责监控。没有 Docker 也可以正常体验模型。以下示例用 v3.1，原 v3 的目录名改为 demo45v3。

## 只看终端

在窗口 B 进入 demo45v31 执行 `bash monitor.sh watch`，每 5 秒显示一次原始网关指标，Ctrl+C 结束。若更关心本次私有请求数、私有 Token、公司上报数、公司 Token 和缺失用量，运行 `watch -n 5 python3 -B play.py status`。也可以只运行一次 `python3 -B play.py status`。这三条命令都不启动 Grafana。

## 浏览器看 Grafana

在同一 WSL2 Ubuntu x86_64 发行版、同一普通用户的窗口 B 执行。需要 bash、curl、tar、sha256sum、python3、flock 和 openssl。使用已有的演示目录和窗口 A 生成的看板，不需要修改系统服务，不要使用 sudo。

```bash
cd /mnt/c/Users/你的Windows用户名/Desktop/ora-space/ora-p3-testkit
git fetch origin codex/p45-local-demo-v1 &&
git show FETCH_HEAD:monitor-native.sh > demo45v31/monitor-native.sh &&
git show FETCH_HEAD:monitor-native.sha256 | (cd demo45v31 && sha256sum -c -) &&
cd demo45v31 &&
bash monitor-native.sh
```

首次会在当前用户的 WSL 家目录下载并校验两份官方 Linux 包，解压到 ~/.local/share/ora-p45-models/native。之后只要在 demo45v31 运行 `bash monitor-native.sh`。使用独立的本机时序数据目录，不读取 Docker 中的历史监控数据。

等窗口 B 输出 READY 后，在 Windows 浏览器打开 [双模型大盘](http://127.0.0.1:26400/d/p45-models/)、[网关大盘](http://127.0.0.1:26400/d/dept-gateway/) 或 [Prometheus 目标](http://127.0.0.1:26490/targets)。服务仅监听 127.0.0.1，Grafana 允许本机匿名只读访问。切换模型时保持窗口 B 开着，窗口 A 重启期间采集会短暂中断。最后在 B 按 Ctrl+C 停止两个监控进程，不影响 A。

## WSL 无法下载时

可在公司允许的环境下载 [Grafana OSS 12.2.1 Linux amd64](https://dl.grafana.com/grafana/release/12.2.1/grafana_12.2.1_18655849634_linux_amd64.tar.gz) 和 [Prometheus 3.5.0 Linux amd64](https://github.com/prometheus/prometheus/releases/download/v3.5.0/prometheus-3.5.0.linux-amd64.tar.gz)，保留文件名和压缩格式。若文件在 Windows 下载目录，在 WSL 的 demo45v31 内执行下面的命令。脚本会核对两个 SHA-256，校验失败时拒绝启动。

```bash
downloads=/mnt/c/Users/你的Windows用户名/Downloads
mkdir -p ~/.cache/ora-p45-native
cp "$downloads/grafana_12.2.1_18655849634_linux_amd64.tar.gz" ~/.cache/ora-p45-native/
cp "$downloads/prometheus-3.5.0.linux-amd64.tar.gz" ~/.cache/ora-p45-native/
bash monitor-native.sh
```

若提示端口冲突，先确认是否已有监控实例。若监控启动失败，可在本机查看 ~/.local/share/ora-p45-models/native/logs/ 下的 prometheus.log 或 grafana-console.log。无需上传原始日志、配置或密钥。
