---
name: kouak-dev
description: Lance le serveur et le client Kouak en local et vérifie visuellement un changement (TUI ou CLI). À utiliser pour « lance le jeu », « teste ça en vrai », ou pour vérifier un écran après une modification de internal/tui.
---

# Boucle de dev Kouak

## 1. Vérifier que tout compile et que les tests passent

```sh
make check
```

## 2. Serveur local (en arrière-plan)

```sh
make build
mkdir -p .dev
./bin/kouak-server -addr 127.0.0.1:7677 -db .dev/kouak.db > .dev/server.log 2>&1 &
```

La base `.dev/kouak.db` est jetable : `rm -rf .dev` pour repartir de zéro.

## 3. Créer un joueur sans passer par la TUI

```sh
mkdir -p .dev/config/kouak .dev/cache
TOKEN=$(curl -s -X POST 127.0.0.1:7677/api/v1/auth/register \
  -d '{"username":"testeur","password":"coincoin"}' | python3 -c 'import sys,json;print(json.load(sys.stdin)["token"])')
printf '{"server":"http://127.0.0.1:7677","token":"%s","username":"testeur"}' "$TOKEN" > .dev/config/kouak/config.json
export XDG_CONFIG_HOME=$PWD/.dev/config XDG_CACHE_HOME=$PWD/.dev/cache
```

Pour donner des plumes au testeur, il faut écrire directement en base (uniquement en dev) :

```sh
sqlite3 .dev/kouak.db "UPDATE users SET plumes = 20000 WHERE username = 'testeur'"
```

## 4. Tester la CLI

```sh
./bin/kouak open && ./bin/kouak daily && ./bin/kouak feed && ./bin/kouak status
```

## 5. Tester la TUI comme un agent (tmux)

```sh
tmux new-session -d -s kq -x 120 -y 36 "XDG_CONFIG_HOME=$XDG_CONFIG_HOME XDG_CACHE_HOME=$XDG_CACHE_HOME ./bin/kouak"
sleep 1.5; tmux capture-pane -t kq -p           # nid
tmux send-keys -t kq 2; tmux send-keys -t kq Enter; sleep 3; tmux capture-pane -t kq -p   # ouverture d'un booster
tmux kill-session -t kq
```

Touches utiles : `1`-`7` pour les onglets, `Enter`, `Space`, `Left`/`Right`/`Up`/`Down`, `q` pour quitter. Vérifier au minimum ces trois points :
- aucune colonne ne déborde à 120 colonnes ;
- les blocs côte à côte restent alignés ;
- un texte coloré n'est jamais coupé, sinon on voit des séquences `\x1b` cassées.

## 6. Nettoyer

Arrêter **seulement** le serveur lancé à l'étape 2 (par son PID : `kill %1` ou `pkill -f "kouak-server -addr 127.0.0.1:7677"`), puis supprimer la session tmux.
