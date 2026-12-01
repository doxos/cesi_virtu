# Bomber CESI — Bomberman multijoueur pour la démo de bascule (PRA Nutanix)

![Le Bomber CESI en pleine manche](apercu-jeu.png)

**Tuto étudiant pas à pas :** [voir en ligne](https://htmlpreview.github.io/?https://github.com/doxos/cesi_virtu/blob/main/tuto/tuto-bomber-cesi.html) · [fichier HTML](../tuto/tuto-bomber-cesi.html)

Bomberman dans le navigateur, de 2 à 6 joueurs par manche. Chacun crée son compte (pseudo + mot de passe),
la manche démarre dès que deux joueurs sont connectés. À la fin de chaque manche, les victoires, éliminations
et parties de chaque joueur sont écrites dans PostgreSQL, en une seule transaction.

**Ce que la bascule montre :** la manche en cours est perdue (elle vit en mémoire, comme toute session),
mais le **classement** doit être intact après la reprise : RPO 0 sur les données validées en base.

Le jeu affiche aussi le nom et l'IP de la VM, un écran rouge avec chronomètre pendant la coupure (RTO),
et l'historique des démarrages du serveur.

## Contenu

| Fichier | Rôle |
| --- | --- |
| `cesi-bomber_1.0.tar` | Image Docker du jeu (2,6 Mo, autonome) |
| `docker-compose.yml` | Stack Docker Compose (jeu + PostgreSQL 16), port réglable par `PORT_WEB` (8081 par défaut) |
| `src/` | Code source (Go, sans dépendance) et Dockerfile |

## Déploiement en ligne de commande (sur la VM du Clicker, environ 5 min)

Pas de nouvelle VM ni de Portainer : en SSH sur la VM du groupe (`ssh admin@IP-de-la-VM`) :

```bash
mkdir -p ~/bomber && cd ~/bomber
curl -fsSLO https://raw.githubusercontent.com/doxos/cesi_virtu/main/bomber/cesi-bomber_1.0.tar
curl -fsSLO https://raw.githubusercontent.com/doxos/cesi_virtu/main/bomber/docker-compose.yml
docker load -i cesi-bomber_1.0.tar
cat > .env << 'FIN'
GROUPE=X
DB_PASSWORD=choisissez-un-mot-de-passe
PORT_WEB=8081
FIN
docker compose up -d
docker compose ps
```

Le jeu répond sur `http://IP-de-la-VM:8081` : le Clicker garde le port 80.

## Commandes

Flèches ou ZQSD pour se déplacer, Espace pour poser une bombe. Bonus dans les caisses détruites :
bleu = une bombe de plus, orange = portée +1. Sur tablette, une croix directionnelle s'affiche.

## Démo de bascule

1. Jouer quelques manches : le classement se remplit.
2. Noter le classement juste avant la coupure.
3. Couper le nœud : écran rouge et chronomètre.
4. Après le recovery plan, ouvrir la nouvelle IP et se reconnecter : le classement doit être identique,
   et une nouvelle ligne apparaît dans « Démarrages du serveur ».

## Reconstruire l'image

```bash
cd src
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o cesi-bomber .
docker build -t cesi-bomber:1.0 .
docker save cesi-bomber:1.0 -o ../cesi-bomber_1.0.tar
```
