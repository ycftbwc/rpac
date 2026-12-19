#!/bin/sh
set -eu

REPO="ycftbwc/rpac"
VERSION="${RPAC_VERSION:-}"
INSTALL_DIR="${RPAC_INSTALL_DIR:-}"
DOWNLOAD_BASE="${RPAC_DOWNLOAD_BASE:-}"
NO_SETUP="${RPAC_NO_SETUP:-0}"
ENABLE_SHIMS=0
SYSTEM_INSTALL=0
UNINSTALL=0

usage() {
  cat <<'EOF'
Install rpac — cross-distro package manager syntax translator and shim.

Usage:
  install.sh [options]

Options:
  --version <ver>   Install a specific release tag (e.g. v1.0.0)
  --dir <path>      Install binary into <path>
  --system          Install binary into /usr/local/bin
  --shims           Also enable optional multicall PATH shims
  --no-setup        Skip configuring interactive shell hooks
  --uninstall       Remove shell hooks, user shims, and rpac binary
  -h, --help        Show this help message
EOF
}

while [ "$#" -gt 0 ]; do
  case "$1" in
    --version)
      shift
      [ "$#" -gt 0 ] || { printf 'rpac installer: --version requires a value\n' >&2; exit 2; }
      VERSION="$1"
      ;;
    --dir)
      shift
      [ "$#" -gt 0 ] || { printf 'rpac installer: --dir requires a value\n' >&2; exit 2; }
      INSTALL_DIR="$1"
      ;;
    --system)
      SYSTEM_INSTALL=1
      ;;
    --shims)
      ENABLE_SHIMS=1
      ;;
    --no-setup)
      NO_SETUP=1
      ;;
    --uninstall)
      UNINSTALL=1
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      printf 'rpac installer: unknown option %s\n' "$1" >&2
      usage >&2
      exit 2
      ;;
  esac
  shift
done

if [ -z "$INSTALL_DIR" ]; then
  if [ "$SYSTEM_INSTALL" -eq 1 ]; then
    INSTALL_DIR="/usr/local/bin"
  else
    INSTALL_DIR="${HOME}/.local/bin"
  fi
fi

if [ "$UNINSTALL" -eq 1 ]; then
  if [ -x "${INSTALL_DIR}/rpac" ]; then
    "${INSTALL_DIR}/rpac" uninstall || true
    rm -f "${INSTALL_DIR}/rpac"
    printf '[rpac] removed %s/rpac\n' "$INSTALL_DIR"
  elif command -v rpac >/dev/null 2>&1; then
    BIN_PATH="$(command -v rpac)"
    rpac uninstall || true
    rm -f "$BIN_PATH"
    printf '[rpac] removed %s\n' "$BIN_PATH"
  else
    printf '[rpac] rpac binary not found in %s\n' "$INSTALL_DIR"
  fi
  exit 0
fi

fetch_stdout() {
  url="$1"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- "$url"
  else
    printf 'rpac installer: requires curl or wget\n' >&2
    exit 1
  fi
}

fetch_file() {
  url="$1"
  dest="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL -o "$dest" "$url"
  elif command -v wget >/dev/null 2>&1; then
    wget -q -O "$dest" "$url"
  else
    printf 'rpac installer: requires curl or wget\n' >&2
    exit 1
  fi
}

detect_os() {
  u_os="$(uname -s)"
  case "$u_os" in
    Linux)   printf 'linux' ;;
    Darwin)  printf 'darwin' ;;
    FreeBSD) printf 'freebsd' ;;
    OpenBSD) printf 'openbsd' ;;
    NetBSD)  printf 'netbsd' ;;
    *)
      printf 'rpac installer: unsupported OS: %s\n' "$u_os" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  u_arch="$(uname -m)"
  case "$u_arch" in
    x86_64|amd64)     printf 'amd64' ;;
    aarch64|arm64)    printf 'arm64' ;;
    armv7l|armv7)     printf 'armv7' ;;
    i386|i486|i586|i686) printf '386' ;;
    riscv64)          printf 'riscv64' ;;
    *)
      printf 'rpac installer: unsupported architecture: %s\n' "$u_arch" >&2
      exit 1
      ;;
  esac
}

sha256_of() {
  file="$1"
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$file" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$file" | awk '{print $1}'
  elif command -v sha256 >/dev/null 2>&1; then
    sha256 -q "$file"
  else
    printf ''
  fi
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
ARCHIVE="rpac-${OS}-${ARCH}.tar.gz"

if [ -z "$DOWNLOAD_BASE" ]; then
  if [ -z "$VERSION" ]; then
    VERSION="$(fetch_stdout "https://api.github.com/repos/${REPO}/releases/latest" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
    if [ -z "$VERSION" ]; then
      printf 'rpac installer: failed to resolve latest release tag from GitHub\n' >&2
      exit 1
    fi
  fi
  DOWNLOAD_BASE="https://github.com/${REPO}/releases/download/${VERSION}"
fi

TMPDIR_RPAC="$(mktemp -d)"
cleanup() {
  rm -rf "$TMPDIR_RPAC"
}
trap cleanup EXIT INT TERM

printf '[rpac] downloading %s...\n' "${DOWNLOAD_BASE}/${ARCHIVE}"
fetch_file "${DOWNLOAD_BASE}/${ARCHIVE}" "${TMPDIR_RPAC}/${ARCHIVE}"
fetch_file "${DOWNLOAD_BASE}/SHA256SUMS.txt" "${TMPDIR_RPAC}/SHA256SUMS.txt"

EXPECTED="$(awk -v f="$ARCHIVE" '$2 == f || $2 == "*"f {print $1}' "${TMPDIR_RPAC}/SHA256SUMS.txt" | head -n 1)"
if [ -z "$EXPECTED" ]; then
  printf 'rpac installer: checksum entry for %s not found in SHA256SUMS.txt\n' "$ARCHIVE" >&2
  exit 1
fi

ACTUAL="$(sha256_of "${TMPDIR_RPAC}/${ARCHIVE}")"
if [ -n "$ACTUAL" ]; then
  if [ "$ACTUAL" != "$EXPECTED" ]; then
    printf 'rpac installer: SHA256 mismatch for %s (expected %s, got %s)\n' "$ARCHIVE" "$EXPECTED" "$ACTUAL" >&2
    exit 1
  fi
  printf '[rpac] verified SHA256 checksum\n'
else
  printf '[rpac] warning: no sha256 tool found; skipping checksum verification\n' >&2
fi

tar -xzf "${TMPDIR_RPAC}/${ARCHIVE}" -C "$TMPDIR_RPAC"
mkdir -p "$INSTALL_DIR"
cp "${TMPDIR_RPAC}/rpac" "${INSTALL_DIR}/rpac"
chmod 755 "${INSTALL_DIR}/rpac"
printf '[rpac] installed %s/rpac (%s)\n' "$INSTALL_DIR" "$("${INSTALL_DIR}/rpac" version)"

if [ "$NO_SETUP" != "1" ]; then
  if [ "$ENABLE_SHIMS" -eq 1 ]; then
    "${INSTALL_DIR}/rpac" setup --shims
  else
    "${INSTALL_DIR}/rpac" setup
  fi
fi

case ":${PATH}:" in
  *":${INSTALL_DIR}:"*) ;;
  *)
    printf '[rpac] note: add %s to your PATH:\n' "$INSTALL_DIR"
    # shellcheck disable=SC2016
    printf '  export PATH="%s:$PATH"\n' "$INSTALL_DIR"
    ;;
esac
