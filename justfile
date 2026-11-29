flake:
  nix develop

# Needs root to bind 80/443; run inside `nix develop`.
caddy:
  sudo env "PATH=$PATH" caddy run --config ./.config/caddy/Caddyfile --adapter caddyfile

# Apply pending CouchDB migrations from data/migrations (CouchDB must be running).
migrate:
  cd data && go run ./cmd/migrate up

# Revert the newest N applied CouchDB migrations (default 1).
migrate-down steps="1":
  cd data && go run ./cmd/migrate down {{steps}}

# Show which CouchDB migrations are applied or pending.
migrate-status:
  cd data && go run ./cmd/migrate status

# Create the CouchDB config on first run; an existing local.ini is left alone.
# (ini files can't expand env vars and CouchDB starts inside the Nix store,
# so the paths must be absolute and are written here.)
couchdb-config:
  #!/usr/bin/env bash
  set -euo pipefail
  state="${DEV_STATE_DIR:-$PWD/.config}/couchdb"
  ini="$state/local.ini"
  if [ -f "$ini" ]; then
    exit 0
  fi
  data="${COUCHDB_DATA_DIR:-$state/data}"
  log="${COUCHDB_LOG_DIR:-$state/log}"
  mkdir -p "$data" "$log"
  # Local-only dev settings; the admin password is not a secret.
  cat > "$ini" <<EOF
  [couchdb]
  database_dir = $data
  view_index_dir = $data

  [chttpd]
  bind_address = 127.0.0.1
  port = 5984

  [admins]
  admin = admin

  [log]
  file = $log/couch.log
  level = info
  EOF
  echo "created $ini"

couchdb: couchdb-config
  #!/usr/bin/env bash
  set -euo pipefail
  state="${DEV_STATE_DIR:-$PWD/.config}/couchdb"
  export COUCHDB_INI_FILES="$state/local.ini"
  exec couchdb

