# Paramètres de lancement du blueprint (calm launch bp ... -l blueprint/lancement.py)
# GROUPE et DB_PASSWORD viennent des variables d'environnement du pipeline.
import os

variable_list = [
    {"value": {"value": os.environ.get("GROUPE", "1")}, "context": "Default", "name": "GROUPE"},
    {"value": {"value": os.environ.get("DB_PASSWORD", "")}, "context": "Default", "name": "DB_PASSWORD"},
]
