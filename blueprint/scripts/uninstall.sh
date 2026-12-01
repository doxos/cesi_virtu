#!/bin/bash
# Self-Service (Calm) — tâche « Package uninstall » : arrête et supprime la stack et ses données
set -uo pipefail
DOSSIER=/opt/clicker
if [ -f "${DOSSIER}/docker-compose.yml" ]; then
  cd "${DOSSIER}" && sudo docker compose down -v
fi
sudo docker image rm cesi-clicker:1.0 2>/dev/null || true
sudo rm -rf "${DOSSIER}"
echo "Clicker CESI supprimé"
