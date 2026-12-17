---
name: add-endpoint
description: Ajoute une fonctionnalité de jeu de bout en bout (règle pure, type API, stockage, handler serveur, méthode client, écran TUI, test d'intégration). À utiliser pour toute nouvelle action joueur ou nouvelle donnée affichée.
---

# Ajouter une fonctionnalité de bout en bout

On suit l'ordre ci-dessous : chaque couche ne dépend que des précédentes.

## 1. Règle pure — `internal/game/`

- Écrire la règle en fonction pure, avec l'heure et la RNG passées en paramètres.
- Regrouper les constantes d'équilibrage avec celles qui existent (`economy.go`, `needs.go`…).
- Ajouter un test dans `game_test.go`.

## 2. Types — `internal/api/api.go`

- Créer `XxxRequest` / `XxxResponse` avec des tags json en snake_case.
- Ajouter un champ est compatible avec les clients existants. En renommer ou en supprimer un impose `api.Version` + 1 (voir `docs/API.md`).
- Si l'action peut débloquer des succès, prévoir le champ `Unlocked []Achievement`.

## 3. Stockage — `internal/store/`

- Pour une nouvelle table ou colonne, **ajouter** une migration à la fin de `migrations` dans `store.go`. Ne jamais modifier une migration existante.
- Les requêtes sont des méthodes sur `*Tx` dans `models.go`, et les timestamps sont en secondes unix (`unix()` / `fromUnix()`).

## 4. Serveur — `internal/server/`

- Déclarer la route dans `Handler()` (`server.go`) avec `s.authed(...)`, ou `s.public(...)` derrière `s.limited` si l'endpoint est sensible.
- Le squelette d'un handler mutateur :

```go
func (s *Server) handleXxx(r *http.Request, uid int64) (any, error) {
	var req api.XxxRequest
	if err := decode(r, &req); err != nil { return nil, err }
	now := s.Now()
	var resp api.XxxResponse
	err := s.Store.Tx(r.Context(), func(tx *store.Tx) error {
		u, err := tx.UserByID(uid)
		if err != nil { return err }
		// charger les kouaks -> settle(k, now) -> règle game.* -> tx.SaveKouak(k)
		// erreurs joueur : errf(http.StatusConflict, "message en français")
		resp.Unlocked, err = s.finish(tx, u, now, rescore) // TOUJOURS en dernier
		return err
	})
	return resp, err
}
```

- Valider **toutes** les entrées : bornes, propriété du kouak, cooldowns. Le client n'est jamais digne de confiance.
- Toute chaîne venant d'un joueur et affichée chez les autres doit être filtrée (voir `handleRename`).
- Pour un événement social, ajouter `tx.AddEvent(uid, "kind", msg, now)`.

## 5. Client — `internal/client/client.go`

Ajouter une méthode typée, avec `url.PathEscape` sur les segments de chemin.

## 6. TUI — `internal/tui/`

Voir le skill `tui-screen`. Les appels réseau passent par `m.call(...)`. Une action réussie renvoie `doneMsg{text, unlocked}`, qui affiche le toast et recharge le profil, le nid et la collection.

## 7. CLI (optionnel) — `cmd/kouak/main.go`

Ajouter une sous-commande si l'action a du sens sans interface, et la documenter dans `usage` et le README.

## 8. Tests et docs

- Couvrir le chemin nominal et les erreurs (402, 409…) dans `server_test.go`, avec `env.now` pour avancer le temps.
- Mettre à jour `docs/API.md`, plus `docs/GAME_DESIGN.md` si une règle change.
- Finir par `make check`.
