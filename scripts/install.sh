#!/bin/sh
# Instalador do xClaude para Linux e macOS.
# Uso: curl -fsSL https://raw.githubusercontent.com/Arthur1010885/xclaude/main/scripts/install.sh | sh
set -e

REPO="Arthur1010885/xclaude"
BIN="xclaude"

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  linux) os=linux ;;
  darwin) os=darwin ;;
  *) echo "sistema não suportado: $os (baixe manualmente em https://github.com/$REPO/releases)"; exit 1 ;;
esac

arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  aarch64|arm64) arch=arm64 ;;
  *) echo "arquitetura não suportada: $arch"; exit 1 ;;
esac

url="https://github.com/$REPO/releases/latest/download/${BIN}-${os}-${arch}"
dir="${INSTALL_DIR:-/usr/local/bin}"
tmp=$(mktemp)

echo "→ baixando $url"
if command -v curl >/dev/null 2>&1; then
  curl -fL --progress-bar "$url" -o "$tmp"
else
  wget -q --show-progress "$url" -O "$tmp"
fi

chmod +x "$tmp"
if [ -w "$dir" ]; then
  mv "$tmp" "$dir/$BIN"
else
  echo "→ preciso de sudo para escrever em $dir"
  sudo mv "$tmp" "$dir/$BIN"
fi

echo "✓ xclaude instalado em $dir/$BIN"
echo "  próximo passo: rode 'xclaude setup' — ele instala o Ollama e baixa o modelo pra você"
