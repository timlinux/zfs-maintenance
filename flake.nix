{
  description = "ZFS Status Panel - A Go application with Ice UI for ZFS monitoring and maintenance";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
        
        zfs-status-panel = pkgs.buildGoModule {
          pname = "zfs-status-panel";
          version = "0.1.0";
          
          src = ./.;
          
          vendorHash = null;
          
          buildInputs = with pkgs; [
            zfs
            pkg-config
          ];
          
          nativeBuildInputs = with pkgs; [
            pkg-config
          ];
          
          meta = {
            description = "ZFS Status Panel with health monitoring and maintenance utilities";
            homepage = "https://github.com/yourusername/zfs-status-panel";
            license = pkgs.lib.licenses.mit;
          };
        };
        
      in
      {
        packages = {
          default = zfs-status-panel;
          zfs-status-panel = zfs-status-panel;
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            # Go development
            go
            gopls
            golangci-lint
            gotools
            
            # ZFS tools
            zfs
            
            # System tools
            pkg-config
            
            # Development tools
            git
            gnumake
          ];
          
          shellHook = ''
            echo "ZFS Status Panel Development Environment"
            echo "======================================="
            echo "Available commands:"
            echo "  go run .          - Run the application"
            echo "  go test ./...     - Run tests"
            echo "  go mod tidy       - Clean up dependencies"
            echo "  make build        - Build the application"
            echo "  make install      - Install the application"
            echo ""
            echo "ZFS Commands available:"
            echo "  zpool status      - Check pool status"
            echo "  zfs list          - List filesystems"
            echo "  zpool iostat      - I/O statistics"
            echo ""
          '';
        };

        apps.default = {
          type = "app";
          program = "${zfs-status-panel}/bin/zfs-status-panel";
        };
      }
    );
}