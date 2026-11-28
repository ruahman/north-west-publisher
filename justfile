flake:
  nix develop

# Needs root to bind 80/443; run inside `nix develop`.
caddy:
  sudo env "PATH=$PATH" caddy run --config ./Caddyfile --adapter caddyfile
