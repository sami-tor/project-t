# `.ci/` — CI/CD helper scripts

Scripts used by the GitHub Actions workflows and local development to build, test, lint, and
verify the monorepo in the WSL2 Ubuntu environment. These are not part of the shipped product.

## Scripts

| Script | Purpose |
|---|---|
| `wsl_install*.sh` | WSL2 environment setup (one-time) |
| `wsl_env.sh` | Print WSL2 environment info |
| `wsl_probe.sh` | Probe installed toolchain versions |
| `wsl_rustup.sh` | Install rustup + stable toolchain with rustfmt and clippy |
| `generate.sh` | Run `buf generate` + `go mod tidy` |
| `api_go_tidy.sh` | Tidy and build the `api/go` module |
| `go_build.sh` | Vet, build, and test the entire Go workspace |
| `ai_build.sh` | Lint, test, and build the Python AI workspace |
| `parsers_build.sh` | Lint, test, and build the Rust parsers workspace |
| `parsers_fmt.sh` | Format the Rust parsers workspace |
| `ts_build.sh` | Lint, test, and build the TypeScript workspaces |
| `create_services.sh` | Generate the 7 Go service skeletons |
| `fix_*.sh` | One-time fix scripts (package.json, workspace yaml, npmrc) |

## Usage

Most scripts are invoked via `task` or `make` targets (see `Taskfile.yml` / `Makefile`). They
can also be run directly:

```bash
bash .ci/go_build.sh
bash .ci/ai_build.sh
bash .ci/parsers_build.sh
bash .ci/ts_build.sh
```
