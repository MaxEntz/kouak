# API — kouak-server v1

- Toutes les routes sont en JSON, sous le préfixe `/api/v1`. Les types Go sont dans `internal/api/api.go`, qui fait référence.
- **Auth** : envoyer l'en-tête `Authorization: Bearer <token>`. Le token est renvoyé par register et login. Le serveur n'en stocke que le hash SHA-256.
- **Erreurs** : réponse non-2xx avec le corps `{"error": "message en français"}`, affichable tel quel au joueur.
- **Codes** : 400 requête invalide · 401 non connecté · 402 pas assez de plumes · 404 introuvable · 409 conflit (déjà fait, cooldown) · 429 trop de requêtes ou de duels.

## Public

| Méthode | Route | Corps | Réponse |
|---|---|---|---|
| GET | `/healthz` (hors préfixe) | — | `ok` |
| GET | `/version` | — | `VersionResponse` |
| POST | `/auth/register` | `AuthRequest` | `AuthResponse` |
| POST | `/auth/login` | `AuthRequest` | `AuthResponse` |

Les routes d'auth sont limitées à 20 requêtes par minute et par IP. Pseudo : `^[a-zA-Z0-9_-]{3,16}$`, insensible à la casse. Mot de passe : 6 à 128 caractères, stocké en PBKDF2-SHA256 (210k itérations, sel de 16 octets).

## Authentifié

| Méthode | Route | Corps | Réponse |
|---|---|---|---|
| POST | `/auth/logout` | — | `{"ok":true}` |
| GET | `/me` | — | `Profile` |
| POST | `/daily` | — | `DailyResponse` |
| GET | `/collection` | — | `CollectionResponse` |
| GET | `/nest` | — | `NestResponse` |
| POST | `/nest/assign` | `AssignRequest` (`species: ""` vide l'emplacement) | `NestResponse` |
| POST | `/nest/collect` | — | `CollectResponse` |
| POST | `/kouaks/{species}/feed` | `FeedRequest` | `ActionResponse` |
| POST | `/kouaks/{species}/pet` | — | `ActionResponse` |
| POST | `/kouaks/{species}/rename` | `RenameRequest` | `ActionResponse` |
| POST | `/shop/buy` | `BuyRequest` (`item`: food, booster ou `nest_slot`) | `BuyResponse` |
| POST | `/boosters/open` | `OpenRequest` | `OpenResponse` |
| GET | `/leaderboard?by=score\|collection\|trophies\|streak` | — | `LeaderboardResponse` |
| GET | `/feed` | — | `FeedResponse` (50 derniers événements) |
| GET | `/players/{name}` | — | `PlayerView` |
| POST | `/players/{name}/coucou` | — | `CoucouResponse` |
| POST | `/duels` | `DuelRequest` | `DuelResponse` |
| GET | `/duels` | — | `DuelsResponse` (30 derniers) |

## Exemple

```sh
S=http://191.96.88.154:7676/api/v1
TOKEN=$(curl -s -X POST $S/auth/login -d '{"username":"moi","password":"secret"}' | jq -r .token)
curl -s -H "Authorization: Bearer $TOKEN" -X POST $S/boosters/open -d '{"booster":"mare"}' | jq
```

## Versionnement

`api.Version` vaut `"1"`. Une modification qui casse la compatibilité (champ renommé ou supprimé, changement de sémantique) impose de passer à `"2"` et d'exposer `/api/v2`. Ajouter un champ ne casse rien, puisque les clients ignorent les champs qu'ils ne connaissent pas. `kouak server` prévient le joueur quand sa version d'API diffère de celle du serveur.
