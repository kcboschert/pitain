#!/usr/bin/env bash
set -e

# Resolve the repo from this script's location, not the caller's cwd.
REPO_DIR="$(cd "$(dirname "$0")" >/dev/null 2>&1 && pwd)"
DEST_DIR="/usr/local/bin"

cd "$REPO_DIR"
go build -o pitain ./cmd/pitain

# sudo only when not running as root (containers often lack sudo).
SUDO=()
if [ "$(id -u)" -ne 0 ]; then
  SUDO=(sudo)
  "${SUDO[@]}" -v
fi

"${SUDO[@]}" mkdir -p "$DEST_DIR"

"${SUDO[@]}" tee "$DEST_DIR/pitain" <<EOF
#!/usr/bin/env bash
export PITAIN_DIR="$REPO_DIR"
exec "$REPO_DIR/pitain" "\$@"
EOF
"${SUDO[@]}" chmod +x "$DEST_DIR/pitain"

echo "Installed to $DEST_DIR/pitain"
