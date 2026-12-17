---
name: release
description: Publie une nouvelle version de Kouak (tag semver, binaires GitHub, mise à jour de la formule Homebrew, redéploiement du serveur). À utiliser pour « fais une release », « nouvelle version », « mets à jour brew ».
---

# Publier une version

## Prérequis

- Le repo est poussé sur `github.com/MaxEntz/kouak`, qui sert aussi de tap Homebrew.
- `make check` passe et la branche `main` est propre.
- Rappel : aucune mention d'IA dans les commits, les tags ou les notes de release (voir AGENTS.md).

## Étapes

1. Choisir la version en semver :
   - patch pour un correctif ;
   - minor pour une fonctionnalité ou un équilibrage ;
   - major si `api.Version` change.
2. Si le protocole a changé de façon incompatible, déployer **d'abord** le serveur et prévenir les joueurs de mettre à jour leur client.
3. Taguer et pousser, mais **seulement si l'utilisateur l'a demandé** :
   ```sh
   git tag -a v0.2.0 -m "v0.2.0"
   git push origin v0.2.0
   ```
4. Le workflow `.github/workflows/release.yml` prend ensuite le relais :
   - il lance les tests et `make dist` (darwin et linux, amd64 et arm64) ;
   - il construit les `.deb` (`scripts/build-deb.sh` : `kouak` et `kouak-server`, amd64 et arm64) ;
   - il crée la release GitHub avec les binaires et les `.deb` ;
   - il régénère `Formula/kouak.rb` (url du tarball + sha256) via `scripts/update-formula.sh` et le commite sur `main`.
5. Déployer le serveur avec la même version : `git checkout v0.2.0 && make deploy` (skill `deploy-server`).
6. Vérifier :
   ```sh
   brew update && brew upgrade kouak && kouak version
   kouak server 191.96.88.154
   ```

## Formule à la main (sans CI)

```sh
scripts/update-formula.sh v0.2.0 && git add Formula/kouak.rb && git commit -m "brew: kouak v0.2.0"
```

## Installation pour les joueurs

```sh
brew tap MaxEntz/kouak https://github.com/MaxEntz/kouak
brew install kouak
# ou, sous Debian/Ubuntu :
sudo apt install ./kouak_0.2.0_amd64.deb
```

Si le repo est privé, les joueurs ont besoin d'un accès GitHub, sans quoi `brew tap` échoue. Dans ce cas, il vaut mieux rendre le repo public, ou créer un repo `homebrew-kouak` public qui ne contient que la formule.
