---
name: balance-economy
description: Modifie l'équilibrage de Kouak (prix, taux de drop, pity, production, faim, récompenses, duels) et le valide avec le simulateur. À utiliser pour « c'est trop dur/facile », « change le prix de », « les légendaires tombent trop ».
---

# Équilibrer l'économie

## Où sont les chiffres

| Sujet | Fichier |
|---|---|
| Raretés : score, production, puissance, points de doublon, remboursement | `internal/game/rarity.go` |
| Boosters : prix, poids, garanties, pity, chance de shiny | `internal/game/booster.go` |
| Seuils de niveau, effets, multiplicateurs | `internal/game/level.go` |
| Faim, humeur, nourriture, câlins | `internal/game/needs.go` |
| Départ, nid, récompense quotidienne, social, duels | `internal/game/economy.go`, `duel.go` |
| Succès | `internal/game/achievements.go` |

## Méthode

1. Mesurer d'abord : `make sim` (ou `go run ./tools/sim -boosters 100000 -days 60`). Le simulateur affiche :
   - les taux de drop **observés**, pity incluse (qui peuvent différer des poids affichés) ;
   - le nombre de boosters nécessaires pour compléter le Kouakdex ;
   - l'économie d'un joueur assidu (3 communs nourris toutes les 6 h).
2. Changer **une seule variable à la fois**, puis relancer `make sim`.
3. Repères de design actuels :
   - un joueur assidu ouvre environ 3 à 4 Booster Mare par jour au début ;
   - le Kouakdex complet demande des mois, pas des jours ;
   - un kouak négligé pendant une journée devient triste, et boude au bout d'environ 33 h sans manger ;
   - la pity ne doit pas faire plus que doubler le taux de Légendaires affiché.
4. Si le scénario n'est pas couvert, étendre `tools/sim/main.go` (par exemple un joueur occasionnel ou des kouaks rares).
5. `go test ./internal/game` : certains tests dépendent des constantes, notamment `TestSettle`. S'il faut corriger un test, c'est uniquement parce que la règle a volontairement changé.
6. Reporter les nouveaux chiffres dans `docs/GAME_DESIGN.md`.

## Attention

- Les changements s'appliquent **rétroactivement** aux joueurs existants : production, besoins, niveaux recalculés au prochain doublon.
- Baisser une récompense déjà distribuée ne reprend rien. Baisser `levelThresholds` fait gagner des niveaux à des kouaks déjà possédés, mais seulement au prochain doublon.
- Le sous-agent `game-balancer` peut produire une analyse indépendante avant une grosse refonte.
