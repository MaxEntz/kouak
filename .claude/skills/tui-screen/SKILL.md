---
name: tui-screen
description: Crée ou modifie un écran de l'interface terminal Kouak (Bubble Tea v1 + Lip Gloss) en respectant les conventions de rendu et d'animation. À utiliser pour tout changement dans internal/tui.
---

# Écrans de la TUI

## Structure

- `model.go` : le modèle racine `Model`, les messages, le routage des touches, l'en-tête, le pied de page, ainsi que les overlays génériques `picker` et renommage.
- Un fichier par lieu : `pond.go` (la mare, écran principal), `shop.go` (le distributeur), `boosters.go`, `dex.go` (carnet), `social.go` (classement, visite, duels), `mare.go` (fil, daily, succès).
- `canvas.go` : grille de cellules colorées pour les scènes (`newCanvas`, `bg`, `text`, `sprite` où l'espace est transparent, `mirror`). À utiliser dès qu'on superpose des éléments (eau, kouaks, effets).
- `palette.go` : `m.pal()` donne les couleurs du moment (aube, jour, crépuscule, nuit) d'après l'heure locale ; `KOUAK_HOUR=0..23` force une heure pour tester. `bigNumber` dessine les chiffres de l'en-tête.
- `render.go` : dessin coloré des kouaks (`drawKouak`, `kouakCard`) et effets de niveau.
- `styles.go` : la palette et les helpers (`bar`, `key`, `help`, `columns`, `truncate`, `humanDuration`…).

## Ajouter un onglet

1. Ajouter la constante `tabXxx` et son nom dans `tabNames` (`model.go`). Les raccourcis `1`-`N` suivent automatiquement.
2. Créer `updateXxx(msg tea.KeyMsg)` et `viewXxx() string` dans un nouveau fichier.
3. Brancher les deux dans `updateKeys` et `View`. Si des données doivent être chargées à l'ouverture de l'onglet, le faire dans `onTabEnter`.

## Direction visuelle

Chaque élément visuel porte une donnée, pas de décor gratuit : dans la mare, la flottaison = satiété, le mouvement = humeur, les ◆ sur l'eau = plumes en attente. Pas de barres de progression ni de listes à puces quand une scène peut dire la même chose. La navigation est le chemin en bas d'écran (lieux), pas une barre d'onglets.

## Conventions

- **Pas de réseau dans `Update` ni dans `View`.** Toujours passer par `m.call(func(ctx, c) (tea.Msg, error))`. Les erreurs deviennent un toast rouge, et un 401 renvoie à l'écran de connexion.
- Une action réussie renvoie `doneMsg{text, unlocked}`. Une donnée chargée arrive dans un message dédié (`xxxMsg`) que l'on stocke dans `Model`.
- **Animations** : utiliser le compteur `m.frame`, qui avance toutes les 150 ms. Ne jamais lancer de nouveau `tea.Tick` pour animer. Les états d'animation (`openState`, `duelAnim`) avancent dans `case tickMsg`.
- **Largeur** : tout doit tenir dans 120 colonnes, et rester utilisable à 100. Pour les blocs côte à côte, utiliser `columns(gap, a, b)` et pas `JoinHorizontal(a, "  ", b)` : l'espacement ne s'appliquerait qu'à la première ligne.
- **`truncate()` ne s'applique qu'à du texte brut, jamais à une chaîne stylée.** On tronque d'abord, on style ensuite.
- **Pas d'emoji** dans la mise en page : leur largeur varie selon le terminal. Les symboles autorisés sont `◆ ★ ✦ ♛ ♨ ● ○ ▸ █ ░` et les bordures Lip Gloss.
- L'art des kouaks fait toujours `game.ArtWidth` colonnes de large, plus une ligne d'effet au-dessus (5 + 1 lignes).
- Les couleurs viennent de `m.pal()`, de `styles.go` ou de `Rarity.Color()`. Un objet peut avoir sa couleur propre (le distributeur en vert parc, la nourriture), mais pas de hex ad hoc sans raison.
- Le bas de chaque onglet affiche une ligne `help(key("x", "action"), ...)` qui liste ses raccourcis.
- Les textes sont en français, au tutoiement, sur un ton léger.

## Vérifier

Utiliser le skill `kouak-dev`, section tmux. Faire des captures à 120×36 **et** à 100×30, avec plusieurs `KOUAK_HOUR` (7, 14, 19, 22), et vérifier l'alignement, le débordement et les séquences ANSI cassées.
