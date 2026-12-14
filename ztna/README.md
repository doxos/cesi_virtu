# TP Zero Trust : le Bomber CESI publié par un tunnel Cloudflare

Garonne Composites veut que ses nomades accèdent à une application du siège sans VPN et sans ouvrir de port sur Internet.
Ici, l'application, c'est le Bomber CESI. Il tourne sur la VM du siège de votre groupe, et le seul moyen d'y jouer passe par Cloudflare Zero Trust.

![Schéma](schema-ztna.png)

Schéma modifiable : [`schema-ztna.drawio`](schema-ztna.drawio)

## Votre adressage

Remplacez G par votre numéro de groupe. Exemple groupe 3 : réseau 10.31.20.0/24.

| Élément | Adresse |
| --- | --- |
| Réseau privé du siège | 10.G1.20.0/24 |
| Bomber CESI | 10.G1.20.10, port 8080 |
| Connecteur cloudflared | 10.G1.20.20 |
| Nom du tunnel | gG-siege |

## Démarrer le jeu sur la VM du siège

```bash
ssh groupeG@<IP de la VM>
git clone https://github.com/doxos/cesi_virtu.git
cd cesi_virtu/ztna
docker load -i ../bomber/cesi-bomber_1.0.tar
cp .env.example .env
nano .env                       # GROUPE et DB_PASSWORD
docker compose up -d db app
```

Vérifier que le jeu répond sur le réseau privé :

```bash
docker run --rm --network siege-serveurs curlimages/curl -sI http://10.G1.20.10:8080
```

Le fichier compose ne publie **aucun port** : `http://<IP de la VM>:8080` doit rester fermé. C'est voulu.

## Brancher le tunnel

1. Dans Zero Trust, Networking puis Tunnels : créez le tunnel `gG-siege`, environnement Docker.
2. Copiez seulement la chaîne qui suit `--token` dans la commande affichée.
3. Collez-la dans `.env`, sur la ligne `TUNNEL_TOKEN=`, puis :

```bash
docker compose up -d cloudflared
```

4. Networking puis Routes : route Tunnel CIDR `10.G1.20.0/24` vers votre tunnel.

Le jeton est la clé du tunnel. Ne le publiez nulle part, et ne le commitez jamais.

## Jouer

Sur le PC portable, client Cloudflare One (WARP) connecté à l'équipe `garonne-composites`, ouvrez `http://10.G1.20.10:8080`.
Client déconnecté : plus rien.

La suite (règle d'accès réservée au groupe, filtrage DNS, questions) est dans la fiche du TP.

## Arrêter

```bash
docker compose down        # garde le classement
docker compose down -v     # efface aussi la base
```
