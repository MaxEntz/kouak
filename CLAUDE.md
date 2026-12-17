@AGENTS.md

## Spécifique à Claude Code

- Utiliser les skills du projet (`.claude/skills/`) dès qu'une tâche correspond à l'un d'eux.
- Avant de dire qu'un changement fonctionne : `make check`. Pour la TUI, une capture via `tmux capture-pane` (voir le skill `kouak-dev`).
- Toute action sur le serveur de prod (SSH, déploiement) se fait avec le skill `deploy-server`. Toute modification réseau ou SSH doit prévoir un rollback automatique.
