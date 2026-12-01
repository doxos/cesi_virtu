#!/bin/bash
# Self-Service (Calm) — tâche « Package install » du service Clicker
# Les macros @@{...}@@ sont remplacées par Self-Service au lancement.
set -euo pipefail

GROUPE="@@{GROUPE}@@"
DB_PASSWORD="@@{DB_PASSWORD}@@"
DEPOT="@@{DEPOT_RAW}@@"          # ex. https://raw.githubusercontent.com/doxos/cesi_virtu/main
IMAGE_TAR="cesi-clicker_1.0.tar"
DOSSIER=/opt/clicker

echo "== Clicker CESI — groupe ${GROUPE} =="

# 1. Docker (déjà présent dans le modèle ; installé ici sinon)
if ! command -v docker >/dev/null 2>&1; then
  echo "Docker absent : installation"
  sudo apt-get update -q
  sudo DEBIAN_FRONTEND=noninteractive apt-get install -y -q docker.io docker-compose-v2
fi
sudo systemctl enable --now docker

# 2. Fichiers du jeu depuis le dépôt GitHub
sudo mkdir -p "${DOSSIER}"
sudo curl -fsSL --retry 3 "${DEPOT}/clicker/${IMAGE_TAR}" -o "${DOSSIER}/${IMAGE_TAR}"
sudo curl -fsSL --retry 3 "${DEPOT}/clicker/docker-compose.yml" -o "${DOSSIER}/docker-compose.yml"

# 3. Image du jeu
sudo docker load -i "${DOSSIER}/${IMAGE_TAR}"

# 4. Variables de la stack
sudo tee "${DOSSIER}/.env" >/dev/null << ENV
GROUPE=${GROUPE}
DB_PASSWORD=${DB_PASSWORD}
ENV
sudo chmod 600 "${DOSSIER}/.env"

# 5. Lancement (PostgreSQL est téléchargé depuis Docker Hub au premier lancement)
cd "${DOSSIER}"
sudo docker compose up -d

# 6. Attente que le jeu réponde
for i in $(seq 1 60); do
  if curl -fs -o /dev/null http://127.0.0.1/api/etat; then
    echo "Clicker CESI prêt : http://@@{address}@@"
    exit 0
  fi
  sleep 2
done
echo "Le jeu ne répond pas après 2 minutes :"
sudo docker compose ps
sudo docker compose logs --tail 30
exit 1
