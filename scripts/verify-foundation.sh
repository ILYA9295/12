#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

require_all=0
if [[ "${1:-}" == "--require-all" ]]; then
	require_all=1
elif [[ $# -ne 0 ]]; then
	printf 'Usage: %s [--require-all]\n' "$0" >&2
	exit 2
fi

fail() {
	printf 'FAIL: %s\n' "$*" >&2
	exit 1
}

expected_tool() {
	awk -v tool="$1" '$1 == tool { print $2 }' .tool-versions
}

required_paths=(
	cmd/api
	cmd/worker
	internal/identity
	internal/profile
	internal/discovery
	internal/chat
	internal/astrology
	internal/billing
	internal/safety
	internal/privacy
	internal/analytics
	internal/platform
	ios/StarDate/App
	ios/StarDate/Core/Networking
	ios/StarDate/Core/Storage
	ios/StarDate/Core/Accessibility
	ios/StarDateTests
	ios/StarDateUITests
	admin/src
	admin/tests
	api/openapi/v1/openapi.yaml
	migrations/postgres
	infra/terraform/environments/dev
	infra/terraform/environments/staging
	infra/terraform/environments/prod
	.github/workflows
)

for path in "${required_paths[@]}"; do
	[[ -e "$path" ]] || fail "required path is missing: $path"
done

for name in common util; do
	[[ ! -d "internal/$name" ]] || fail "universal package is forbidden: internal/$name"
	[[ ! -d "pkg/$name" ]] || fail "universal package is forbidden: pkg/$name"
done

command -v go >/dev/null 2>&1 || fail "go is not installed"
command -v node >/dev/null 2>&1 || fail "node is not installed"
command -v npm >/dev/null 2>&1 || fail "npm is not installed"

expected_go="$(expected_tool golang)"
actual_go="$(go version | sed -E 's/^go version go([^ ]+).*/\1/')"
[[ "$actual_go" == "$expected_go" ]] || fail "Go $expected_go is required; found $actual_go"

expected_node="$(expected_tool nodejs)"
actual_node="$(node --version | sed 's/^v//')"
[[ "$actual_node" == "$expected_node" ]] || fail "Node.js $expected_node is required; found $actual_node"

expected_npm="$(node -p "require('./admin/package.json').engines.npm")"
actual_npm="$(npm --version)"
[[ "$actual_npm" == "$expected_npm" ]] || fail "npm $expected_npm is required; found $actual_npm"

if (( require_all == 0 )); then
	printf 'SKIP: Terraform and Swift checks require --require-all\n'
else
	missing_tools=()
	expected_terraform="$(expected_tool terraform)"
	if command -v terraform >/dev/null 2>&1; then
		actual_terraform="$(terraform version | sed -n -E 's/^Terraform v([^ ]+).*/\1/p' | sed -n '1p')"
		[[ "$actual_terraform" == "$expected_terraform" ]] || fail "Terraform $expected_terraform is required; found $actual_terraform"
	else
		missing_tools+=(terraform)
	fi

	expected_swift="$(tr -d '[:space:]' < ios/.swift-version)"
	if command -v swift >/dev/null 2>&1; then
		actual_swift="$(swift --version | sed -n -E 's/.*Swift version ([0-9]+\.[0-9]+(\.[0-9]+)?).*/\1/p' | sed -n '1p')"
		[[ "$actual_swift" == "$expected_swift" ]] || fail "Swift $expected_swift is required; found $actual_swift"
	else
		missing_tools+=(swift)
	fi

	if (( ${#missing_tools[@]} > 0 )); then
		fail "required host tools are missing: ${missing_tools[*]}"
	fi
fi

printf 'PASS: repository structure, forbidden packages, Go, Node.js and npm\n'
