#!/usr/bin/env python3
"""Retire les secrets d'une sauvegarde de configuration OPNsense (config.xml)
avant de la donner à une IA. Usage :
    python3 nettoyer-opnsense.py config-opn-e07.xml > opnsense-propre.xml
Relisez toujours le résultat : ce script réduit le risque, il ne le supprime pas."""
import sys
import xml.etree.ElementTree as ET

# balises supprimées si leur nom contient l'un de ces mots
CONTIENT = ("pass", "secret", "psk", "presharedkey", "pre_shared_key", "privatekey", "bindpw", "otp_seed", "token")
# balises supprimées si leur nom est exactement l'un de ceux-ci (secrets ou blocs volumineux inutiles)
EXACT = {"key", "prv", "crt", "csr", "apikeys", "authorizedkeys", "community", "rrddata", "sysctl", "dhparam"}

def secret(tag):
    t = tag.lower()
    return t in EXACT or any(m in t for m in CONTIENT)

def nettoyer(elem, compteur):
    for enfant in list(elem):
        if secret(enfant.tag):
            elem.remove(enfant)
            compteur[0] += 1
        else:
            nettoyer(enfant, compteur)

if len(sys.argv) != 2:
    sys.exit(__doc__)
arbre = ET.parse(sys.argv[1])
compteur = [0]
nettoyer(arbre.getroot(), compteur)
ET.indent(arbre)
arbre.write(sys.stdout, encoding="unicode")
print(f"\n<!-- {compteur[0]} balises sensibles ou volumineuses retirées -->")
