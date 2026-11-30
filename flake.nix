{
  description = "North West Publisher App dev environment (CouchDB, Caddy, Go)";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";

  inputs.nix-vite-plus = {
    url = "github:ryoppippi/nix-vite-plus";
    inputs.nixpkgs.follows = "nixpkgs";
  };

  inputs.go-overlay = {
    url = "github:purpleclay/go-overlay";
    inputs = {
      nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      self,
      nixpkgs,
      nix-vite-plus,
      go-overlay,
    }:
    let
      GO_VERSION = "1.27.4";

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
            pkgs = import nixpkgs {
              inherit system;
              overlays = [
                go-overlay.overlays.default
                nix-vite-plus.overlays.default
              ];
            };
          }
        );
    in
    {
      devShells = forAllSystems (
        { pkgs, system }: {
          default = pkgs.mkShell {
            name = "north-west-publisher-app";

            packages = (
              with pkgs;
              [
                couchdb3
                caddy
                go-bin.versions.${GO_VERSION}
                air
                vite-plus
                just
                air
              ]
            );

            shellHook = ''
              # Local, git-ignored state for CouchDB and nginx.
              export DEV_STATE_DIR="$PWD/.dev"
              export COUCHDB_DATA_DIR="$DEV_STATE_DIR/couchdb/data"
              export COUCHDB_LOG_DIR="$DEV_STATE_DIR/couchdb/log"
              # mkdir -p "$COUCHDB_DATA_DIR" "$COUCHDB_LOG_DIR" "$NGINX_STATE_DIR"/{logs,temp}

              echo "CouchDB: $(couchdb --version 2>/dev/null || echo 'available')"
              echo "Caddy:   $(caddy -v 2>&1)"
              echo "go:      $(go version)"
            '';
          };
        }
      );

      formatter = forAllSystems ({ pkgs, ... }: pkgs.nixpkgs-fmt);
    };
}
