"""
Blueprint Self-Service (ex-Calm) « Clicker CESI » — Calm DSL.

Création sur Prism Central :
    calm create bp -f blueprint/blueprint.py -n "Clicker CESI" --force
Lancement :
    calm launch bp "Clicker CESI" -a clicker-g3 -l blueprint/lancement.py

Les noms propres au lab se règlent par variables d'environnement (valeurs par défaut ci-dessous).
Le mot de passe SSH n'est jamais écrit dans le dépôt : il vient de CLICKER_SSH_PASSWORD.
"""
import os

from calm.dsl.builtins import (
    AhvVm,
    AhvVmDisk,
    AhvVmGC,
    AhvVmNic,
    AhvVmResources,
    Blueprint,
    CalmTask,
    CalmVariable,
    Deployment,
    Metadata,
    Package,
    Profile,
    Ref,
    Service,
    Substrate,
    action,
    basic_cred,
    readiness_probe,
    ref,
)

# --- Réglages du lab -------------------------------------------------------
PROJET = os.environ.get("CLICKER_PROJET", "default")
CLUSTER = os.environ.get("CLICKER_CLUSTER", "PHX-SPOC002-2")          # nom du cluster dans Prism Central
SUBNET = os.environ.get("CLICKER_SUBNET", "Secondary")               # subnet qui a Internet (VLAN 25 ou 31)
IMAGE = os.environ.get("CLICKER_IMAGE", "ubuntu-24.04-cloudimg")     # image Ubuntu 24.04 (cloud image) dans Prism Central
SSH_USER = os.environ.get("CLICKER_SSH_USER", "etudiant")
SSH_PASSWORD = os.environ.get("CLICKER_SSH_PASSWORD", "a-remplacer")
DEPOT_RAW = "https://raw.githubusercontent.com/doxos/cesi_virtu/main"

ICI = os.path.dirname(os.path.abspath(__file__))
SCRIPTS = os.path.join(ICI, "scripts")

Etudiant = basic_cred(SSH_USER, SSH_PASSWORD, name="etudiant", type="PASSWORD", default=True)


class Clicker(Service):
    """Le jeu Clicker CESI (stack Docker : jeu + PostgreSQL)."""

    @action
    def EtatDuJeu():
        """Affiche l'état des conteneurs et du jeu."""
        CalmTask.Exec.ssh(name="Etat", filename=os.path.join(SCRIPTS, "etat.sh"), cred=ref(Etudiant))


class ClickerPackage(Package):
    services = [ref(Clicker)]

    @action
    def __install__():
        CalmTask.Exec.ssh(name="Installer le jeu", filename=os.path.join(SCRIPTS, "install.sh"), cred=ref(Etudiant))

    @action
    def __uninstall__():
        CalmTask.Exec.ssh(name="Supprimer le jeu", filename=os.path.join(SCRIPTS, "uninstall.sh"), cred=ref(Etudiant))


class ClickerVmResources(AhvVmResources):
    memory = 4
    vCPUs = 2
    cores_per_vCPU = 1
    disks = [AhvVmDisk.Disk.Scsi.cloneFromImageService(IMAGE, bootable=True)]
    nics = [AhvVmNic.NormalNic.ingress(SUBNET, cluster=CLUSTER)]
    # Même configuration que le modèle (template/cloud-init.yaml) : utilisateur SSH et Docker
    guest_customization = AhvVmGC.CloudInit(
        config={
            "user": SSH_USER,
            "password": SSH_PASSWORD,
            "chpasswd": {"expire": False},
            "ssh_pwauth": True,
            "packages": ["docker.io", "docker-compose-v2"],
            "runcmd": [
                "systemctl enable --now docker",
                "usermod -aG docker " + SSH_USER,
            ],
        }
    )


class ClickerVm(AhvVm):
    name = "clicker-g@@{GROUPE}@@-@@{calm_array_index}@@"
    resources = ClickerVmResources


class ClickerSubstrate(Substrate):
    os_type = "Linux"
    provider_type = "AHV_VM"
    provider_spec = ClickerVm
    readiness_probe = readiness_probe(
        connection_type="SSH",
        connection_port=22,
        credential=ref(Etudiant),
        disabled=False,
        retries="10",
        delay_secs="30",
        address="@@{platform.status.resources.nic_list[0].ip_endpoint_list[0].ip}@@",
    )


class ClickerDeployment(Deployment):
    packages = [ref(ClickerPackage)]
    substrate = ref(ClickerSubstrate)


class Default(Profile):
    deployments = [ClickerDeployment]

    GROUPE = CalmVariable.Simple.string("1", label="Numéro du groupe (1 à 6)", runtime=True, is_mandatory=True)
    DB_PASSWORD = CalmVariable.Simple.Secret.string("", label="Mot de passe de la base", runtime=True, is_mandatory=True)
    DEPOT_RAW = CalmVariable.Simple.string(DEPOT_RAW, label="Dépôt GitHub (fichiers bruts)")

    @action
    def RedemarrerLeJeu():
        """Redémarre la stack ; les scores sont conservés."""
        CalmTask.Exec.ssh(name="Redemarrer", filename=os.path.join(SCRIPTS, "redemarrer.sh"), target=ref(Clicker), cred=ref(Etudiant))

    @action
    def EtatDuJeu():
        """Affiche l'état du jeu et son URL."""
        CalmTask.Exec.ssh(name="Etat", filename=os.path.join(SCRIPTS, "etat.sh"), target=ref(Clicker), cred=ref(Etudiant))


class ClickerCesi(Blueprint):
    """Clicker CESI : VM Ubuntu + Docker, jeu web + PostgreSQL, pour la démo de bascule."""

    credentials = [Etudiant]
    services = [Clicker]
    packages = [ClickerPackage]
    substrates = [ClickerSubstrate]
    profiles = [Default]


class BlueprintMetadata(Metadata):
    project = Ref.Project(PROJET)
