# TP Zero Trust : le Bomber CESI publié par un tunnel Cloudflare

Garonne Composites veut que ses nomades accèdent à une application du siège sans VPN et sans ouvrir de port sur Internet.
Ici, l'application, c'est le Bomber CESI. Chacun a sa VM OVH qui joue le siège, et le seul moyen d'y jouer passe par Cloudflare Zero Trust.

![Schéma](schema-ztna.png)

Schéma modifiable : [`schema-ztna.drawio`](schema-ztna.drawio)

## Votre adressage

N = votre numéro, de 1 à 18, donné par Damien. Exemple N = 7 : réseau 10.20.7.0/24, jeu en 10.20.7.10:8080, tunnel etu7.

| Élément | Adresse |
| --- | --- |
| Réseau privé de votre siège | 10.20.N.0/24 |
| Bomber CESI | 10.20.N.10, port 8080 |
| Connecteur cloudflared | 10.20.N.20 |
| Nom du tunnel | etuN |

## Démarrer le jeu sur votre VM

La VM est une Ubuntu 24.04 nue : installez d'abord Docker (Engine et plugin compose) et git, et ajoutez votre utilisateur au groupe `docker`.

```bash
ssh -p 443 etudiant@<IP de votre VM>
git clone https://github.com/doxos/cesi_virtu.git
cd cesi_virtu/ztna
docker load -i ../bomber/cesi-bomber_1.0.tar
cp .env.example .env
nano .env                       # NUMERO et DB_PASSWORD
docker compose up -d db app
```

Vérifier que le jeu répond sur le réseau privé :

```bash
docker run --rm --network siege-serveurs curlimages/curl -sI http://10.20.N.10:8080
```

Le fichier compose ne publie **aucun port** : `http://<IP de votre VM>:8080` doit rester fermé. C'est voulu.

## Brancher le tunnel

1. Dans Zero Trust, Networking puis Tunnels : créez le tunnel `etuN`, environnement Docker.
2. Copiez seulement la chaîne qui suit `--token` dans la commande affichée.
3. Collez-la dans `.env`, sur la ligne `TUNNEL_TOKEN=`, puis :

```bash
docker compose up -d cloudflared
```

4. Networking puis Routes : route Tunnel CIDR `10.20.N.0/24` vers votre tunnel.

Le jeton est la clé du tunnel. Ne le publiez nulle part, et ne le commitez jamais.

## Jouer

Sur votre PC portable, installez le [client Cloudflare One](https://developers.cloudflare.com/cloudflare-one/team-and-resources/devices/cloudflare-one-client/download/) (version Zero Trust, pas le WARP grand public), connectez-le à l'équipe `garonne-composite`, puis ouvrez `http://10.20.N.10:8080`.
Client déconnecté : plus rien.

La suite (règle d'accès qui vous le réserve, filtrage DNS, questions) est dans la fiche du TP.

## Arrêter

```bash
docker compose down        # garde le classement
docker compose down -v     # efface aussi la base
```

## TP 2 (après-midi) : le Bomber en HTTPS derrière Keycloak

Ajoutez `DOMAINE=jolicarrosse.fr` et `KC_ADMIN_PASSWORD` dans `.env`, puis :

```bash
git pull
docker compose --profile idp up -d keycloak
docker compose logs -f keycloak
```

Keycloak écoute en `10.20.N.30:8080`, sans port publié. Il sera joignable en `https://auth-eN.jolicarrosse.fr` par votre tunnel, et le jeu en `https://bomber-eN.jolicarrosse.fr`, derrière une application Access. L'ordre des étapes est dans la fiche du TP 2 : on protège d'abord, on publie ensuite.

## TP bastion : Guacamole derrière Keycloak, sur un réseau dédié

Ajoutez `GUAC_DB_PASSWORD` dans `.env`, puis :

```bash
git pull
docker compose up -d cloudflared            # rejoint le réseau bastion
docker compose --profile bastion up -d guac-db guacd guacamole
docker compose logs -f guacamole
```

Le bastion vit sur son propre réseau Docker, `10.40.N.0/24` : Guacamole en `10.40.N.10:8080`, guacd en `10.40.N.11`, cloudflared en `10.40.N.20`. Sa base est sur un réseau interne à part. Rien n'est publié sur la VM : le bastion sort en `https://bastion-eN.jolicarrosse.fr`, derrière une application Access, et l'identité vient de votre Keycloak. Le schéma de la base (`bastion/*.sql`) est le schéma officiel de Guacamole 1.6.0.

## TP 3 bis : cloudflared dans une DMZ, derrière l'OPNsense

`docker-compose.dmz.yml` déplace cloudflared sur la DMZ (`10.50.N.0/24`, carte `dmz0` de la VM) et publie les applications uniquement sur l'adresse LAN de la VM (`10.30.N.10` : jeu en 8080, Keycloak en 8180, Guacamole en 8280). Chaque requête venant de Cloudflare traverse alors l'OPNsense, de la DMZ vers le LAN.

```bash
docker compose -f docker-compose.yml -f docker-compose.dmz.yml --profile idp --profile bastion up -d
```

## TP 5 : outils pour l'inventaire

- `outils/inventaire.sh` : système, interfaces, routes, ports, services, conteneurs et réseaux Docker de la VM. Aucun secret.
- `outils/logs.sh` : extraits des journaux des conteneurs, ou d'un journal exporté de l'OPNsense, avec e-mails et jetons masqués.
- `outils/nettoyer-opnsense.py` : retire mots de passe, clés et certificats d'une sauvegarde `config.xml` d'OPNsense avant de la donner à une IA.
