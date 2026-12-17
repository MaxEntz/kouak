#!/usr/bin/env bash
# Builds .deb packages from binaries already in dist/ (see `make dist`).
#
#   scripts/build-deb.sh v0.2.0          # -> dist/kouak_0.2.0_amd64.deb, ..._arm64.deb
#                                         #    dist/kouak-server_0.2.0_amd64.deb, ...
# Needs dpkg-deb (any Debian/Ubuntu, or the CI runner).
set -euo pipefail

TAG="${1:?usage: $0 vX.Y.Z}"
VERSION="${TAG#v}"
# dpkg versions must start with a digit: map "dev"/hashes to 0.0.0~<tag>.
[[ "$VERSION" =~ ^[0-9] ]] || VERSION="0.0.0~${VERSION//[^a-zA-Z0-9.+~]/}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DIST="$ROOT/dist"
MAINTAINER="${DEB_MAINTAINER:-Kouak <kouak@users.noreply.github.com>}"
HOMEPAGE="https://github.com/MaxEntz/kouak"

build() { # $1=package $2=arch $3=staging dir
  mkdir -p "$3/DEBIAN"
  local size
  size="$(du -sk "$3" | cut -f1)"
  sed -i.bak "s/^Installed-Size:.*/Installed-Size: $size/" "$3/DEBIAN/control" && rm -f "$3/DEBIAN/control.bak"
  dpkg-deb --root-owner-group --build "$3" "$DIST/${1}_${VERSION}_${2}.deb" >/dev/null
  echo "-> dist/${1}_${VERSION}_${2}.deb"
}

for arch in amd64 arm64; do
  # ---------- client ----------
  bin="$DIST/kouak-linux-$arch"
  if [ -f "$bin" ]; then
    st="$(mktemp -d)" && chmod 755 "$st"
    install -Dm755 "$bin" "$st/usr/bin/kouak"
    mkdir -p "$st/DEBIAN"
    cat > "$st/DEBIAN/control" <<EOF
Package: kouak
Version: $VERSION
Architecture: $arch
Maintainer: $MAINTAINER
Installed-Size: 0
Section: games
Priority: optional
Homepage: $HOMEPAGE
Description: élève tes kouaks depuis ton terminal
 Jeu de collection multijoueur dans le terminal : boosters, nid,
 nourriture, duels et classement. Se connecte à un kouak-server.
 Pour commencer : kouak server <ip>, puis kouak.
EOF
    build kouak "$arch" "$st"
    rm -rf "$st"
  fi

  # ---------- server ----------
  bin="$DIST/kouak-server-linux-$arch"
  if [ -f "$bin" ]; then
    st="$(mktemp -d)" && chmod 755 "$st"
    install -Dm755 "$bin" "$st/usr/bin/kouak-server"
    install -d "$st/lib/systemd/system" "$st/etc/kouak"
    sed 's#/opt/kouak/kouak-server#/usr/bin/kouak-server#' "$ROOT/deploy/kouak-server.service" \
      > "$st/lib/systemd/system/kouak-server.service"
    sed 's#/opt/kouak#/usr/bin#' "$ROOT/deploy/kouak-backup.service" > "$st/lib/systemd/system/kouak-backup.service"
    cp "$ROOT/deploy/kouak-backup.timer" "$st/lib/systemd/system/"
    install -m640 "$ROOT/deploy/kouak.env" "$st/etc/kouak/kouak.env"
    mkdir -p "$st/DEBIAN"
    cat > "$st/DEBIAN/control" <<EOF
Package: kouak-server
Version: $VERSION
Architecture: $arch
Maintainer: $MAINTAINER
Installed-Size: 0
Section: games
Priority: optional
Homepage: $HOMEPAGE
Recommends: sqlite3
Description: serveur du jeu Kouak
 API HTTP JSON + SQLite pour le jeu Kouak, avec service systemd
 sandboxé et sauvegarde quotidienne. Écoute sur le port 7676.
EOF
    echo "/etc/kouak/kouak.env" > "$st/DEBIAN/conffiles"
    cat > "$st/DEBIAN/postinst" <<'EOF'
#!/bin/sh
set -e
if [ "$1" = "configure" ]; then
  id kouak >/dev/null 2>&1 || useradd --system --home /var/lib/kouak --shell /usr/sbin/nologin kouak
  install -d -o kouak -g kouak -m 700 /var/lib/kouak /var/lib/kouak/backups
  chgrp kouak /etc/kouak/kouak.env
  if [ -d /run/systemd/system ]; then
    systemctl daemon-reload
    systemctl enable kouak-server.service kouak-backup.timer >/dev/null 2>&1 || true
    systemctl restart kouak-server.service || true
    systemctl start kouak-backup.timer || true
  fi
  echo "kouak-server écoute sur le port 7676 (config : /etc/kouak/kouak.env)."
  echo "Pense à ouvrir le port : ufw allow 7676/tcp"
fi
EOF
    cat > "$st/DEBIAN/prerm" <<'EOF'
#!/bin/sh
set -e
if [ -d /run/systemd/system ] && [ "$1" = "remove" ]; then
  systemctl disable --now kouak-server.service kouak-backup.timer >/dev/null 2>&1 || true
fi
EOF
    cat > "$st/DEBIAN/postrm" <<'EOF'
#!/bin/sh
set -e
[ -d /run/systemd/system ] && systemctl daemon-reload || true
# purge keeps the database on purpose: delete /var/lib/kouak by hand if wanted.
EOF
    chmod 755 "$st/DEBIAN/postinst" "$st/DEBIAN/prerm" "$st/DEBIAN/postrm"
    build kouak-server "$arch" "$st"
    rm -rf "$st"
  fi
done
