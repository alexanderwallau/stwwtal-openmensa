# stwwtal-openmensa

An [OpenMensa](https://openmensa.org/) compatible menu server for the Studierendenwerk Wuppertal.

Use `--cache-dir /path/to/cache` to retain fetched menus across restarts. The
NixOS module and Docker image enable this by default using
`/var/lib/stwwtal-openmensa`; Docker Compose stores it in the named
`stwwtal-openmensa-cache` volume.

Available locations:

- Mensa ME 02
- C@feteria ME 03
- Kneipe ME 04
- Mensa Hochschule für Musik und Tanz
- Cafeteria Campus Freudenberg FME
- Bistro am Haspel
- Cafeteria Sport + Design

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
