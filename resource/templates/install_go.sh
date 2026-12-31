#!/bin/bash
set -euo pipefail

GO_VERSION="go${1:-1.25.1}"
target=/usr/local/go
profile=/etc/profile

fail() {
    echo "$*" >&2
    exit 1
}

as_root() {
    if (( EUID == 0 )); then
        "$@"
    else
        sudo "$@"
    fi
}

verify_go() {
    local version
    version=$(GOROOT="$1" GOTOOLCHAIN=local "$1/bin/go" version) || fail "无法运行 $1/bin/go"
    [[ "$version" == "go version $GO_VERSION "* ]] || fail "期望 $GO_VERSION，实际为 $version"
}

arch=$(uname -m)
case "$arch" in
    x86_64)         GO_ARCH=amd64 ;;
    aarch64|arm64)  GO_ARCH=arm64 ;;
    armv7l|armv6l)  GO_ARCH=armv6l ;;
    *) fail "不支持的架构: $arch" ;;
esac

archive=$(mktemp)
work=
switching=false

cleanup() {
    trap '' INT TERM HUP
    rm -f "$archive" || echo "无法清理安装包 $archive" >&2
    [[ -n "$work" ]] || return 0
    if $switching; then
        # 临时目录中的 go 已移走，说明新版已就位。先移回，再恢复旧版。
        if [[ ! -e "$work/go" ]]; then
            as_root mv "$target" "$work/go" || fail "撤回新版失败，已保留 $work"
        fi
        if [[ -e "$work/previous" || -L "$work/previous" ]]; then
            as_root mv "$work/previous" "$target" || fail "恢复失败，旧版保留在 $work/previous"
            echo "已恢复旧版 Go" >&2
        fi
    fi
    as_root rm -rf "$work" || echo "无法清理临时目录 $work" >&2
}
trap cleanup EXIT
trap 'exit 1' INT TERM HUP

url="https://dl.google.com/go/$GO_VERSION.linux-$GO_ARCH.tar.gz"
echo "下载 $url"
wget -O "$archive" "$url" || fail "下载 Go 失败"

# 与目标同一文件系统，切换只需重命名。允许当前用户执行预检。
work=$(as_root mktemp -d "$target.install.XXXXXXXX")
as_root chmod 711 "$work"
as_root tar -C "$work" -xzf "$archive" || fail "解压 Go 失败"
verify_go "$work/go"

switching=true
if [[ -e "$target" || -L "$target" ]]; then
    as_root mv "$target" "$work/previous"
fi
as_root mv "$work/go" "$target"
verify_go "$target"

path_line="export PATH=\$PATH:$target/bin"
if [[ -e "$profile" ]] && grep -Fxq "$path_line" "$profile"; then
    echo "PATH 已配置"
elif [[ $? == 1 ]]; then
    printf '\n%s\n' "$path_line" | as_root tee -a "$profile" >/dev/null || fail "配置 PATH 失败: $profile"
else
    fail "无法读取 $profile"
fi
switching=false
echo "Go $GO_VERSION 安装成功！"
