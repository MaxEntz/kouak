#!/usr/bin/env bash
# Build kouak-server for Linux and deploy it to the LXC over SSH.
#
#   deploy/deploy.sh              # deploys to root@10.10.20.26
#   KOUAK_HOST=root@1.2.3.4 deploy/deploy.sh
#
# The script is idempotent: it creates the service user, directories and
# systemd unit if needed, keeps a backup of the database, then restarts.
set -euo pipefail

HOST="${KOUAK_HOST:-root@10.10.20.26}"
ARCH="${KOUAK_ARCH:-amd64}"
VERSION="$(git describe --tags --always --dirty 2>/dev/null || echo dev)"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="$(mktemp -d)"
trap 'rm -rf "$OUT"' EXIT

echo "==> build kouak-server $VERSION (linux/$ARCH)"
(cd "$ROOT" && CGO_ENABLED=0 GOOS=linux GOARCH="$ARCH" go build -trimpath \
  -ldflags "-s -w -X github.com/MaxEntz/kouak/internal/server.BuildVersion=$VERSION" \
  -o "$OUT/kouak-server" ./cmd/kouak-server)

echo "==> upload to $HOST"
scp -q "$OUT/kouak-server" "$HOST:/tmp/kouak-server.new"
scp -q "$ROOT/deploy/kouak-server.service" "$HOST:/tmp/kouak-server.service"
scp -q "$ROOT/deploy/kouak.env" "$HOST:/tmp/kouak.env"
scp -q "$ROOT/deploy/kouak-backup.service" "$ROOT/deploy/kouak-backup.timer" "$HOST:/tmp/"

echo "==> install"
ssh "$HOST" 'bash -s' <<'EOF'
set -euo pipefail
id kouak >/dev/null 2>&1 || useradd --system --home /var/lib/kouak --shell /usr/sbin/nologin kouak
install -d -o kouak -g kouak -m 700 /var/lib/kouak /var/lib/kouak/backups
install -d -m 755 /opt/kouak /etc/kouak
[ -f /etc/kouak/kouak.env ] || install -m 640 -g kouak /tmp/kouak.env /etc/kouak/kouak.env
install -m 644 /tmp/kouak-server.service /tmp/kouak-backup.service /tmp/kouak-backup.timer /etc/systemd/system/
if [ -f /var/lib/kouak/kouak.db ]; then
  sqlite3 /var/lib/kouak/kouak.db ".backup /var/lib/kouak/backups/kouak-$(date +%Y%m%d-%H%M%S).db" 2>/dev/null \
    || cp /var/lib/kouak/kouak.db "/var/lib/kouak/backups/kouak-$(date +%Y%m%d-%H%M%S).db"
  ls -1t /var/lib/kouak/backups/*.db | tail -n +15 | xargs -r rm --
  chown -R kouak:kouak /var/lib/kouak/backups
fi
install -m 755 /tmp/kouak-server.new /opt/kouak/kouak-server
rm -f /tmp/kouak-server.new /tmp/kouak-server.service /tmp/kouak.env /tmp/kouak-backup.*
systemctl daemon-reload
systemctl enable kouak-server >/dev/null 2>&1
systemctl enable --now kouak-backup.timer >/dev/null 2>&1
systemctl restart kouak-server
sleep 1
systemctl is-active kouak-server
EOF
echo "==> check from here (through the firewall)"
curl -fsS --max-time 5 "http://${HOST#*@}:7676/api/v1/version"; echo
echo "==> done"
