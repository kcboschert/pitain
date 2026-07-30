#!/usr/bin/env bash
set -e

DEST_DIR="/usr/local/bin"

while [[ "$#" -gt 0 ]]; do
  case $1 in
  *) echo "Unknown option: $1" ;;
  esac
  shift
done

sudo -v

sudo mkdir -p "$DEST_DIR"

BASE_DIR=$(pwd)
sudo tee "$DEST_DIR/pitain" <<EOF
#!/usr/bin/env bash
exec "$BASE_DIR/pitain" "\$@"
EOF
sudo chmod +x "$DEST_DIR/pitain"

echo "Installed to $DEST_DIR/pitain"
