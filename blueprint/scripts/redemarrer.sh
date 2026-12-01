#!/bin/bash
# Self-Service (Calm) — action « Day 2 » : redémarrer le jeu (les scores sont conservés)
set -euo pipefail
cd /opt/clicker
sudo docker compose restart
sleep 5
curl -fs -o /dev/null http://127.0.0.1/api/etat && echo "Jeu redémarré : http://@@{address}@@"
