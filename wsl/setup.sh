#!/usr/bin/env bash
set -euo pipefail
umask 077
export PATH="$HOME/.local/bin:/usr/local/go/bin:$PATH"
root="$HOME/.local/share/ora-p3-lab"
rev=2ed9e7f6a1676d527a997b795fdc64391ddf1aa4
fail(){ echo "SETUP FAIL $1" >&2; exit 1; }
[[ $EUID != 0 ]] || fail NORMAL_USER_REQUIRED
for tool in git go python3 openssl findmnt tar; do command -v "$tool" >/dev/null || fail "MISSING_$tool"; done
python3 -c 'import sys;sys.exit(sys.version_info < (3,10))' || fail PYTHON_3_10
mkdir -p "$root"
[[ ! -L "$root" && -O "$root" ]] || fail LAB_OWNER
chmod 700 "$root"
[[ $(findmnt -T "$root" -no FSTYPE) == ext4 ]] || fail EXT4_REQUIRED
[[ ! -e "$root/pid" && ! -e "$root/pg/postmaster.pid" ]] || fail STOP_LAB_FIRST
for tool in initdb pg_ctl; do
  [[ -x "$root/pgbin/$tool" ]] || command -v "$tool" >/dev/null || compgen -G "/usr/lib/postgresql/*/bin/$tool" >/dev/null || fail MISSING_POSTGRESQL
done
command -v psql >/dev/null || [[ -e "$root/libpq.so.5" ]] || fail MISSING_POSTGRESQL_CLIENT
echo "ENV PASS ext4=1"
work=$(mktemp -d "$root/build.XXXXXXXX")
trap 'cd "$root"; rm -rf -- "$work"' EXIT
repo=${1:-"$root/source"}
if [[ $# == 0 ]]; then
  if [[ ! -d "$repo/.git" ]]; then
    git clone --no-checkout https://github.com/ora-space/dept-llm-gateway.git "$repo" || fail PRIVATE_CLONE
  elif ! git -C "$repo" cat-file -e "$rev^{commit}" 2>/dev/null; then
    git -C "$repo" fetch origin main || fail PRIVATE_FETCH
  fi
fi
git -C "$repo" archive "$rev" | tar -x -C "$work" || fail PINNED_SOURCE
cd "$work"
export GOWORK=off
go version
go build -mod=readonly -trimpath -o lab-gateway ./cmd/gateway || fail BUILD
mv -fT lab-gateway "$root/gateway"
echo "$rev" > "$root/gateway.revision"
echo "SETUP PASS gateway=${rev:0:7}"
