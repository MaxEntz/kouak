---
name: add-species
description: Ajoute une nouvelle espèce de kouak au catalogue (nom, rareté, élément, art ASCII, cri), en gardant l'équilibrage et les tests verts. À utiliser pour « ajoute un kouak X », « nouveau canard », ou des espèces saisonnières.
---

# Ajouter une espèce

Tout se passe dans `internal/game/species.go`, slice `Catalog`.

## Règles

- `ID` : un slug ASCII en minuscules, **unique et définitif**, car il est stocké en base. Ne jamais renommer ni supprimer un ID existant.
- On insère l'espèce dans le bloc de sa rareté : l'ordre du catalogue est celui du Kouakdex.
- `Element` doit faire partie de `eau|feu|plante|foudre|ombre|cosmos` (voir `element.go`). Il faut garder un mélange d'éléments au sein de chaque rareté.
- `Eye` est un seul caractère ASCII. `Hat` est une ligne ASCII de 12 caractères au plus, dessinée au-dessus de la tête : la tête commence à la colonne 4, donc on préfixe la ligne de 3 ou 4 espaces. **Pas d'emoji ni de caractères larges**, ils cassent l'alignement.
- `Color` est un hex lisible sur fond sombre comme sur fond clair.
- `Desc` et `Cry` sont en français, avec humour. Le cri s'affiche dans une carte de 16 colonnes : au-delà de 12 caractères environ, il est tronqué.

## Ce qui change automatiquement

- Le succès `collection_all` vise `len(Catalog)` : il s'adapte tout seul.
- Le Kouak du jour, les taux par espèce et le Kouakdex suivent sans rien faire.
- Ajouter une espèce **dilue** les chances d'avoir chacune des autres de la même rareté. Pour Légendaire et Mythique, c'est un vrai choix de design : il faut le signaler à l'utilisateur.

## Vérifier

```sh
go test ./internal/game        # TestCatalogIsConsistent + TestArtWidth
make sim                       # coût moyen du Kouakdex complet
```

Pour juger le rendu visuel, regarder l'onglet Kouakdex via le skill `kouak-dev`. Pour forcer un tirage en dev, insérer la ligne en base : `INSERT INTO kouaks (user_id, species, hunger, happiness, settled_at, obtained_at) VALUES (1, 'monid', 80, 80, strftime('%s'), strftime('%s'));`.

Mettre à jour le nombre d'espèces par rareté dans `docs/GAME_DESIGN.md`.
