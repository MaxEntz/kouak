---
name: deploy-server
description: Déploie kouak-server sur le LXC de production, le diagnostique (logs, statut, base) ou modifie sa configuration système (SSH, pare-feu, systemd) en sécurité. À utiliser pour « déploie », « le serveur ne répond plus », « regarde les logs », ou tout changement sur 10.10.20.26 / 191.96.88.154.
---

# Serveur de production

Toutes les références (IP, chemins, durcissement en place) sont dans `docs/DEPLOY.md`. Le lire avant d'agir.

## Déployer

```sh
make check && make deploy
```

Le script se termine par un appel à `/api/v1/version` depuis la machine locale. Si cet appel échoue alors que `systemctl is-active` affiche `active`, c'est un problème réseau ou pare-feu, pas un problème d'application.

## Diagnostiquer

```sh
ssh root@10.10.20.26 'systemctl status kouak-server --no-pager; journalctl -u kouak-server -n 50 --no-pager'
ssh root@10.10.20.26 'ufw status verbose; fail2ban-client status sshd; ss -tlnp'
curl -s http://10.10.20.26:7676/healthz
```

Pour lire la base en production, n'utiliser que des `SELECT`. Toute écriture se fait après une sauvegarde (`systemctl start kouak-backup.service`), et seulement si l'utilisateur la demande explicitement.

## Changer la config système : TOUJOURS avec un rollback automatique

Une erreur sur SSH ou sur le pare-feu coupe l'accès. Procédure obligatoire :

```sh
ssh root@10.10.20.26 '
  sshd -t                                   # (si SSH) valider la syntaxe
  systemd-run --unit=xxx-rollback --on-active=180 <commande qui annule le changement>
  <appliquer le changement>'
# puis depuis une NOUVELLE connexion :
ssh -o ConnectTimeout=8 root@10.10.20.26 'systemctl stop xxx-rollback.timer'
```

Si la nouvelle connexion échoue, il ne faut rien tenter d'autre : le rollback rétablit l'accès en 3 minutes.

## Règles

- Ne jamais réactiver l'authentification SSH par mot de passe, ni ouvrir un autre port sans que l'utilisateur l'ait demandé.
- L'unité systemd est durcie (`ProtectSystem=strict`…). Si le service a besoin d'écrire ailleurs que dans `/var/lib/kouak`, ajouter un `ReadWritePaths=` ciblé, jamais retirer la protection.
- Ne jamais copier la base de production sur la machine locale sans accord explicite : elle contient les hash de mots de passe.
- Après une mise à jour système, si `/var/run/reboot-required` existe, prévenir l'utilisateur avant de redémarrer, car tous les joueurs seront déconnectés.
