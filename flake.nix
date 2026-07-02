{
  description = "mihomo proxy installer — 交互式 Go CLI";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = import nixpkgs { inherit system; };
      in
      {
        packages.default = pkgs.buildGoModule {
          name = "proxy-installer";
          src = ./.;
          vendorHash = "sha256-J+Z0ofOCVAUAu91FaW/nYRvnBCzsrxlbKk4mai6cWzE=";

          ldflags = [ "-s" "-w" ];

          meta = {
            description = "mihomo proxy installer — 交互式 Go CLI";
            mainProgram = "proxy-installer";
          };
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            golangci-lint
            nixfmt
          ];

          shellHook = ''
            export GOPATH="$HOME/go"
            export PATH="$GOPATH/bin:$PATH"
            export PROXY_INSTALLER_ROOT="$PWD/.test-root"
          '';
        };

        formatter = pkgs.nixfmt;
      }
    );
}
