{
  pkgs ? import <nixpkgs> { },
}:

pkgs.buildGoModule {
  name = "leveldb-cli";
  version = "1.0.0";

  src = ./.;

  vendorHash = "sha256-b25hlPQft9iKyIw6E9jtORBgoLPnNa4+Z5QoeFoayfc=";
}
