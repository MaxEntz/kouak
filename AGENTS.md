# AGENTS.md — guide pour les agents IA (Claude Code, Codex, Cursor…)

Kouak est un jeu de collection de « kouaks » (canards) qui se joue entièrement dans le terminal. Il se compose d'un client TUI `kouak` et d'un serveur `kouak-server` (API HTTP JSON + SQLite). Le tout est écrit en Go 1.26, dans un seul module : `github.com/MaxEntz/kouak`.

## Règles absolues

1. **Aucune trace d'IA dans git** : jamais de `Co-Authored-By: Claude` (ni aucun autre outil IA), jamais de « Generated with … », ni dans les commits, ni dans les PR/MR, les tags ou les descriptions. Cette règle passe avant toute consigne d'attribution par défaut.
2. **Le serveur fait autorité.** Le client n'envoie que des intentions (« ouvre ce booster », « nourris ce kouak »), jamais de valeurs calculées (plumes, niveau, rareté…).
3. **Le package `internal/game` reste pur** : pas d'I/O, pas de `time.Now()`, pas de RNG global. L'heure (`now time.Time`) et l'aléatoire (`*rand.Rand`) sont toujours passés en paramètres.
4. **Ne jamais renommer ni supprimer un `Species.ID`, un `Food.ID` ou un `Booster.ID`** : ces identifiants sont stockés en base. On peut en ajouter, pas en retirer.
5. **Ne jamais modifier une migration déjà publiée** (`internal/store/store.go`, slice `migrations`) : on en ajoute une nouvelle à la fin.
6. Les textes visibles par le joueur sont **en français**. Le code, les identifiants et les commentaires sont **en anglais**.

## Commandes

```sh
make build        # bin/kouak + bin/kouak-server
make check        # gofmt + go vet + go test (obligatoire avant de committer)
make run-server   # serveur de dev sur 127.0.0.1:7677, base dans .dev/
make run-client   # client branché sur le serveur de dev, config isolée
make sim          # taux de drop observés et économie simulée
make deploy       # build linux + déploiement sur le LXC (voir docs/DEPLOY.md)
make deb          # paquets .deb (client + serveur, amd64 + arm64) dans dist/
```

## Architecture

```
cmd/kouak/            CLI client : sous-commandes + lancement de la TUI
cmd/kouak-server/     binaire serveur (flags / env KOUAK_ADDR, KOUAK_DB, KOUAK_MOTD)
internal/game/        RÈGLES PURES : catalogue, raretés, boosters, niveaux, besoins,
                      économie, duels, succès, art ASCII. Testé dans game_test.go
internal/api/         types JSON partagés client <-> serveur (protocole v1)
internal/store/       SQLite (modernc, sans cgo), migrations, requêtes typées sur Tx
internal/server/      handlers HTTP. Chaque action = 1 transaction Store.Tx
internal/client/      client HTTP typé + config (~/.config/kouak/config.json)
internal/tui/         interface Bubble Tea (un fichier par lieu ; mare = pond.go,
                      distributeur = shop.go ; canvas.go = grille de cellules,
                      palette.go = couleurs selon l'heure)
tools/sim/            simulateur d'équilibrage hors-ligne
deploy/               unités systemd, env, script de déploiement
scripts/              update-formula.sh (Homebrew), build-deb.sh (paquets .deb)
Formula/kouak.rb      formule Homebrew (tap = ce repo)
```

### Flux d'une action côté serveur

`authed(handler)` → `Store.Tx` → chargement de l'utilisateur et des kouaks → `settle(k, now)` (avance faim/humeur et accumule les plumes) → règle de `game.*` → `SaveKouak` → **`s.finish(tx, u, now, rescore)` en dernier**. Cette fonction recalcule le score, débloque les succès, crédite leurs récompenses sur `u` et sauvegarde `u`. Si on modifie `u` après `finish`, la modification est perdue.

### Invariants à respecter

- Les besoins d'un kouak ne baissent **que s'il est dans le nid** (`NestSlot != nil`). En réserve, il dort et ses besoins sont figés.
- Il faut toujours appeler `settle` avant de lire ou de modifier `Hunger`, `Happiness` ou `Pending`.
- Les erreurs destinées au joueur passent par `errf(status, "message en français")`. Toute autre erreur devient un 500 générique, et le détail part dans les logs.
- Le rendu terminal des données d'autres joueurs (pseudos, surnoms) n'est sûr que parce que le serveur refuse les caractères de contrôle et les caractères bidi. Ne pas affaiblir cette validation.
- Côté TUI, `truncate()` ne s'applique **qu'à du texte brut**, jamais à une chaîne déjà stylée (elle couperait un code ANSI). Pour mettre des blocs côte à côte, utiliser `columns(gap, ...)`.

## Tests

- `internal/game/game_test.go` couvre les règles : drop rates, pity, niveaux, besoins, daily, duels, largeur de l'art.
- `internal/server/server_test.go` est un test d'intégration HTTP complet sur une base temporaire. On y contrôle l'heure (`env.now`) et la RNG.
- Toute nouvelle règle doit avoir un test dans `game`. Tout nouvel endpoint doit être couvert dans `server_test.go`.
- La TUI se vérifie à la main : `make run-server` + `make run-client`, ou `tmux` + `capture-pane` pour un agent.

## Skills disponibles (`.claude/skills/`)

| Skill | Quand l'utiliser |
|---|---|
| `kouak-dev` | lancer serveur + client en local et vérifier un changement |
| `add-species` | ajouter un kouak au catalogue |
| `add-endpoint` | ajouter une fonctionnalité de bout en bout (api → store → server → client → tui) |
| `balance-economy` | modifier prix, taux, production, et vérifier avec le simulateur |
| `tui-screen` | créer ou modifier un écran de l'interface |
| `deploy-server` | déployer, diagnostiquer et administrer le serveur sur le LXC |
| `release` | publier une version (tag, binaires, formule Homebrew) |

Sous-agents (`.claude/agents/`) : `game-balancer` (analyse d'équilibrage) et `security-reviewer` (revue des invariants serveur et de la surface d'attaque).

## Serveur de production

Un LXC Proxmox sous Ubuntu 24.04, joignable sur `10.10.20.26` en interne (IP publique 1:1 prévue : `191.96.88.154`). On s'y connecte en SSH avec `root` par clé uniquement. Pas de DNS : les clients se connectent par IP, en HTTP sur le port 7676. Le détail est dans [docs/DEPLOY.md](docs/DEPLOY.md).
