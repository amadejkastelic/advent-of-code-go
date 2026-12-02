{ pkgs, version, ... }:
pkgs.buildGoModule {
  pname = "advent-of-code";
  version = version;
  src = ./..;
  vendorHash = "sha256-vWXyV85XnIFIlaSW+rNb3I0lDo3Wwu/YHNNCyg4g1PM=";
  tags = [ "lpsolve" ];
  doCheck = true;
  buildInputs = [ pkgs.lp_solve ];
  env = {
    CGO_CFLAGS = "-I${pkgs.lp_solve}/include/lpsolve";
    CGO_LDFLAGS = "-L${pkgs.lp_solve}/lib -llpsolve55";
  };
  subPackages = [ "cmd/advent-of-code" ];
}
