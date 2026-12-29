#!/bin/sh
# Tests scripts/redact.jq. POSIX sh; run from the repo root.
# "~" splits each key shape so the source holds no literal credential (GitHub push protection rejects them).
set -u
fails=0
secret_env=plainlookingvaluefromenv
redact() { printf '%s' "$1" | tr -d '~' | jq -R . | MY_SERVICE_TOKEN=$secret_env jq -r -f scripts/redact.jq; }
A=abcdefghijklmnopqrstuvw5

# Each line holds LEAK; the output must not.
while IFS= read -r line; do
  in=$(printf '%s' "$line" | sed "s/@A/$A/g")
  want=$(printf '%s' "$in" | tr -d '~' | sed 's/.*{{\(.*\)}}.*/\1/')
  out=$(redact "$(printf '%s' "$in" | sed 's/{{//; s/}}//')")
  case "$out" in
    *"$want"*) echo "FAIL - leaked: $out"; fails=$((fails + 1)) ;;
    *REDACTED*) echo "ok   - masked: $out" ;;
    *) echo "FAIL - no marker: $out"; fails=$((fails + 1)) ;;
  esac
done <<'LINES'
export HF_TOKEN="{{h~f_@A}}"
the key h~f_{{@A}} is mine
s~k_live_{{@A}}
r~k_live_{{@A}}
g~ldt-{{@A}}
py~pi-{{@A}}
ts~key-auth-{{@A}}
S~G.{{@A.@A}}
ya~29.{{@A}}
xa~pp-1-{{A012345678}}
ATA~TT3{{@A}}
https://hooks.slack.com/services/{{T0000/B0000/abcd}}
DB_PASSWORD={{hunter}}
DB_PASS={{hunter,2;x}}
password: {{hunter2}}
the password is {{hunter2}}
the password is `{{hunter2}}`
Password = '{{it has spaces}}'
apiKey: "{{abc}}"
"DB_PASSWORD": "{{abc}}"
{\"clientSecret\": \"{{abc}}\"}
AccountKey={{abc/def+ghi==}};EndpointSuffix=core
curl -u admin:{{hunter}} https://example.com
curl -H "Authorization: Basic {{YWRtaW46aHVudGVy}}"
curl -H "X-Api-Key: {{abc123}}"
curl -H "Cookie: {{session=abc}}"
tool --password {{hunter2}} run
sshpass -p {{hunter2}} ssh host
https://example.com/f?a=1&sig={{abcdef}}
postgres://app:{{hunter}}@db/app
echo {{plainlookingvaluefromenv}}
-----BEGIN RSA PRIVATE KEY-----\n{{MIIabc}}
cat > .npmrc\nn~pm_{{@A}}\n
s~k-{{@A}}
\ns~k-{{@A}}
foo_n~pm_{{@A}}
gl~sa_{{@A}}
12345678:A~A{{abcdefghijklmnopqrstuvwxyz0123456789}}
password: "{{cut off before the quote}}
PASSWORD="{{ab\"cd99xyz}}"
DBPASS={{hunter}}
STRIPE_KEY={{abcxyz}}
API_KEY_PROD={{abcxyz}}
PASSWORD={{$ecret99x}}
aws_secret_access_key: {{abcdefghij/klmnopqrstuvw}}
**password:** {{hunter22}}
{"name":"DB_PASSWORD","value":"{{hunter}}"}
os.environ["API_KEY"]="{{abc}}"
<password>{{hunter}}</password>
password: |-\n  {{hunter22}}
mysql -u root -p{{hunter}} app
docker login -u me -p {{hunter}} registry
curl -su admin:{{hunter}} https://example.com
postgres://app:{{hu@nter}}@db/app
wJalrXUtnFEMI/{{K7MDENG/bPxRfiCYabcdefghij}}
random {{aB3dE5fG7hI9jK1lM3nO5pQ7rS9tU1vW}}
LINES

# Each line must come out unchanged.
while IFS= read -r line; do
  out=$(redact "$line")
  if [ "$out" = "$line" ]; then echo "ok   - kept: $line"; else echo "FAIL - changed: $line -> $out"; fails=$((fails + 1)); fi
done <<'LINES'
commit 299299872aea43c2e6f4d1924fdd5160a3142013
session 8019d715-e7b9-40b3-88c9-0e6a0db04ee7
{"input_tokens": 123456, "output_tokens":99}
max_tokens=4096
Secret: the team agreed to rotate it
the token is read from the keychain
token: string
if token == nil {
password=$DB_PASSWORD
--token <TOKEN>
docker run -u node:node image
git push -u origin:main
const token = readToken(file)
secret = config.secret
pwd=/tmp/project2/x
pass=70 fail=0
MAX_TOKEN_COUNT=4096
npm_config_registry_override_value
docs/ADR-0012-Use-Postgres-16-For-Event-Storage.md
https://example.com/?code=404
Bearer tokens are used
- **Credentials:** /etc/app2/creds.json (mode 600)
see [Password:\n] then step2-of-setup
basic understanding of authorization
rpir/changes/2026-12-12-correction-rules/spec.md
TestClaimTakesOverAManualAssigneeOnTheBoard
https://example.com/a?page=2
me@example.com
LINES

out=$(printf '{"token=abc":["password=abc"],"n":1}' | jq -c -f scripts/redact.jq)
if [ "$out" = '{"token=[REDACTED]":["password=[REDACTED]"],"n":1}' ]; then echo "ok   - keys and nested strings"; else echo "FAIL - keys and nested strings: $out"; fails=$((fails + 1)); fi

[ "$fails" -eq 0 ] || { echo "$fails redact test(s) failed"; exit 1; }
echo "all redact tests passed"
