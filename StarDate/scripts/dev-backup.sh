#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

[[ -f .env ]] || {
	printf 'FAIL: DEV credentials are absent\n' >&2
	exit 1
}
name="$(docker compose --env-file .env --file deploy/compose/dev.yaml exec -T backup /usr/local/bin/stardate-backup)"
printf '%s/backups/dev/%s\n' "$root_dir" "$name"
