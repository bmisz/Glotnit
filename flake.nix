{
  description = "A Go lang flake";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
  };

  outputs = { nixpkgs, ... }: {
    devShells = builtins.mapAttrs (system: pkgs: {
      default = pkgs.mkShell {
        packages = with pkgs; [
          go_1_27
          gopls
          delve
          goreleaser
          cobra-cli
          pnpm
          nodejs_26
        ];
        hardeningDisable = [ "fortify" ];
      };
    }) nixpkgs.legacyPackages;
  };
}