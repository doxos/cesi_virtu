# Modèle de VM « Ubuntu 24.04 + Docker »

Préparation par le formateur, environ 20 minutes, dans Prism Central.

1. **Image Ubuntu** : *Images → Add Image → URL* :
   `https://cloud-images.ubuntu.com/noble/current/noble-server-cloudimg-amd64.img`,
   nommée **`ubuntu-24.04-cloudimg`** (nom attendu par le blueprint).
2. **VM de base** : créer une VM depuis cette image (2 vCPU, 4 Go de RAM, disque de 20 Go),
   sur le réseau qui a Internet (VLAN 25 sur le cluster A). Dans *Guest Customization*, choisir
   *Cloud-init* et coller [`cloud-init.yaml`](cloud-init.yaml).
3. **Vérification** : démarrer la VM, s'y connecter puis lancer `sudo docker run --rm hello-world`.
   Éteindre la VM.
4. **Modèle** : clic droit sur la VM → *Create VM Template*, nommé exactement
   **« Ubuntu 24.04 + Docker »** (le nom utilisé dans le tuto).

Les étudiants déploient ensuite leur VM depuis *Compute → Templates → Deploy VMs*.
