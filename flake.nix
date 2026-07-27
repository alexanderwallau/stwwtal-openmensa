{
  description = "An OpenMensa-compatible web server for Studierendenwerk Wuppertal";

  inputs.nixpkgs.url = "nixpkgs/nixos-unstable";

  outputs = { self, nixpkgs }:
    let
      lastModifiedDate = self.lastModifiedDate or self.lastModified or "19700101";
      version = builtins.substring 0 8 lastModifiedDate;

      supportedSystems = [ "x86_64-linux" "x86_64-darwin" "aarch64-linux" "aarch64-darwin" ];
      forAllSystems = nixpkgs.lib.genAttrs supportedSystems;
      nixpkgsFor = forAllSystems (system: import nixpkgs { inherit system; });
    in
    {
      packages = forAllSystems (system:
        let
          pkgs = nixpkgsFor.${system};
          stwwtal-openmensa = pkgs.buildGoModule {
            pname = "stwwtal-openmensa";
            inherit version;
            src = ./.;
            vendorHash = null;
          };
        in
        {
          inherit stwwtal-openmensa;
          default = stwwtal-openmensa;
        });

      devShells = forAllSystems (system:
        let pkgs = nixpkgsFor.${system}; in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [ go gopls gotools go-tools ];
          };
        });

      nixosModules.default = import ./nix/module.nix;

      defaultPackage = forAllSystems (system: self.packages.${system}.default);
    };
}
