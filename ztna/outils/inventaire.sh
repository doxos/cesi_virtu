#!/usr/bin/env bash
# Inventaire de la VM pour le TP 5 : système, réseau, Docker et services.
# Aucun secret : ni .env, ni mot de passe, ni jeton.
# Usage : bash ~/cesi_virtu/ztna/outils/inventaire.sh > ~/inventaire.txt
cd "$(dirname "$0")/.." || exit 1
s() { printf '\n===== %s =====\n' "$1"; }
s "Machine";            hostname; . /etc/os-release && echo "$PRETTY_NAME"
s "Interfaces";         ip -br address
s "Routes";             ip route
s "Règles de routage";  ip rule
s "Ports en écoute";    ss -tlnu | awk 'NR==1 || $5 !~ /127\.0\.0\.53|::1/'
s "Services système actifs"
systemctl list-units --type=service --state=running --no-pager --plain --no-legend | awk '{print $1}'
s "Conteneurs";         docker compose -f docker-compose.yml $( [ -f docker-compose.dmz.yml ] && docker ps --format '{{.Names}}' | grep -q . && docker network inspect dmz >/dev/null 2>&1 && echo "-f docker-compose.dmz.yml" ) ps --format 'table {{.Name}}\t{{.Image}}\t{{.Ports}}' 2>/dev/null
s "Réseaux Docker (sous-réseau, passerelle, conteneurs)"
for n in $(docker network ls --format '{{.Name}}' | grep -vE '^(bridge|host|none)$'); do
  docker network inspect "$n" --format '{{.Name}} driver={{.Driver}} interne={{.Internal}} {{range .IPAM.Config}}{{.Subnet}} gw={{.Gateway}}{{end}} :{{range .Containers}} {{.Name}}={{.IPv4Address}}{{end}}'
done
s "Rappel"
echo "Ajoutez à la main : les routes publiées et les routes privées de votre tunnel Cloudflare, et la configuration OPNsense nettoyée."
