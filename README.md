# stwwtal-openmensa

An [OpenMensa](https://openmensa.org/) compatible menu server for the Studierendenwerk Wuppertal.

## NixOS

```nix
{
  inputs.stwwtal-openmensa.url = "github:alexanderwallau/stwwtal-openmensa";

  imports = [ inputs.stwwtal-openmensa.nixosModules.default ];

  services.stwwtal-openmensa = {
    enable = true;
    package = inputs.stwwtal-openmensa.packages.${pkgs.system}.default;
  };
}
```
