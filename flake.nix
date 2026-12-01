{
  description = "Advent of Code solutions in Go";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs/nixpkgs-unstable";

    pre-commit-hooks = {
      url = "github:cachix/git-hooks.nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    nix-github-actions = {
      url = "github:nix-community/nix-github-actions";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs =
    {
      self,
      nixpkgs,
      pre-commit-hooks,
      nix-github-actions,
      ...
    }:
    let
      supportedSystems = [
        "x86_64-linux"
        "aarch64-linux"
        "aarch64-darwin"
      ];

      forAllSystems =
        f:
        builtins.listToAttrs (
          map (system: {
            name = system;
            value = f system;
          }) supportedSystems
        );

      perSystem =
        system:
        let
          pkgs = import nixpkgs {
            inherit system;
          };

          buildDeps = [
            pkgs.git
            pkgs.go
            pkgs.gnumake
            pkgs.lp_solve
          ];

          devDeps = buildDeps ++ [
            pkgs.golangci-lint
            pkgs.delve
            pkgs.gopls
            pkgs.golines
          ];

          shellHook = ''
            export CGO_CFLAGS="-I${pkgs.lp_solve}/include/lpsolve"
            export CGO_LDFLAGS="-L${pkgs.lp_solve}/lib -llpsolve55"
            export LD_LIBRARY_PATH="${pkgs.lp_solve}/lib:''${LD_LIBRARY_PATH:-}"
          '';

          preCommitCheck = import ./nix/pre-commit.nix {
            inherit pkgs shellHook;
            preCommitHooks = pre-commit-hooks.lib.${system};
          };

          package = import ./nix/package.nix {
            inherit pkgs;
            version = "0.0.1";
          };
        in
        {
          packages.default = package;
          devShells.default = import ./nix/dev-shell.nix {
            inherit pkgs;
            deps = devDeps;
            preCommitCheck = preCommitCheck;
            extraShellHook = shellHook;
          };
          checks.pre-commit-check = preCommitCheck;
        };

    in
    {
      packages = forAllSystems (system: (perSystem system).packages);
      devShells = forAllSystems (system: (perSystem system).devShells);
      checks = forAllSystems (system: (perSystem system).checks);

      githubActions = nix-github-actions.lib.mkGithubMatrix {
        checks = {
          x86_64-linux = self.packages.x86_64-linux;
          aarch64-linux = self.packages.aarch64-linux;
          aarch64-darwin = self.packages.aarch64-darwin;
        };
        # nix-github-actions pins macos-14, which GitHub retired on 2026-11-02
        platforms = nix-github-actions.lib.githubPlatforms // {
          aarch64-darwin = "macos-latest";
        };
      };
    };
}
