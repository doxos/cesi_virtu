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
| `docker-compose.yml` | Stack à importer dans Portainer (jeu + PostgreSQL 16) |
| `src/` | Code source (Go, sans dépendance) et Dockerfile |

## Déploiement (même procédure que le Clicker)

1. VM déployée avec le blueprint Self-Service « Ubuntu 24-04 Docker » (Docker et Portainer déjà installés).
2. Portainer → *Images* → *Import* → `cesi-bomber_1.0.tar`.
3. *Stacks* → *Add stack* → `bomber-gX` → coller `docker-compose.yml` → variables `GROUPE` et `DB_PASSWORD` → *Deploy*.
4. Ouvrir `http://IP-de-la-VM` (VPN connecté), créer son compte, attendre un deuxième joueur.

Le Bomber et le Clicker publient tous les deux le port 80 : sur une même VM, changer `"80:8080"` en `"8081:8080"`
pour l'un des deux.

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
