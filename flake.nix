{
  description = "A web controller for pdfpc";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        packages.default = pkgs.buildGoModule {
          pname = "pdfpc-controller";
          version = "0.1.0";
          src = ./.;

          vendorHash = null;

          nativeBuildInputs = [ pkgs.makeWrapper ];

          postInstall = ''
            wrapProgram $out/bin/pdfpc-controller \
              --prefix PATH : ${pkgs.lib.makeBinPath [ pkgs.pdfpc pkgs.dbus ]}
          '';
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            pdfpc
            dbus
          ];
        };
      }
    );
}
