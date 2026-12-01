# Inventaire des CI Nutanix

Relevé du 01/12/2026 via l'API v3 et v4 de Prism Central (10.38.6.7).

## Synthèse par type

| Type de CI | Nombre | Détail |
|---|---:|---|
| Prism Central | 1 | pc.7.5.1.8 (VM `pc`, 10.38.6.7) |
| Clusters Prism Element | 2 | PHX-SPOC002-2, PHX-SPOC002-3 (AOS 7.5, mono-nœud) |
| Hôtes (nœuds) | 2 | AHV 11.0, NX-8170A-G10 |
| VM | 53 | 27 sur PHX-SPOC002-2, 26 sur PHX-SPOC002-3, toutes allumées |
| Sous-réseaux | 24 | 12 par cluster, tous de type VLAN (aucun VPC) |
| Conteneurs de stockage | 10 | 5 par cluster |
| Volume groups | 24 | 22 PVC Kubernetes + 2 Nutanix Files |
| Images | 11 | 9 disques qcow2, 2 ISO |
| Projets | 1 | NTNX (**état ERROR**) |
| Blueprints | 3 | actifs |
| Applications Self-Service | 12 | toutes en état running |
| Marketplace | 1 | TaskMan |
| Environnements | 1 | lab |
| Services d'annuaire | 1 | ntnxlab (AD) |
| Utilisateurs locaux | 7 | |
| Rôles | 61 | tous système, aucun rôle personnalisé |
| Politiques d'accès (ACP) | 9 | |
| Catégories | 21 | 19 système, 2 créées à la main |
| Règles Flow (microsegmentation) | 0 | |
| VPC | 0 | |

## Clusters

| Cluster | Services | Version | IP virtuelle | Hôte | IP AHV | IP CVM |
|---|---|---|---|---|---|---|
| PHX-SPOC002-2 | AOS, ONE_NODE | 7.5 | 10.38.6.37 | PHX-SPOC002-2-1 | 10.38.6.25 | 10.38.6.29 |
| PHX-SPOC002-3 | AOS, ONE_NODE | 7.5 | 10.38.7.37 | PHX-SPOC002-3-1 | 10.38.7.25 | 10.38.7.29 |
| Prism Central | PRISM_CENTRAL | 7.5.1.8 | 10.38.6.7 | (VM) | | |

Chaque hôte : 2 sockets, 64 cœurs, 2 266 Gio de RAM.

## Hôtes

| Hôte | Hyperviseur | Modèle | Sockets / cœurs | RAM |
|---|---|---|---|---|
| PHX-SPOC002-2-1 | AHV 11.0 | NX-8170A-G10 | 2 / 64 | 2 266 Gio |
| PHX-SPOC002-3-1 | AHV 11.0 | NX-8170A-G10 | 2 / 64 | 2 266 Gio |

## VM par rôle

| Rôle | VM | PHX-SPOC002-2 | PHX-SPOC002-3 | vCPU / RAM |
|---|---|---:|---:|---|
| Prism Central | `pc` | 1 (10.38.6.7) | 1 (10.38.7.7) | 24 / 92 Gio |
| Annuaire AD | `autoad` | 1 (10.38.6.6) | 1 (10.38.7.6) | 2 / 4 Gio |
| Outils | `LinuxTools` | 1 | 1 | 6 / 10 Gio |
| Serveur de fichiers Windows | `WinFS-NEXT` | 1 | 1 | 4 / 8 Gio |
| Nutanix Files (FSVM) | `NTNX-nextfiles-1` | 1 | 1 | 4 / 12 Gio |
| Moteur de politiques Self-Service | `auto_DND_calm_policy_engine_…` | 1 | 0 | 4 / 6 Gio |
| Postes de lab Windows | `Desktop01` à `Desktop10` | 7 (04 à 10) | 10 | 2 / 4 Gio |
| VM de migration Move | `User01-Move` à `User10-Move` | 10 | 10 | 4 / 8 Gio |
| VM d'étudiants (groupe 1) | `g1-sed-vm1`, `g1-bryan`, `g1-tusaispas`, `g1-jesaispas` / `g1-sed-vm2` | 4 | 1 | 2 à 4 / 2 à 10 Gio |
| **Total** | | **27** | **26** | |

Les VM `Desktop04` à `Desktop10` et `WinFS-NEXT` de PHX-SPOC002-2 ont été déployées par Self-Service (projet NTNX). Toutes les autres VM sont dans le projet `_internal`.

## Sous-réseaux

