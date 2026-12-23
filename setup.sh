#!/usr/bin/env bash
# Checks for Go 1.21+, offers to download it into ./.tools if missing, then builds.
# Usage: ./setup.sh [--yes]     (--yes downloads without asking)
set -euo pipefail
cd "$(dirname "$0")"
export PATH="$PWD/.tools/go/bin:$PATH:/usr/local/go/bin"

go_ok() {
  command -v go >/dev/null 2>&1 || return 1
  local v major minor
  v=$(go env GOVERSION 2>/dev/null) || return 1
  v=${v#go}; major=${v%%.*}; minor=${v#*.}; minor=${minor%%[!0-9]*}
  [[ $major =~ ^[0-9]+$ && $minor =~ ^[0-9]+$ ]] || return 1
  (( major > 1 || minor >= 21 ))
}

install_go() {
  local os arch version file base want got
  case "$(uname -s)" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) echo "Install Go from https://go.dev/dl/ (on Windows, use setup.bat)."; exit 1 ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) echo "Unsupported CPU. Install Go from https://go.dev/dl/"; exit 1 ;;
  esac
  for tool in curl tar; do
    command -v "$tool" >/dev/null || { echo "Missing '$tool'. Install it and run setup again."; exit 1; }
  done

  base=https://dl.google.com/go
  version=$(curl -fsSL "https://go.dev/VERSION?m=text" | head -n 1)
  file="$version.$os-$arch.tar.gz"
  mkdir -p .tools
  echo "Downloading $file ..."
  curl -fL --progress-bar -o ".tools/$file" "$base/$file"

  want=$(curl -fsSL "$base/$file.sha256" | cut -c1-64)
  if command -v sha256sum >/dev/null; then
    got=$(sha256sum ".tools/$file" | cut -c1-64)
  else
    got=$(shasum -a 256 ".tools/$file" | cut -c1-64)
  fi
  if [[ $want != "$got" ]]; then
    rm -f ".tools/$file"
    echo "Checksum mismatch, download removed. Try again."; exit 1
  fi
  rm -rf .tools/go
  tar -xzf ".tools/$file" -C .tools
  rm -f ".tools/$file"
  hash -r
}

echo "Checking for Go 1.21 or later..."
if ! go_ok; then
  echo "Not found, or too old."
  if [[ ${1:-} != --yes ]]; then
    read -r -p "Download Go into this folder (.tools)? [y/N] " reply || reply=n
    [[ $reply == [yY]* ]] || { echo "Install it from https://go.dev/dl/ and run setup again."; exit 1; }
  fi
  install_go
  go_ok || { echo "Go still isn't working. Install it from https://go.dev/dl/"; exit 1; }
fi
echo "OK: $(go version)"

[[ -f training.txt ]] && echo "OK: training.txt found" || echo "Note: no training.txt here. See README.md for the format."

echo "Building..."
go build -o txt2gguf .
echo "Setup complete. Next: ./run.sh"
