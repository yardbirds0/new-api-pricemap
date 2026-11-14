#!/usr/bin/env bash
set -euo pipefail

# PriceMap (new-api-pricemap) Linux / macOS 一键安装与服务配置脚本
# 用法:
#   bash install.sh [--systemd] [--dir /opt/pricemap] [--listen 0.0.0.0:8787] [--admin-user admin] [--admin-pass <密码>]

REPO="${PRICEMAP_REPO:-yardbirds0/new-api-pricemap}"
INSTALL_DIR="${PRICEMAP_INSTALL_DIR:-/opt/pricemap}"
LISTEN_ADDR="${PRICEMAP_LISTEN:-0.0.0.0:8787}"
ADMIN_USER="${PRICEMAP_ADMIN_USER:-admin}"
ADMIN_PASS="${PRICEMAP_ADMIN_PASS:-}"
SETUP_SYSTEMD=0

while [ $# -gt 0 ]; do
  case "$1" in
    --repo) REPO="$2"; shift 2 ;;
    --dir) INSTALL_DIR="$2"; shift 2 ;;
    --listen) LISTEN_ADDR="$2"; shift 2 ;;
    --admin-user) ADMIN_USER="$2"; shift 2 ;;
    --admin-pass) ADMIN_PASS="$2"; shift 2 ;;
    --systemd) SETUP_SYSTEMD=1; shift ;;
    *) echo "Unknown argument: $1" >&2; exit 1 ;;
  esac
done

if [ -z "$REPO" ]; then
  echo "请指定 GitHub 仓库，例如: PRICEMAP_REPO=yardbirds0/new-api-pricemap bash install.sh --systemd" >&2
  exit 1
fi

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"
case "$OS" in
  linux|darwin) ;;
  *) echo "不支持的操作系统: $OS" >&2; exit 1 ;;
esac
case "$ARCH" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "不支持的 CPU 架构: $ARCH" >&2; exit 1 ;;
esac

ARCHIVE="new-api-pricemap_${OS}_${ARCH}.tar.gz"
DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${ARCHIVE}"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "==> 正在下载 ${DOWNLOAD_URL} ..."
curl -fsSL "$DOWNLOAD_URL" -o "${TMP_DIR}/${ARCHIVE}"

echo "==> 正在解压至 ${INSTALL_DIR} ..."
mkdir -p "$INSTALL_DIR"
tar -xzf "${TMP_DIR}/${ARCHIVE}" -C "$TMP_DIR"
cp -rf "${TMP_DIR}/new-api-pricemap_${OS}_${ARCH}/"* "$INSTALL_DIR/"
chmod +x "${INSTALL_DIR}/pricemap"
mkdir -p "${INSTALL_DIR}/var"

if [ "$SETUP_SYSTEMD" -eq 1 ] && [ "$OS" = "linux" ] && command -v systemctl >/dev/null 2>&1; then
  ENV_FILE="/etc/pricemap/pricemap.env"
  mkdir -p /etc/pricemap
  GENERATED_PASS=0
  if [ -z "$ADMIN_PASS" ] && [ -f "$ENV_FILE" ]; then
    echo "==> 保留已有凭据配置文件: ${ENV_FILE}"
  else
    if [ -z "$ADMIN_PASS" ]; then
      ADMIN_PASS="$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom | head -c 16 || true)"
      GENERATED_PASS=1
    fi
    umask 077
    cat >"$ENV_FILE" <<ENVEOF
PRICEMAP_ADMIN_USER=${ADMIN_USER}
PRICEMAP_ADMIN_PASS=${ADMIN_PASS}
ENVEOF
    chmod 600 "$ENV_FILE"
  fi

  cat >/etc/systemd/system/pricemap.service <<EOF
[Unit]
Description=PriceMap (new-api-pricemap) Gateway Pricing Console
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=${INSTALL_DIR}
EnvironmentFile=${ENV_FILE}
Environment="GOMEMLIMIT=256MiB"
Environment="PRICEMAP_LISTEN=${LISTEN_ADDR}"
Environment="PRICEMAP_DATA_DIR=${INSTALL_DIR}/var"
Environment="PRICEMAP_WEB_DIR=${INSTALL_DIR}/web/dist"
Environment="PRICEMAP_SOURCES=${INSTALL_DIR}/data/source-recipes.json"
Environment="PRICEMAP_EXTENSION=${INSTALL_DIR}/agent/manager-tools.ts"
Environment="PRICEMAP_PI_COMMAND=${INSTALL_DIR}/agent/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js"
Environment="PRICEMAP_WEB_AUTH=true"
ExecStart=${INSTALL_DIR}/pricemap
Restart=on-failure
RestartSec=5
MemoryMax=384M

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable --now pricemap.service
  echo "==> systemd 服务已启动: systemctl status pricemap"
  echo "==> 管理员凭据配置文件: ${ENV_FILE} (账号: ${ADMIN_USER})"
  if [ "$GENERATED_PASS" -eq 1 ]; then
    echo "==> 已自动生成初始管理员密码（请查看 ${ENV_FILE} 或妥善保存）：${ADMIN_PASS}"
  fi
else
  echo "==> 安装完成，启动命令："
  echo "    cd ${INSTALL_DIR} && PRICEMAP_ADMIN_USER=${ADMIN_USER} PRICEMAP_ADMIN_PASS='<你的密码>' ./pricemap -listen ${LISTEN_ADDR} -pi ./agent/node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js"
fi