| Nom | VLAN | Réseau IPAM | Passerelle | PHX-SPOC002-2 | PHX-SPOC002-3 |
|---|---:|---|---|:-:|:-:|
| primary | 0 | 10.38.6.0/25 ou 10.38.7.0/25 | .1 | ✔ | ✔ |
| primary-6 / primary-7 | 0 | sans IPAM | | ✔ (‑7) | ✔ (‑6) |
| secondary-PHX-SPOC002-2 | 25 | 10.38.6.128/25 | 10.38.6.129 | ✔ | |
| secondary-PHX-SPOC002-3 | 31 | 10.38.7.128/25 | 10.38.7.129 | | ✔ |
| g1-groupe1 | 25 | sans IPAM | | ✔ | ✔ |
| g2-nicolas | 20 | 192.168.20.0/24 | 192.168.20.1 | ✔ | ✔ |
| g2-sofiane | 21 | 192.168.21.0/24 | 192.168.21.1 | ✔ | ✔ |
| g2-gaetan | 22 | 192.168.22.0/24 | 192.168.22.1 | ✔ | ✔ |
| g3-Antoine | 31 | 10.38.6.128/25 | 10.38.6.129 | ✔ | |
| g3 - Raph | 30 | 10.38.6.128/25 | 10.38.6.129 | ✔ | ✔ |
| g4-jin | 40 | 10.38.7.128/25 | 10.38.7.129 | | ✔ |
| g4-reseau3 | 125 | 10.38.7.128/25 | 10.38.7.129 | | ✔ |
| g6-Léo | 60 | 10.38.7.128/25 | 10.38.7.129 | ✔ | ✔ |
| G6-THOMAS | 67 | 10.38.7.128/25 | 10.38.7.129 | | ✔ |
| GROUPE-DEMO | 200 | sans IPAM | | ✔ | ✔ |

## Stockage

| Conteneur | PHX-SPOC002-2 | PHX-SPOC002-3 | RF | Compression |
|---|:-:|:-:|---:|---|
| default | ✔ | ✔ | 2 | non |
| SelfServiceContainer | ✔ | ✔ | 2 | non |
| NutanixManagementShare | ✔ | ✔ | 2 | oui |
| Nutanix_nextfiles_ctr | ✔ | ✔ | 2 | non |
| objects… (Nutanix Objects) | ✔ | ✔ | 2 | oui |

Capacité logique d'environ 40 Tio par conteneur. Les conteneurs d'un même cluster puisent dans le même pool de stockage.

Volume groups : 22 `pvc-…` (volumes persistants Kubernetes) et 2 `NTNX-nextfiles-…` (Nutanix Files).

## Images

| Image | Type | Taille |
|---|---|---:|
| autoad_ldaps.qcow2 | Disque | 50 Gio |
| CentOSMigrateLab.qcow2 | Disque | 50 Gio |
| CentOS7.qcow2 | Disque | 10 Gio |
| move-6.3.1.qcow2 | Disque | 50 Gio |
| nutanix-rocky9.qcow2 | Disque | 10 Gio |
| Rocky-9-GenericCloud-Base.latest.x86_64.qcow2 | Disque | 10 Gio |
| Win2022MigrateLab.qcow2 | Disque | 60 Gio |
| Windows2019.qcow2 | Disque | 50 Gio |
| wintools.qcow2 | Disque | 50 Gio |
| Windows2019.iso | ISO | 5 Gio |
| Nutanix-VirtIO-1.1.7.iso | ISO | 0,14 Gio |

## Self-Service (Calm)

| Type | Éléments |
|---|---|
| Projet | NTNX (**état ERROR**) |
| Environnement | lab |
| Blueprints | NEXT-Migrate-Desktop_Final, NEXT-Migrate-FSVM, TaskMan |
| Marketplace | TaskMan |
| Applications déployées | Desktop04 à Desktop10, fileserver-vm |
| Applications système | Files, Infrastructure, Intelligent Operations, Self Service |

## Identités et accès

| Type | Éléments |
|---|---|
| Annuaire | ntnxlab (Active Directory) |
| Utilisateurs locaux | admin, admin-cn, admin-jp, admin-ko, catalog-images, lcm_service, ovasystemuser123 |
| Rôles | 61 rôles système, aucun rôle personnalisé |
| Politiques d'accès | Super Admin_acp, Self-Service Admin_acp, Project Manager_acp, ntnxlab admins, 2 × Role_Mapping_Prism_Admin, Role_Mapping_Prism_Viewer, View All Action Types and Trigger Types, nuCalmAcp-… |
| Catégories créées à la main | GROUPE_DEMO, CalmPolicyEngineVM |

## Points d'attention

- **Le projet NTNX est en état ERROR.** C'est le seul projet Self-Service. Le blueprint du dépôt (variable `NUTANIX_PROJET`) en dépend probablement.
- **Une deuxième VM `pc` (10.38.7.7) tourne sur PHX-SPOC002-3.** Ce Prism Central n'est pas celui qui gère les deux clusters (10.38.6.7). La configuration est dupliquée d'un cluster à l'autre : autoad, LinuxTools, Files et les postes de lab existent en double.
- **Plusieurs sous-réseaux étudiants réutilisent la plage IPAM de `secondary` sur d'autres VLAN.** C'est le cas de 10.38.6.128/25 et de 10.38.7.128/25. Cela fonctionne tant que les VLAN restent séparés, mais deux VM peuvent recevoir la même adresse.
- **Certaines VM étudiantes ont une adresse anormale.**
  - `g1-sed-vm2` n'a que des adresses APIPA (169.254.x.x) : pas de DHCP.
  - `g1-jesaispas` a l'adresse 103.38.6.143, qui ressemble à une faute de frappe pour 10.38.6.143.
  - `g1-tusaispas` est sur PHX-SPOC002-2 mais a une adresse en 10.38.7.x.
