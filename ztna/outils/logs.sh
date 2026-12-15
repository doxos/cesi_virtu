#!/usr/bin/env bash
# Extraits de journaux pour le TP 5, avec e-mails et longues chaînes (jetons) masqués.
# Journaux des conteneurs :      bash ~/cesi_virtu/ztna/outils/logs.sh > ~/logs-vm.txt
# Journal exporté de l'OPNsense : bash ~/cesi_virtu/ztna/outils/logs.sh filtre.log > ~/logs-opnsense.txt
masquer() {
  sed -E -e 's/[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/<email>/g' \
         -e 's/[A-Za-z0-9_+\/=-]{40,}/<jeton masqué>/g' \
         -e 's/(password|passwd|secret|token)([=: ]+)[^ ,;"]+/\1\2<masqué>/Ig'
}
if [ -n "$1" ]; then
  printf '===== %s (300 dernières lignes) =====\n' "$1"; tail -n 300 "$1" | masquer; exit 0
fi
cd "$(dirname "$0")/.." || exit 1
for c in $(docker compose ps --services 2>/dev/null); do
  printf '\n===== %s (40 dernières lignes) =====\n' "$c"
  docker compose logs --no-color --tail 40 "$c" 2>&1 | masquer
done
