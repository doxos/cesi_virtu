#!/bin/bash
# Lance le blueprint depuis un pipeline CI/CD (API Self-Service de Prism Central).
# Usage : PC=10.38.6.7 PC_USER=admin PC_PASS=... BP_NOM="Clicker CESI" GROUPE=3 DB_PASSWORD=... ./lancer-blueprint.sh
# À VALIDER sur votre Prism Central : la structure de l'API peut varier selon la version de Self-Service.
set -euo pipefail
: "${PC:?}" "${PC_USER:?}" "${PC_PASS:?}" "${BP_NOM:=Clicker CESI}" "${GROUPE:?}" "${DB_PASSWORD:?}"
API="https://${PC}:9440/api/nutanix/v3"
AUTH=(-k -s -u "${PC_USER}:${PC_PASS}" -H "Content-Type: application/json")

# 1. Retrouver le blueprint par son nom
BP=$(curl "${AUTH[@]}" -X POST "${API}/blueprints/list" \
  -d "{\"kind\":\"blueprint\",\"filter\":\"name==${BP_NOM}\"}")
BP_UUID=$(echo "$BP" | python3 -c 'import json,sys;print(json.load(sys.stdin)["entities"][0]["metadata"]["uuid"])')

# 2. Récupérer le profil et les variables modifiables au lancement
RT=$(curl "${AUTH[@]}" "${API}/blueprints/${BP_UUID}/runtime_editables")
PROFIL=$(echo "$RT" | python3 -c 'import json,sys;print(json.load(sys.stdin)["resources"][0]["app_profile_reference"]["uuid"])')

# 3. Construire les valeurs des variables GROUPE et DB_PASSWORD
VARS=$(echo "$RT" | GROUPE="$GROUPE" DB_PASSWORD="$DB_PASSWORD" python3 -c '
import json,os,sys
r=json.load(sys.stdin)["resources"][0]["runtime_editables"]
out=[]
for v in r.get("variable_list",[]):
    if v["name"] in ("GROUPE","DB_PASSWORD"):
        v["value"]={"value":os.environ[v["name"]]}
        out.append(v)
print(json.dumps(out))')

# 4. Lancer l'application
NOM_APP="clicker-g${GROUPE}-$(date +%H%M%S)"
curl "${AUTH[@]}" -X POST "${API}/blueprints/${BP_UUID}/simple_launch" -d "{
  \"spec\": {
    \"app_name\": \"${NOM_APP}\",
    \"app_description\": \"Lancé par le pipeline\",
    \"app_profile_reference\": {\"kind\": \"app_profile\", \"uuid\": \"${PROFIL}\"},
    \"runtime_editables\": {\"variable_list\": ${VARS}}
  }
}" | python3 -c 'import json,sys;d=json.load(sys.stdin);print("Lancement demandé :", d.get("status",{}).get("request_id", d))'
echo "Suivi : Prism Central → Self-Service → Applications → ${NOM_APP}"
