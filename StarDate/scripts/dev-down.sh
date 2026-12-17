#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

if [[ -f .env ]]; then
	docker compose --env-file .env --file deploy/compose/dev.yaml down
else
	printf 'DEV credentials are absent; no services were stopped\n'
fi
