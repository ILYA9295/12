#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir/ios"

command -v xcodegen >/dev/null 2>&1 || {
	printf 'FAIL: XcodeGen 2.43.0 is required\n' >&2
	exit 1
}
expected="$(tr -d '[:space:]' < .xcodegen-version)"
actual="$(xcodegen --version | awk '{print $NF}')"
[[ "$actual" == "$expected" ]] || {
	printf 'FAIL: XcodeGen %s is required; found %s\n' "$expected" "$actual" >&2
	exit 1
}
xcodegen generate --spec project.yml
printf 'PASS: StarDate.xcodeproj generated\n'
