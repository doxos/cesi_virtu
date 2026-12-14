# CESI — Module virtualisation (Nutanix)

Supports du module virtualisation de la promotion ASR, sur le lab Nutanix hébergé (HPOC).

| Dossier / fichier | Contenu |
| --- | --- |
| [`template/`](template/) | Préparer le modèle de VM « Ubuntu 24.04 + Docker » (cloud-init) |
| [`clicker/`](clicker/) | Clicker CESI : jeu web + PostgreSQL pour démontrer une bascule (image Docker, stack Portainer, sources) |
| [`bomber/`](bomber/) | Bomber CESI : Bomberman multijoueur + PostgreSQL, le classement doit survivre à la bascule ([tuto](https://htmlpreview.github.io/?https://github.com/doxos/cesi_virtu/blob/main/tuto/tuto-bomber-cesi.html)) |
| [`ztna/`](ztna/) | TP Zero Trust (INFAL193) : le Bomber CESI publié uniquement par un tunnel Cloudflare, sans port ouvert |
| [`tuto/`](tuto/) | Tuto étudiant pas à pas : déploiement du jeu puis test de bascule |
| [`blueprint/`](blueprint/) | Blueprint Self-Service (ex-Calm) : scripts d'installation, actions Day 2, lancement depuis un pipeline |
| [`.github/workflows/`](.github/workflows/) | CI : construction et publication automatiques de l'image du jeu sur ghcr.io |

## Déroulé de la journée PRA

1. Subnets et catégories
2. Protection policies (A vers B et B vers A)
3. Recovery plans
4. Création des VM (blueprint + Clicker CESI ou Bomber CESI) et affectation des catégories
5. Bascule : non planifiée de B vers A en coupant le nœud B, puis retour planifié de A vers B
