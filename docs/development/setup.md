# Development environment setup (WSL2 Ubuntu 24.04)

This guide sets up the Project-T monorepo development environment on **WSL2 Ubuntu 24.04**
on Windows. Linux/macOS native users can skip the WSL2 parts.

## 1. Install WSL2 Ubuntu 24.04

```powershell
# In PowerShell (admin)
wsl --install -d Ubuntu-24.04
wsl --set-default Ubuntu-24.04
```

## 2. Install toolchains

Run the setup scripts from the repo root:

```bash
# Inside WSL2
cd /mnt/c/Users/<you>/Desktop/Projectss/Project-T
bash .ci/wsl_install.sh    # base packages + Go + buf + golangci-lint
bash .ci/wsl_install2.sh   # Node.js (nvm) + pnpm + uv
bash .ci/wsl_install3.sh   # Python + Rust (apt)
bash .ci/wsl_rustup.sh     # rustup + stable + rustfmt + clippy (replaces apt Rust)
```

## 3. Verify

```bash
bash .ci/wsl_probe.sh      # print all tool versions
# or
task verify-tools          # if go-task is installed
```

Expected versions (minimum):
- Go ≥ 1.22
- buf ≥ 1.50
- golangci-lint ≥ 2.0
- Node ≥ 20 (LTS via nvm)
- pnpm ≥ 10
- uv ≥ 0.5
- Python ≥ 3.11
- rustc ≥ 1.75 (rustup stable recommended)
- git ≥ 2.40

## 4. Generate code and build

```bash
task generate   # buf generate + go mod tidy
task lint       # all workspaces
task test       # all workspaces
task build      # all workspaces
# or without go-task:
make generate && make lint && make test && make build
```

## 5. VS Code

Open the repo in VS Code with the WSL Remote extension. The workspace settings
(`.vscode/settings.json`) and recommended extensions (`.vscode/extensions.json`) are
pre-configured.

## Troubleshooting

- **`go: command not found` in non-login shells:** source `~/.bashrc` or use `bash -lc`.
- **pnpm `ERR_PNPM_IGNORED_BUILDS`:** this is a warning that esbuild postinstall was skipped.
  Vite resolves its own esbuild binary at runtime; the build works regardless.
- **Space in Windows username:** the WSL path has a space (`/mnt/c/Users/Marhaba Tech/...`).
  Always quote paths in scripts.
