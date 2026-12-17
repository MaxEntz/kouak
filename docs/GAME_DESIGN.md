# Game design — Kouak

Ce document décrit les règles du jeu. **La source de vérité, ce sont les constantes de `internal/game/`** : si un chiffre change dans le code, il faut le changer ici aussi.

## Monnaie : les plumes ◆

On gagne des plumes avec la production du nid, la récompense quotidienne, les succès, les duels gagnés, les coucous et les doublons au niveau max. On les dépense en boosters, en nourriture et en agrandissements du nid.

Kit de départ : 250 plumes, 1 Booster Mare, 5 graines, et un Kouak Classique installé dans le nid.

## Raretés

| Rareté | Espèces | Score/niv. | Plumes/h (niv. 1) | Puissance | Points par doublon | Remboursement au max |
|---|---|---|---|---|---|---|
| Commun | 8 | 1 | 4 | 10 | 1 | 15 |
| Peu commun | 7 | 2 | 6 | 13 | 1 | 30 |
| Rare | 6 | 4 | 10 | 17 | 2 | 60 |
| Épique | 4 | 8 | 16 | 22 | 3 | 150 |
| Légendaire | 3 | 16 | 28 | 28 | 5 | 400 |
| Mythique | 2 | 32 | 50 | 36 | 8 | 1000 |

**Shiny ✦** : 1 chance sur 64 par carte. Un shiny produit ×1,5, gagne +10 % de puissance et +50 % de score. Obtenir un shiny d'une espèce déjà possédée la rend shiny définitivement.

## Boosters

| Booster | Prix | Cartes | Garantie dernière carte |
|---|---|---|---|
| Mare | 120 | 3 | — |
| Étang | 350 | 3 | Rare ou mieux |
| Océan | 1200 | 5 | Épique ou mieux |

Les poids par rareté sont dans `game.Boosters`. Le Booster est pris dans l'inventaire s'il y en a un, sinon il est payé en plumes.

- **Pity** : après 90 cartes sans Légendaire ni Mythique, la carte suivante est forcément Légendaire ou mieux.
- **Kouak du jour** : une espèce non mythique est tirée chaque jour (de façon déterministe, à partir de la date UTC). Elle a un poids ×3 au sein de sa rareté.
- Une nouvelle espèce s'installe automatiquement dans le premier emplacement libre du nid.

Taux observés (`make sim`), pity incluse : Mare ≈ 59 % C / 25 % U / 10 % R / 4 % É / 1,5 % L / 0,2 % M. Compléter le Kouakdex demande environ 330 Booster Mare.

## Niveaux et effets

Chaque doublon ajoute ses points (voir le tableau des raretés). Les seuils cumulés sont 1, 3, 6, 10, 15, 21, 28, 36, 45, ce qui fait 10 niveaux. Au niveau 10, un doublon est remboursé en plumes.

| Niveau | Effet |
|---|---|
| 2 | Plumes soyeuses : +15 % de production par niveau au-delà du 1 |
| 3 | Bulles : animation de bulles quand il est content |
| 5 | Aura : bordure de la couleur de sa rareté, art en gras |
| 7 | Cri de guerre : lance son cri dans le nid, +10 % en duel |
| 10 | Couronne d'or : couronne dorée, production ×1,2 |

## Nid, faim et humeur

- Le nid a 3 emplacements au départ. On peut l'agrandir à 4 (1500 ◆) puis à 5 (4000 ◆).
- Seuls les kouaks du nid ont des besoins et produisent. Ceux de la réserve dorment, et leurs besoins sont figés.
- La faim baisse de 3/h. L'humeur baisse de 2/h, et de 3/h de plus quand la faim passe sous 25.
- Le hors-ligne compte jusqu'à 72 h au maximum.

| Humeur | Condition | Production | Duel |
|---|---|---|---|
| Ravi | faim ≥ 70 et humeur ≥ 70 | ×1,25 | ×1,1 |
| Content | sinon | ×1 | ×1 |
| Triste | faim < 30 ou humeur < 35 | ×0,5 | ×0,85 |
| Boude | faim = 0 ou humeur ≤ 10 | **×0** | ×0,7 |

- **Câlin** : +15 d'humeur, une fois toutes les 15 min par kouak.
- **Nourrir** : c'est refusé si la faim dépasse 95. La nourriture est prise dans l'inventaire, sinon elle est achetée automatiquement.

| Nourriture | Prix | Faim | Humeur |
|---|---|---|---|
| Pain | 3 | +15 | **−8** |
| Graines | 8 | +20 | 0 |
| Ver de terre | 15 | +10 | +20 |
| Petits pois | 20 | +35 | +5 |
| Salade | 35 | +45 | +10 |
| Caviar de Mare | 150 | +100 | +50 |

Les plumes produites s'accumulent dans le nid. Il faut les **récolter** (`c` dans l'interface, ou `kouak collect`).

## Récompense quotidienne

Elle donne 100 ◆ + 20 ◆ par jour de série, plafonné à 7 jours (240 ◆ maximum), plus un Booster Mare offert tous les 7 jours de série. On peut la réclamer toutes les 20 h. Si on attend plus de 48 h, la série retombe à zéro.

## Duels

- 10 duels par jour. L'adversaire défend avec son kouak le plus puissant (celui du nid en priorité).
- Puissance = puissance de base × (1 + 0,12 × (niv − 1)) × humeur × shiny × cri.
- Chaque manche se joue en puissance × type × chance (0,75 à 1,25), au meilleur des 3 manches.
- Types (×1,3) : Eau > Feu > Plante > Eau ; Plante > Foudre ; Foudre > Eau ; Ombre ⇄ Cosmos.
- Trophées échangés : 20 + (trophées du perdant − trophées du gagnant) / 25, borné entre 5 et 40. Gagner en attaque rapporte 40 ◆. Le champion de l'attaquant, s'il vient du nid, perd 8 d'humeur.

## Social

- **Coucou** : une fois par jour et par joueur. Donne +10 d'humeur aux kouaks de son nid, et +10 ◆ pour toi.
- **Fil de la mare** : arrivées, tirages Légendaires et shiny, kouaks couronnés, duels, gros succès.
- **Classements** : score (Σ rareté × niveau, shiny ×1,5), collection (espèces distinctes), trophées, série.

## Succès

19 succès sont définis dans `game.Achievements`, avec des récompenses de 50 à 5000 ◆. Ils sont évalués après chaque action, dans `server.finish`.

## Pistes pour la suite

- Échanges entre joueurs, avec double validation.
- Événements temporaires : boosters à thème, espèces saisonnières.
- Expéditions : envoyer un kouak de la réserve chercher des objets.
- Fusion de doublons au niveau max en un objet cosmétique (chapeaux).
- Notifications dans le prompt quand quelqu'un te défie.
