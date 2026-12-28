#!/bin/sh
# Launch the Go binary matching this system and CPU architecture.
set -eu

case "$(uname -s)" in
  Darwin) os=darwin ;;
  Linux)  os=linux ;;
  *)      echo "unsupported system" >&2; exit 1 ;;
esac

case "$(uname -m)" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *)            echo "unsupported architecture" >&2; exit 1 ;;
esac

dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
exec "$dir/file-size-$os-$arch" "$@"
