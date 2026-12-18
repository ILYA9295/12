#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

[[ -f .env ]] || {
	printf 'FAIL: DEV credentials are absent\n' >&2
	exit 1
}
compose=(docker compose --env-file .env --file deploy/compose/dev.yaml)
"${compose[@]}" stop worker >/dev/null
trap '"${compose[@]}" start worker >/dev/null' EXIT
docker run --rm \
	--network stardate-dev_default \
	--env-file .env \
	--volume "$root_dir:/src:ro" \
	--volume stardate-test-go-cache:/root/.cache/go-build \
	--volume stardate-test-mod-cache:/go/pkg/mod \
	--workdir /src \
	golang:1.26.12-alpine \
	sh -c 'export STARDATE_TEST_DATABASE_URL="postgres://stardate:${POSTGRES_PASSWORD}@postgres:5432/stardate_dev?sslmode=disable"; go test -p 1 -mod=readonly ./internal/platform/database ./internal/platform/jobs -run "TestPostgresMigrations|TestDurableJob|TestEnqueue" -count=1'
