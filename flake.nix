{
  description = "North West Publisher App dev environment (CouchDB, nginx, Go)";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  inputs.nix-vite-plus = {
    url = "github:ryoppippi/nix-vite-plus";
    inputs.nixpkgs.follows = "nixpkgs";
  };

  outputs =
    {
      self,
      nixpkgs,
      nix-vite-plus,
    }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems =
        f:
        nixpkgs.lib.genAttrs systems (
          system:
          f {
            inherit system;
            pkgs = import nixpkgs { inherit system; };
          }
        );
    in
    {
      devShells = forAllSystems (
        { pkgs, system }: {
          default = pkgs.mkShell {
            name = "north-west-publisher-app";

            packages =
              (with pkgs; [
                couchdb3
                caddy
                just
              ])
              ++ [
                nix-vite-plus.packages.${system}.default
              ];

            shellHook = ''
              # Local, git-ignored state for CouchDB and nginx.
              export DEV_STATE_DIR="$PWD/.dev"
              export COUCHDB_DATA_DIR="$DEV_STATE_DIR/couchdb/data"
              export COUCHDB_LOG_DIR="$DEV_STATE_DIR/couchdb/log"
              export NGINX_STATE_DIR="$DEV_STATE_DIR/nginx"
              mkdir -p "$COUCHDB_DATA_DIR" "$COUCHDB_LOG_DIR" "$NGINX_STATE_DIR"/{logs,temp}

              echo "CouchDB: $(couchdb --version 2>/dev/null || echo 'available')"
              echo "nginx:   $(nginx -v 2>&1)"
              echo "go:      $(go version)"
            '';
          };
        }
      );

      formatter = forAllSystems ({ pkgs, ... }: pkgs.nixpkgs-fmt);
    };
}
