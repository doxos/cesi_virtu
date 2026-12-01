# CESI — Module virtualisation (Nutanix)

Supports du module virtualisation de la promotion ASR, sur le lab Nutanix hébergé (HPOC).

| Dossier / fichier | Contenu |
| --- | --- |
| [`2-user_creation`](2-user_creation) | Créer des comptes administrateur dans Prism Central |
| [`template/`](template/) | Préparer le modèle de VM « Ubuntu 24.04 + Docker » (cloud-init) |
| [`clicker/`](clicker/) | Clicker CESI : jeu web + PostgreSQL pour démontrer une bascule (image Docker, stack Portainer, sources) |
| [`tuto/`](tuto/) | Tuto étudiant pas à pas : déploiement du jeu puis test de bascule |

## Déroulé de la journée PRA

1. Subnets et catégories
2. Protection policies (A vers B et B vers A)
3. Recovery plans
4. Création des VM (modèle + Clicker CESI) et affectation des catégories
5. Bascule : non planifiée de B vers A en coupant le nœud B, puis retour planifié de A vers B
