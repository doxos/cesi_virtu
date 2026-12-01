# Blueprint Self-Service « Clicker CESI »

Objectif : déployer la VM du jeu **en un clic** depuis Prism Central (Self-Service, ex-Calm),
puis la lancer **depuis un pipeline** (CI/CD). Tout le scripting est dans [`scripts/`](scripts/).

| Fichier | Rôle |
| --- | --- |
| [`blueprint.py`](blueprint.py) | **Le blueprint en code** (Calm DSL) : VM, identifiant, variables, installation, actions Day 2 |
| [`lancement.py`](lancement.py) | Valeurs des variables au lancement (`GROUPE`, `DB_PASSWORD`) |
| [`install.sh`](scripts/install.sh) | Tâche *Package install* : télécharge l'image et la stack depuis ce dépôt, lance le jeu, attend qu'il réponde |
| [`uninstall.sh`](scripts/uninstall.sh) | Tâche *Package uninstall* : supprime la stack et ses données |
| [`etat.sh`](scripts/etat.sh) | Action *Day 2* « État du jeu » |
| [`redemarrer.sh`](scripts/redemarrer.sh) | Action *Day 2* « Redémarrer le jeu » (scores conservés) |
| [`lancer-blueprint.sh`](scripts/lancer-blueprint.sh) | Lance le blueprint par l'API, depuis un pipeline |

## Prérequis

- Self-Service activé sur Prism Central, et un **projet** qui donne accès aux deux clusters et aux subnets.
- L'image **Ubuntu 24.04 cloud** dans Prism Central (voir [`../template/`](../template/), étape 1). Le blueprint applique lui-même le cloud-init (utilisateur SSH + Docker).
- Une VM qui a Internet : subnet VLAN 25 (cluster A) ou VLAN 31 (cluster B).

## Méthode 1 : importer le blueprint en une commande (recommandé, environ 10 min)

Sur un poste qui joint Prism Central (VPN) :

```bash
python3 -m venv ~/calm-venv
~/calm-venv/bin/pip install "git+https://github.com/nutanix/calm-dsl.git"
~/calm-venv/bin/calm init dsl --ip 10.38.6.7 --port 9440 --username admin --password '***' --project default

export CLICKER_PROJET=default CLICKER_CLUSTER="nom du cluster" CLICKER_SUBNET="nom du subnet avec Internet" \
       CLICKER_IMAGE="ubuntu-24.04-cloudimg" CLICKER_SSH_USER=etudiant CLICKER_SSH_PASSWORD='***'
~/calm-venv/bin/calm create bp -f blueprint/blueprint.py -n "Clicker CESI" --force

GROUPE=3 DB_PASSWORD='***' ~/calm-venv/bin/calm launch bp "Clicker CESI" -a clicker-g3 -l blueprint/lancement.py --watch
```

Les noms du cluster, du subnet et de l'image sont ceux affichés dans Prism Central.

## Méthode 2 : construire le blueprint dans l'interface (environ 30 min)

1. **Self-Service → Blueprints → Create Blueprint → Multi VM/Pod Blueprint**, nom **Clicker CESI**, dans votre projet.
2. **Identifiants** (*Credentials*) : un identifiant `etudiant` de type *Password* (ou clé SSH), celui du cloud-init du modèle.
3. **Service** `Clicker` → onglet **VM** :
   - Cluster, image **Ubuntu 24.04 cloud**, 2 vCPU, 4 Go de RAM ;
   - *Guest Customization* : Cloud-init, contenu de [`../template/cloud-init.yaml`](../template/cloud-init.yaml) ;
   - NIC sur le subnet qui a Internet ;
   - *Check log-in upon create* activé, avec l'identifiant `etudiant`.
4. Onglet **Package** → *Install* : une tâche **Execute**, type *Shell*, identifiant `etudiant`,
   contenu = [`install.sh`](scripts/install.sh). *Uninstall* : idem avec [`uninstall.sh`](scripts/uninstall.sh).
5. **Variables** du profil d'application (*App Profile → Default*) :

   | Nom | Type | Valeur par défaut | Modifiable au lancement |
   | --- | --- | --- | --- |
   | `GROUPE` | String | `1` | Oui |
   | `DB_PASSWORD` | String, **Secret** | (vide) | Oui |
   | `DEPOT_RAW` | String | `https://raw.githubusercontent.com/doxos/cesi_virtu/main` | Non |

6. **Actions Day 2** du profil : *+ Action* « État du jeu » → tâche *Execute* avec [`etat.sh`](scripts/etat.sh) ;
   « Redémarrer le jeu » → [`redemarrer.sh`](scripts/redemarrer.sh).
7. **Save**, puis **Launch** : renseigner `GROUPE` et `DB_PASSWORD`. Suivre l'audit de l'application :
   la tâche d'installation affiche l'URL du jeu à la fin.

> Pour la démo PRA : après le lancement, affecter à la VM la catégorie de protection du groupe
> (ou l'ajouter dans la configuration de la VM du blueprint).

## Appeler le blueprint depuis GitHub (CI/CD)

Le workflow [`deployer-clicker.yml`](../.github/workflows/deployer-clicker.yml) crée ou met à jour le blueprint,
puis lance l'application pour un groupe : *Actions → Déployer le Clicker (Nutanix) → Run workflow*.

Prism Central n'est joignable que depuis le lab : le workflow tourne sur un **runner auto-hébergé** placé dans le lab.

1. **Runner** (environ 10 min) : créer une petite VM Ubuntu dans le lab (réseau avec Internet), puis dans GitHub
   *Settings → Actions → Runners → New self-hosted runner* et suivre les commandes affichées. Au moment de
   `./config.sh`, ajouter le label **`nutanix-lab`**, puis l'installer en service : `sudo ./svc.sh install && sudo ./svc.sh start`.
2. **Variables** (*Settings → Secrets and variables → Actions → Variables*) :
   `NUTANIX_PC` = `10.38.6.7`, `NUTANIX_PROJET`, `NUTANIX_CLUSTER`, `NUTANIX_SUBNET`, `NUTANIX_IMAGE`, `CLICKER_SSH_USER`.
3. **Secrets** (*Secrets*) : `NUTANIX_USER`, `NUTANIX_PASSWORD`, `CLICKER_SSH_PASSWORD`, `CLICKER_DB_PASSWORD`.
4. Lancer le workflow en indiquant le numéro du groupe : l'application apparaît dans *Self-Service → Applications*.

La chaîne complète :

1. Un `git push` sur ce dépôt déclenche [GitHub Actions](../.github/workflows/image-clicker.yml),
   qui reconstruit l'image du jeu et la publie sur `ghcr.io/doxos/cesi-clicker`.
2. Le workflow de déploiement lance le blueprint (ci-dessus).

Sans Calm DSL, le blueprint peut aussi être lancé directement par l'API REST :

```bash
PC=10.38.6.7 PC_USER=admin PC_PASS='***' BP_NOM="Clicker CESI" \
GROUPE=3 DB_PASSWORD='***' ./scripts/lancer-blueprint.sh
```

Le script retrouve le blueprint par son nom, renseigne les variables et appelle `simple_launch`.
Il doit tourner sur une machine qui joint Prism Central (VPN). Le format de l'API Self-Service
varie selon les versions : à valider ensemble sur le lab.
