#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

./scripts/verify-environments.sh
if [[ ! -f .env ]]; then
	./scripts/dev-init.sh
fi
docker compose --env-file .env --file deploy/compose/dev.yaml up --detach --build --wait --wait-timeout 180
