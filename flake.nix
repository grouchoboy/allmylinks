{
  description = "Development shell for allmylinks";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  };

  outputs = { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      devShells = forAllSystems (system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go
              golangci-lint
              govulncheck
              sqlc
              go-migrate
              hurl
              nodejs
              sqlite
              (runCommand "sqlite-alias" {} ''
                mkdir -p $out/bin
                ln -s ${pkgs.sqlite}/bin/sqlite3 $out/bin/sqlite
              '')
            ];
          };
        });
    };
}
