#!/bin/sh
set -eu
# Render patroni.yml from template using env vars (no gettext/envsubst in alpine python image; use python).
python3 - <<'PY'
import os, pathlib
tmpl = pathlib.Path("/etc/patroni/patroni.yml.tmpl").read_text()
out = os.path.expandvars(tmpl)
pathlib.Path("/etc/patroni/patroni.yml").write_text(out)
print("rendered /etc/patroni/patroni.yml for", os.environ.get("PATRONI_NAME"))
PY
chmod 700 /var/lib/postgresql/data 2>/dev/null || true
exec patroni /etc/patroni/patroni.yml
