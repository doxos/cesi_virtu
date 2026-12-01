#!/bin/bash
# Self-Service (Calm) — action « Day 2 » : état du jeu
set -uo pipefail
cd /opt/clicker 2>/dev/null || { echo "Clicker non installé"; exit 1; }
sudo docker compose ps
echo
curl -fs http://127.0.0.1/api/etat | head -c 600 || echo "Le jeu ne répond pas"
echo
echo "URL : http://@@{address}@@"
