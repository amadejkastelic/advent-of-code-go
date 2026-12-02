{ pkgs, version, ... }:
pkgs.buildGoModule {
  pname = "advent-of-code";
  version = version;
  src = ./..;
  vendorHash = "sha256-PW8ZywwJV3eYDQkohXRohjhAocWK+sj08S+RfOt18F4=";
  tags = [ "lpsolve" ];
  doCheck = true;
  buildInputs = [ pkgs.lp_solve ];
  env = {
    CGO_CFLAGS = "-I${pkgs.lp_solve}/include/lpsolve";
    CGO_LDFLAGS = "-L${pkgs.lp_solve}/lib -llpsolve55";
  };
  subPackages = [ "cmd/advent-of-code" ];
}
