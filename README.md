# ≈ KOUAK ≈

```
    www
    __
___( ^)>     Élève tes kouaks depuis ton terminal.
\ <_. )      Ouvre des boosters, nourris-les, fais-les monter de niveau,
 `---'       défie tes potes et grimpe au classement.
```

Kouak est un jeu de collection multijoueur **100 % terminal** : un client `kouak` (interface TUI) et un serveur `kouak-server` (API HTTP JSON + SQLite) que tu héberges toi-même.

## Installation du client

### Homebrew

```sh
brew tap MaxEntz/kouak https://github.com/MaxEntz/kouak
brew install kouak            # dernière version taguée
brew install --HEAD kouak     # version de main (avant la première release)
```

### Avec Go

```sh
go install github.com/MaxEntz/kouak/cmd/kouak@latest
```

### Depuis les sources

```sh
make build        # bin/kouak et bin/kouak-server
```

## Jouer

```sh
kouak server 191.96.88.154   # une IP suffit (port 7676 par défaut)
kouak                        # connexion / inscription, puis le jeu
```

| Commande | Effet |
|---|---|
| `kouak` | ouvre l'interface |
| `kouak server [ip[:port]]` | affiche ou change le serveur |
| `kouak status` | résumé du nid |
| `kouak daily` | récompense quotidienne |
| `kouak collect` | récolte les plumes |
| `kouak feed [nourriture]` | nourrit les kouaks affamés (défaut : graines) |
| `kouak open [mare\|etang\|ocean]` | ouvre un booster sans animation |
| `kouak prompt` | mini statut pour ton prompt shell |
| `kouak logout` | déconnexion |

### Ton kouak dans ton prompt

`kouak prompt` répond instantanément depuis un cache, rafraîchi en arrière-plan. Il affiche `<(^)` quand tout va bien, `<(T)` quand un kouak est triste, `miam?` quand l'un d'eux a faim, et `!` quand la récompense du jour t'attend.

```sh
# zsh (~/.zshrc)
setopt PROMPT_SUBST
PROMPT='$(kouak prompt) '$PROMPT

# bash (~/.bashrc)
PS1='$(kouak prompt) '$PS1
```

## Le jeu en bref

- **30 espèces** réparties en 6 raretés (Commun → Mythique), et une variante **shiny ✦** (1 chance sur 64).
- **Boosters** Mare, Étang et Océan, avec des cartes garanties et un système de **pity**. Le **Kouak du jour** a 3 fois plus de chances de tomber.
- **Doublons** : chaque doublon fait monter le niveau (jusqu'à 10) et débloque des effets (plumes, bulles, aura, cri de guerre, couronne d'or).
- **Nid** : de 3 à 5 kouaks y vivent et produisent des plumes. Ils ont **faim** et une **humeur**. Un kouak négligé devient triste, puis **boude** et ne produit plus rien.
- **Nourriture** : graines, petits pois, salade, vers, caviar… et le pain, pas cher mais mauvais pour eux.
- **Classements** : score, collection, trophées, série quotidienne.
- **Duels** asynchrones en 3 manches, avec des types élémentaires et des trophées.
- **Coucou** : visite le nid d'un ami pour remonter le moral de ses kouaks et gagner quelques plumes.
- **Succès**, **récompense quotidienne** avec série, et **fil de la mare** pour voir les belles prises des autres.

Toutes les règles et tous les chiffres sont dans [docs/GAME_DESIGN.md](docs/GAME_DESIGN.md).

## Héberger un serveur

```sh
kouak-server -addr :7676 -db /var/lib/kouak/kouak.db
```

Le déploiement sur le LXC (systemd sandboxé, pare-feu, sauvegardes) est décrit dans [docs/DEPLOY.md](docs/DEPLOY.md) : `make deploy`.

## Développement

```sh
make run-server   # serveur local sur 127.0.0.1:7677 (base dans .dev/)
make run-client   # client branché dessus, config isolée
make check        # gofmt + vet + tests
make sim          # simulation d'équilibrage
```

L'architecture et les conventions sont dans [AGENTS.md](AGENTS.md), l'API dans [docs/API.md](docs/API.md).
