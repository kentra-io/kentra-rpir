# Masks credentials in every string of its input, object keys included.
def mask: "[REDACTED]";

def envSecrets:
  [ $ENV | to_entries[]
    | select(.key | test("(TOKEN|SECRET|PASSWORD|PASSWD|PASSPHRASE|API_?KEY|ACCESS_KEY|PRIVATE_KEY|CREDENTIALS?)$"; "i"))
    | .value | select(length >= 12 and (startswith("/") | not)) ]
  | sort_by(-length);

def secretName:
  "(?:token|(?:password|passwd|passphrase|(?<=[_;-])pwd|db_?pass|(?<![a-z])pass|secret|credential|(?:api|access|private|secret|signing|encryption|auth|account)[_-]?key)s?|(?-i:[A-Z0-9]_KEY))(?-i:(?:_[A-Z0-9]+)*)";
def nameEnd: "\\\\?[\"']?\\]?";
def notPlaceholder: "(?!\\$(?-i:[A-Z_{(][A-Z0-9_]*\\b)|<|\\[REDACTED)";
def bare: "[^\\s\"'`\\\\]";

def redact($env):
  reduce $env[] as $v (.; split($v) | join(mask))
  | gsub("-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----(?:[\\s\\S]*?-----END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----|[A-Za-z0-9+/=\\s\\\\]*)"; "[REDACTED PRIVATE KEY]")
  | gsub("github_pat_[A-Za-z0-9_]{20,}|gh[oprsu]_[A-Za-z0-9]{20,}|sk-ant-[A-Za-z0-9_-]{20,}|gl(?:pat|dt|rt|cbt|ptt|ft|imt|agent|soat)-[A-Za-z0-9_.-]{20,}"; mask)
  | gsub("(?:(?<![A-Za-z0-9_])|(?<=\\\\[nrt]))sk-[A-Za-z0-9_-]{20,}"; mask)
  | gsub("(?:[rs]k_(?:live|test)_|whsec_|hf_|npm_|rubygems_|pypi-|dckr_pat_|do[opr]_v1_|shp(?:at|ca|pa|ss)_|lin_(?:api|oauth)_|ntn_|hvs\\.|tskey-|ATATT|GOCSPX-|ya29\\.|glsa_|figd_|nfp_|sbp_|sb_secret_|r8_|nvapi-|sntrys_|dp\\.(?:st|pt)\\.)(?=[A-Za-z0-9_.=-]*[A-Z0-9])[A-Za-z0-9_.=-]{20,}"; mask)
  | gsub("A[KS]IA[0-9A-Z]{16}|AIza[A-Za-z0-9_-]{30,}|AGE-SECRET-KEY-1[0-9A-Z]{20,}|(?:xox[a-z]|xapp)-[A-Za-z0-9-]{10,}|SG\\.[A-Za-z0-9_-]{16,}\\.[A-Za-z0-9_-]{16,}|\\d{8,10}:AA[A-Za-z0-9_-]{30,}|[MNO][A-Za-z0-9_-]{23,27}\\.[A-Za-z0-9_-]{6}\\.[A-Za-z0-9_-]{27,}"; mask)
  | gsub("eyJ[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]+\\.[A-Za-z0-9_-]*"; mask)
  | gsub("(?<k>hooks\\.slack\\.com/(?:services|workflows)/|discord(?:app)?\\.com/api/webhooks/)[^\\s\"\\\\]+"; .k + mask)
  | gsub("://[^/\\s\"\\\\]+@"; "://" + mask + "@")
  | gsub("(?<k>[?&](?:sig|signature|key|code|X-Amz-Signature)=)[^&\\s\"\\\\]{6,}"; .k + mask; "i")
  | gsub("(?<k>cookie\\\\?[\"']?\\s*:\\s*\\\\?[\"']?)[^\\n\"'\\\\]*=[^\\n\"'\\\\]+"; .k + mask; "i")
  | gsub("(?<k>authorization" + nameEnd + "\\s*[:=]\\s*\\\\?[\"']?(?:basic|bearer|token|digest|apikey)\\s+)" + bare + "+"; .k + mask; "i")
  | gsub("(?<k>authorization" + nameEnd + "\\s*[:=]\\s*\\\\?[\"']?)(?=" + bare + "*\\d)" + bare + "{8,}"; .k + mask; "i")
  | gsub("(?<k>bearer\\s+)(?=[^\\s\"]*\\d|[^\\s\"]{16})[A-Za-z0-9._~+/=-]{8,}"; .k + mask; "i")
  | gsub("(?<k>" + secretName + nameEnd + "\\s*(?::=|=>|[:=])\\s*)(?<q>\\\\?[\"'])(?:(?!\\k<q>)(?:\\\\.|[^\\n]))+(?:\\k<q>|\\z)"; .k + .q + mask + .q; "i")
  | gsub("(?<k>" + secretName + nameEnd + "=)(?![=~>]|\\d{1,5}\\b)" + notPlaceholder + bare + "+"; .k + mask; "i")
  | gsub("(?<k>" + secretName + nameEnd + "\\s*=\\s*)(?![=~>])" + notPlaceholder + "(?=" + bare + "*\\d)" + bare + "{6,}"; .k + mask; "i")
  | gsub("(?<k>" + secretName + nameEnd + "(?:\\s*:\\*{0,2}(?:\\s*[|>][+-]?(?:\\s|\\\\n)+|[ \\t]+`|[ \\t]*(?![~/]))|\\s+is:?\\s+[\"'`]?))" + notPlaceholder + "(?=" + bare + "*\\d|" + bare + "{20})" + bare + "{6,}"; .k + mask; "i")
  | gsub("(?<k>" + secretName + nameEnd + "(?:[\\s,]|\\\\n)*\\\\?[\"']?value\\\\?[\"']?\\s*[:=]\\s*\\\\?[\"']?)" + notPlaceholder + bare + "+"; .k + mask; "i")
  | gsub("(?<k><[a-z:_-]*" + secretName + ">)[^<\\s]+(?=</)"; .k + mask; "i")
  | gsub("(?<k>(?<![a-z-])--?(?:[a-z-]*" + secretName + ")\\s+[\"']?)" + notPlaceholder + "(?=" + bare + "*\\d)" + bare + "+"; .k + mask; "i")
  | gsub("(?<k>sshpass\\s+-p\\s*[\"']?|\\b(?:mysql|mysqldump|mariadb)\\b[^\\n|;]*?\\s-p[\"']?|\\blogin\\b[^\\n|;]*?\\s-p\\s+[\"']?)" + notPlaceholder + bare + "+"; .k + mask)
  | gsub("(?<k>\\bcurl\\b[^\\n]*?\\s(?:-[a-zA-Z]*u|--user)[ =]?[\"']?[^\\s:\"'$]+:)" + notPlaceholder + bare + "+"; .k + mask)
  | gsub("(?<![A-Za-z0-9+/=_-])(?=[A-Za-z0-9+/]{40}(?![A-Za-z0-9+/=_-]))(?=[A-Z0-9+/]*[a-z])(?=[a-z0-9+/]*[A-Z])(?=[A-Za-z+/]*\\d)[A-Za-z0-9+/]{40}"; mask)
  | gsub("(?<![A-Za-z0-9_-])(?=[A-Za-z0-9_-]{32})(?=[A-Za-z0-9_-]*[A-Za-z0-9]{20})(?=[A-Z0-9_-]*[a-z])(?=[a-z0-9_-]*[A-Z])(?=(?:[A-Za-z_-]*\\d){3})[A-Za-z0-9_-]+"; mask);

envSecrets as $env
| walk(if type == "string" then redact($env)
       elif type == "object" then with_entries(.key |= redact($env))
       else . end)
