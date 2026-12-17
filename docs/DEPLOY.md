# Déploiement — serveur Kouak sur le LXC

## Cible

| | |
|---|---|
| Type | LXC Proxmox non privilégié, Ubuntu 24.04, 1 Go de RAM, x86_64 |
| IP interne | `10.10.20.26` |
| IP publique | `191.96.88.154` (NAT 1:1, bientôt active) |
| Accès | `ssh root@10.10.20.26`, par clé uniquement |
| Service | `kouak-server.service`, port **7676/tcp**, utilisateur système `kouak` |
| Données | `/var/lib/kouak/kouak.db` (SQLite, mode WAL) |
| Sauvegardes | `/var/lib/kouak/backups/` : une par jour à 4 h et une à chaque déploiement, les 14 dernières sont conservées |
| Config | `/etc/kouak/kouak.env` (`KOUAK_ADDR`, `KOUAK_DB`, `KOUAK_MOTD`) |

## Déployer

```sh
make deploy                         # = deploy/deploy.sh -> root@10.10.20.26
KOUAK_HOST=root@191.96.88.154 make deploy
```

Le script compile un binaire linux/amd64 statique, l'envoie, crée l'utilisateur et les dossiers au besoin, et installe les unités systemd. Il sauvegarde la base, redémarre le service, puis vérifie `/api/v1/version` **depuis ta machine**, ce qui valide aussi le pare-feu.

### Variante : paquet .deb

Sur un autre serveur Debian/Ubuntu, le paquet de la release suffit :

```sh
sudo apt install ./kouak-server_VERSION_amd64.deb   # binaire dans /usr/bin, unités systemd, user kouak
sudo nano /etc/kouak/kouak.env                      # conffile : conservé lors des mises à jour
sudo systemctl restart kouak-server
```

Le pare-feu (ufw, fail2ban) n'est pas géré par le paquet : appliquer le durcissement ci-dessous. Le LXC actuel reste déployé par `make deploy` (binaire dans `/opt/kouak`) ; ne pas mélanger les deux méthodes sur la même machine.

## Administration

```sh
ssh root@10.10.20.26
systemctl status kouak-server
journalctl -u kouak-server -f
systemctl start kouak-backup.service           # sauvegarde immédiate
sqlite3 /var/lib/kouak/kouak.db "SELECT username, score FROM users ORDER BY score DESC LIMIT 10;"
nano /etc/kouak/kouak.env && systemctl restart kouak-server   # changer le MOTD
```

Restaurer une sauvegarde :

```sh
systemctl stop kouak-server
cp /var/lib/kouak/backups/kouak-AAAAMMJJ-HHMMSS.db /var/lib/kouak/kouak.db
rm -f /var/lib/kouak/kouak.db-wal /var/lib/kouak/kouak.db-shm
chown kouak:kouak /var/lib/kouak/kouak.db && systemctl start kouak-server
```

## Durcissement appliqué (17/12/2026)

| Domaine | Mesure |
|---|---|
| SSH | `/etc/ssh/sshd_config.d/00-hardening.conf` : clé uniquement (`PasswordAuthentication no`, `AuthenticationMethods publickey`), root en `prohibit-password`, pas de X11, d'agent ni de forwarding TCP, `MaxAuthTries 3`, `LoginGraceTime 20` |
| Pare-feu | ufw : tout l'entrant refusé par défaut, `22/tcp` en `limit` (anti-bruteforce), `7676/tcp` ouvert, IPv4 et IPv6 |
| Bruteforce | fail2ban, jail `sshd` en mode aggressive : bannissement nftables d'1 h à 1 semaine (progressif) après 4 échecs en 10 min |
| Mises à jour | `unattended-upgrades` activé (correctifs de sécurité quotidiens), système à jour au 17/12/2026 |
| Réseau | `/etc/sysctl.d/90-kouak-hardening.conf` : syncookies, rp_filter, pas de redirects ni de source routing, log des paquets martiens |
| Service | utilisateur sans shell, `ProtectSystem=strict` (seul `/var/lib/kouak` est accessible en écriture), `PrivateTmp`, `PrivateDevices`, aucune capability, filtre syscall `@system-service`, `MemoryDenyWriteExecute`, `MemoryMax=512M`. Tout cela a été testé dans le LXC |
| Application | PBKDF2 sur les mots de passe, tokens stockés hashés, rate limit sur l'auth, corps limités à 64 Kio, timeouts HTTP, surnoms filtrés (contrôles et bidi) |

Les changements SSH et pare-feu ont été appliqués avec un **rollback automatique** (`systemd-run --on-active=180`), annulé seulement après avoir vérifié qu'une nouvelle connexion passait bien. Il faut garder ce réflexe pour toute modification future.

## Limites connues et pistes

- **HTTP en clair** : sans nom de domaine, pas de certificat Let's Encrypt. Les mots de passe et les tokens circulent donc en clair entre client et serveur. Pour un jeu entre amis, c'est acceptable, mais **les joueurs ne doivent pas réutiliser un mot de passe important**. Pistes :
  - un domaine, même gratuit (DuckDNS), avec Caddy en reverse proxy pour un TLS automatique ;
  - un certificat auto-signé épinglé dans le client ;
  - un VPN (WireGuard ou Tailscale) entre les joueurs.
- **SSH exposé** sur l'IP publique : il est protégé par clé, fail2ban et rate limit. Pour aller plus loin, on peut limiter `22/tcp` au réseau interne ou à un VPN : `ufw delete limit 22/tcp && ufw limit from 10.10.20.0/24 to any port 22 proto tcp`, **en gardant un accès console Proxmox au cas où**.
- Le pare-feu Proxmox (au niveau de l'hôte) n'est pas configuré depuis le conteneur. Il peut ajouter une deuxième couche de protection.
- Postfix écoute seulement sur `127.0.0.1:25`. Il n'est pas utile au jeu et pourrait être désinstallé.
