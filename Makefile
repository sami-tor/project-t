# Project-T Makefile — mirrors Taskfile.yml targets.
# Usage: make <target>

.PHONY: help verify-tools generate lint test build verify clean tree
.DEFAULT_GOAL := help

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

verify-tools: ## Verify all required toolchains are installed
	@bash tools/scripts/verify-tools.sh

generate: ## Generate code from contracts (buf generate + go mod tidy)
	@bash tools/scripts/generate.sh

lint: ## Lint all workspaces (go, python, rust, ts, markdown, openapi, proto)
	@bash tools/scripts/lint.sh

test: ## Test all workspaces
	@bash tools/scripts/test.sh

build: ## Build all workspaces
	@bash tools/scripts/build.sh

verify: ## Full verification: lint + test + build + reproducibility
	@bash tools/scripts/verify.sh

clean: ## Remove build artifacts and generated files
	@bash tools/scripts/clean.sh

tree: ## Print the repository tree (excluding node_modules, .git, target, dist)
	@bash tools/scripts/tree.sh
