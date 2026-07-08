#!/bin/sh
# interlock installer.  Usage:
#   curl -fsSL https://raw.githubusercontent.com/Hex615/interlock/main/install.sh | sh
#
# Overridable via env: INTERLOCK_REPO, INTERLOCK_BIN_DIR, INTERLOCK_VERSION.
set -eu

REPO="${INTERLOCK_REPO:-Hex615/interlock}"
BIN_DIR="${INTERLOCK_BIN_DIR:-$HOME/.local/bin}"
VERSION="${INTERLOCK_VERSION:-latest}"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
arch=$(uname -m)
case "$arch" in
  x86_64 | amd64) arch=amd64 ;;
  arm64 | aarch64) arch=arm64 ;;
  *) echo "interlock: unsupported architecture: $arch" >&2; exit 1 ;;
esac
case "$os" in
  linux | darwin) ;;
  *) echo "interlock: unsupported OS: $os" >&2; exit 1 ;;
esac

asset="interlock-${os}-${arch}"
if [ "$VERSION" = "latest" ]; then
  url="https://github.com/${REPO}/releases/latest/download/${asset}"
else
  url="https://github.com/${REPO}/releases/download/${VERSION}/${asset}"
fi

mkdir -p "$BIN_DIR"
target="$BIN_DIR/interlock"

echo "interlock: downloading ${asset} (${VERSION})"
if command -v curl >/dev/null 2>&1; then
  curl -fsSL "$url" -o "$target"
elif command -v wget >/dev/null 2>&1; then
  wget -qO "$target" "$url"
else
  echo "interlock: need curl or wget to install" >&2
  exit 1
fi
chmod +x "$target"

echo "✓ installed interlock -> $target"
"$target" version || true

case ":$PATH:" in
  *":$BIN_DIR:"*) ;;
  *) echo; echo "  Add to your PATH:  export PATH=\"$BIN_DIR:\$PATH\"" ;;
esac
echo
echo "  Next:  cd your-repo && interlock init && interlock test"
