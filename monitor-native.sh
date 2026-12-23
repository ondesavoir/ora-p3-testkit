#!/usr/bin/env bash
# P4.5 v3/v3.1. Run in terminal B after terminal A says READY. Ctrl+C stops both children.
set -euo pipefail
umask 077
die() { echo "$*" >&2; exit 1; }
[[ $(id -u) != 0 && $(uname -sm) == 'Linux x86_64' ]] || die "Use a regular WSL Linux x86_64 user."
for tool in curl tar sha256sum python3 flock openssl; do command -v "$tool" >/dev/null || die "Missing: $tool"; done
base="$HOME/.local/share/ora-p45-models"
cache="$HOME/.cache/ora-p45-native"
root="$base/native"
[[ -f "$base/dashboards/models.json" && -f "$base/gateway.rules.yml" ]] || die "Start terminal A first (wait for READY)."
mkdir -p "$root" "$cache"
cd "$root"
exec 9>monitor.lock
flock -n 9 || die "Native monitor already running."
localget() { curl -fs --noproxy '*' --max-time 4 "http://127.0.0.1:$1"; }
localget 26431/metrics >/dev/null && localget 26435/metrics >/dev/null || die "Wait for terminal A to show READY private or READY company."
python3 - <<'PY'
import socket,sys
for port in (26400,26490):
    with socket.socket() as sock:
        sock.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
        try:sock.bind(('127.0.0.1',port))
        except OSError:sys.exit('Port already in use: '+str(port))
PY

unpack() {
    local url="$1" hash="$2" dir="$3" binary="$4" package name tmp
    name=$(basename "$url")
    package="$cache/$name"
    if [[ -x "$dir/$binary" && -f "$dir/.verified" && $(cat "$dir/.verified") == "$hash" ]]; then return; fi
    if [[ ! -f "$package" ]]; then
        echo "Downloading $name. For offline use, place the original archive in $cache."
        curl --proto '=https' -fLS --progress-bar --connect-timeout 20 --retry 2 --speed-limit 1024 --speed-time 90 "$url" -o "$package.part" ||
            die "Download failed. Copy this file from an approved source: $url"
        mv "$package.part" "$package"
    fi
    echo "$hash  $package" | sha256sum -c - || die "Checksum failed. Replace $package with the official file."
    [[ ! -e "$dir" ]] || die "Unexpected installation at $root/$dir"
    tmp=$(mktemp -d "$root/unpack-XXXXXXXX")
    tar -xzf "$package" -C "$tmp" --strip-components=1 --no-same-owner
    [[ -x "$tmp/$binary" ]] || die "Missing executable: $binary"
    echo "$hash" > "$tmp/.verified"
    mv "$tmp" "$dir"
}
unpack 'https://github.com/prometheus/prometheus/releases/download/v3.5.0/prometheus-3.5.0.linux-amd64.tar.gz' \
    e811827af26d822afb09a4f28314f61b618b12cff5369835a67f674d8b46f39a prom-3.5.0 prometheus
unpack 'https://dl.grafana.com/grafana/release/12.2.1/grafana_12.2.1_18655849634_linux_amd64.tar.gz' \
    2fe7f89a4a636c01d54ba0509e42d99eb8ab987f2d11e25cc5c55e6809016bf7 graf-12.2.1 bin/grafana
mkdir -p prom-data graf-data plugins logs provision/{datasources,dashboards}
cp "$base/gateway.rules.yml" gateway.rules.yml
cat >prom.yml <<'YAML'
global:
  scrape_interval: 5s
  evaluation_interval: 5s
rule_files: [gateway.rules.yml]
scrape_configs:
  - job_name: dept-gateway
    static_configs:
      - targets: ['127.0.0.1:26431']
  - job_name: p45-ledger
    static_configs:
      - targets: ['127.0.0.1:26435']
YAML
cat >provision/datasources/p45.yaml <<'YAML'
apiVersion: 1
datasources:
  - name: P45
    uid: p45prom
    type: prometheus
    access: proxy
    url: http://127.0.0.1:26490
    isDefault: true
YAML
cat >provision/dashboards/p45.yaml <<YAML
apiVersion: 1
providers:
  - name: P45
    type: file
    options:
      path: $base/dashboards
YAML

prom='' graf=''
cleanup() {
    trap - EXIT INT TERM HUP
    for p in "$graf" "$prom"; do
        if [[ -n "$p" ]]; then kill -TERM "$p" 2>/dev/null || true; fi
    done
    wait || true
    echo "Monitoring stopped. Terminal A is independent."
}
trap cleanup EXIT
trap 'exit 0' INT TERM HUP
./prom-3.5.0/prometheus --config.file="$root/prom.yml" --storage.tsdb.path="$root/prom-data" \
    --storage.tsdb.retention.time=1d --web.listen-address=127.0.0.1:26490 >logs/prometheus.log 2>&1 &
prom=$!
export GF_PATHS_DATA="$root/graf-data" GF_PATHS_LOGS="$root/logs" GF_PATHS_PLUGINS="$root/plugins"
export GF_PATHS_PROVISIONING="$root/provision" GF_SERVER_HTTP_ADDR=127.0.0.1 GF_SERVER_HTTP_PORT=26400
export GF_AUTH_ANONYMOUS_ENABLED=true GF_AUTH_ANONYMOUS_ORG_ROLE=Viewer GF_AUTH_DISABLE_LOGIN_FORM=true
export GF_ANALYTICS_REPORTING_ENABLED=false GF_ANALYTICS_CHECK_FOR_UPDATES=false GF_PLUGINS_PREINSTALL_DISABLED=true
GF_SECURITY_ADMIN_PASSWORD="$(openssl rand -hex 24)"
export GF_ANALYTICS_CHECK_FOR_PLUGIN_UPDATES=false GF_SECURITY_ADMIN_PASSWORD
export NO_PROXY=127.0.0.1,localhost no_proxy=127.0.0.1,localhost
./graf-12.2.1/bin/grafana server --homepath "$root/graf-12.2.1" >logs/grafana-console.log 2>&1 &
graf=$!
echo "Starting Grafana and Prometheus. Logs: $root/logs"
for i in {1..60}; do
    kill -0 "$graf" 2>/dev/null && kill -0 "$prom" 2>/dev/null || die "Startup failed. See $root/logs"
    if localget 26400/api/dashboards/uid/p45-models >/dev/null &&
       localget '26400/api/datasources/proxy/uid/p45prom/api/v1/query?query=up' | python3 -c 'import sys,json;sys.exit(not {"dept-gateway","p45-ledger"}.issubset({t["metric"]["job"] for t in json.load(sys.stdin)["data"]["result"] if t["value"][1]=="1"}))'; then
        echo "READY http://127.0.0.1:26400/d/p45-models/  http://127.0.0.1:26490/targets"
        echo "Keep terminal B open. Ctrl+C stops monitoring only."
        wait -n || true
        die "A monitoring process exited. See $root/logs"
    fi
    sleep 1
done
die "No dashboard or scrape. Inspect $root/logs and check terminal A."
