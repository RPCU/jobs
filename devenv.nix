{
  pkgs,
  ...
}:
{
  packages = with pkgs; [
    go
    gofumpt
    golines
  ];

  # Made-up jobs, no login, nothing fetched or sent: `go run .` then http://127.0.0.1:8080
  env.JOBS_DEMO = "true";
}
