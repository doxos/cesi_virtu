# Clicker CESI — jeu de démonstration de bascule (PRA Nutanix)

Chaque joueur crée son compte (pseudo + mot de passe), puis clique sur la cible pour faire monter son score.
Chaque clic est enregistré dans PostgreSQL, donc sur le disque de la VM.
Après une bascule, les scores doivent être intacts jusqu'au dernier clic (RPO 0).

Le jeu affiche aussi :
- le nom de la VM et l'IP qui sert la page ;
- un bandeau rouge avec un compteur pendant la coupure (mesure du RTO) ;
- l'historique des démarrages du serveur (on voit le redémarrage sur l'autre cluster).

## Contenu

| Fichier | Rôle |
| --- | --- |
| `cesi-clicker_1.0.tar` | Image Docker du jeu (2,6 Mo, autonome) |
| `docker-compose.yml` | Stack à importer dans Portainer (jeu + PostgreSQL 16) |
| `src/` | Code source (Go, sans dépendance) et Dockerfile |

## Prérequis sur la VM (Ubuntu)

- La VM doit être sur le réseau qui a Internet (VLAN 25 sur le cluster A, VLAN 31 sur le cluster B) :
  l'image `postgres:16-alpine` est téléchargée depuis Docker Hub au premier déploiement.
- Docker installé et lancé au démarrage, pour que le jeu revienne tout seul après une bascule :

```bash
sudo apt update && sudo apt install -y docker.io docker-compose-v2
sudo systemctl enable --now docker
```

## Déploiement avec Portainer

1. **Charger l'image** : Portainer → *Images* → *Import* → choisir `cesi-clicker_1.0.tar`.
   (Sans Portainer : copier le fichier sur la VM puis `sudo docker load -i cesi-clicker_1.0.tar`.)
2. **Créer la stack** : *Stacks* → *Add stack* → nom `clicker-g1` (selon le groupe) → *Web editor* → coller `docker-compose.yml`.
3. **Variables d'environnement** (en bas de la page) :
   - `GROUPE` = numéro du groupe (1 à 6)
   - `DB_PASSWORD` = mot de passe de la base, au choix
4. *Deploy the stack*, puis ouvrir `http://IP-de-la-VM` dans le navigateur (VPN connecté).

Sans Portainer : `GROUPE=1 DB_PASSWORD=MonMotDePasse sudo -E docker compose up -d` dans le dossier du fichier.

## Déroulé conseillé pour la démo

1. Chaque étudiant crée son compte et clique.
2. Noter le score de chacun juste avant la coupure.
3. Couper le nœud (bascule non planifiée) : le bandeau rouge et son compteur apparaissent.
4. Après le recovery plan, ouvrir la **nouvelle IP** de la VM (le réseau change entre les deux clusters).
5. Se reconnecter : les scores doivent être identiques au clic près, et l'historique montre un nouveau démarrage.

## Notes

- Le logo du CESI n'est pas fourni : la cible affiche « CESI ». Pour mettre le vrai logo, renseigner `LOGO_URL`
  avec l'adresse d'une image (accessible depuis les PC des étudiants).
- La base n'est pas exposée hors de la VM (réseau Docker interne) ; seul le port 80 du jeu est publié.
- Limite anti-autoclicker : 20 clics par seconde et par joueur.

## Reconstruire l'image

```bash
cd src
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o cesi-clicker .
docker build -t cesi-clicker:1.0 .
docker save cesi-clicker:1.0 -o ../cesi-clicker_1.0.tar
```
