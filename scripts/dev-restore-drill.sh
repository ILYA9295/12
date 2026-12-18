#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

[[ -f .env && -f .backup-encryption-key ]] || {
	printf 'FAIL: DEV backup credentials are absent\n' >&2
	exit 1
}
marker="$(openssl rand -hex 16)"
docker compose --env-file .env --file deploy/compose/dev.yaml exec -T postgres \
	psql -v ON_ERROR_STOP=1 -U stardate -d stardate_dev \
	-c 'CREATE TABLE IF NOT EXISTS platform.backup_drill (id TEXT PRIMARY KEY, created_at TIMESTAMPTZ NOT NULL DEFAULT now())' \
	-c "INSERT INTO platform.backup_drill (id) VALUES ('$marker')" >/dev/null
backup_file="$(./scripts/dev-backup.sh)"
[[ -f "$backup_file" ]] || {
	printf 'FAIL: encrypted backup was not created\n' >&2
	exit 1
}
failure_time="$(date +%s)"
backup_time="$(stat -c %Y "$backup_file")"
rpo_seconds=$((failure_time - backup_time))
recovery_started="$(date +%s)"

export BACKUP_FILE="$backup_file"
export BACKUP_KEY_FILE="$root_dir/.backup-encryption-key"
RESTORE_POSTGRES_PASSWORD="$(openssl rand -hex 32)"
export RESTORE_POSTGRES_PASSWORD
restore_compose=(docker compose --env-file /dev/null --file deploy/compose/restore.yaml)
stage="restore_prepare"
cleanup() {
	"${restore_compose[@]}" down --volumes >/dev/null 2>&1 || true
}
finish() {
	exit_code=$?
	if (( exit_code != 0 )); then
		printf '::error title=Restore drill::stage %s failed with exit code %d\n' "$stage" "$exit_code"
	fi
	cleanup
}
trap finish EXIT
stage="restore_reset"
"${restore_compose[@]}" down --volumes >/dev/null 2>&1 || true
stage="restore_start"
if ! "${restore_compose[@]}" up --detach --build; then
	"${restore_compose[@]}" logs --no-color restore migrate
	exit 1
fi
stage="restore_wait"
if ! "${restore_compose[@]}" wait restore migrate; then
	"${restore_compose[@]}" logs --no-color restore migrate
	exit 1
fi
stage="verify_marker"
restored_count="$("${restore_compose[@]}" exec -T postgres psql -tA -U stardate -d stardate_restore -c "SELECT count(*) FROM platform.backup_drill WHERE id = '$marker'")"
[[ "$restored_count" == "1" ]] || {
	printf 'FAIL: restored marker differs from source\n' >&2
	exit 1
}
stage="verify_migrations"
migration_count="$("${restore_compose[@]}" exec -T postgres psql -tA -U stardate -d stardate_restore -c "SELECT count(*) FROM platform.schema_migrations WHERE version = '000001'")"
[[ "$migration_count" == "1" ]] || {
	printf 'FAIL: migration replay did not complete\n' >&2
	exit 1
}
stage="verify_postgis"
"${restore_compose[@]}" exec -T postgres psql -U stardate -d stardate_restore -c 'SELECT PostGIS_Version()' >/dev/null
rto_seconds=$(($(date +%s) - recovery_started))
stage="verify_rpo"
(( rpo_seconds <= 86400 )) || {
	printf 'FAIL: RPO exceeded 24 hours\n' >&2
	exit 1
}
stage="verify_rto"
(( rto_seconds <= 14400 )) || {
	printf 'FAIL: RTO exceeded 4 hours\n' >&2
	exit 1
}
printf '{"environment":"DEV","backup_id":"%s","rpo_seconds":%d,"rto_seconds":%d,"result":"PASS"}\n' \
	"$(basename "$backup_file")" "$rpo_seconds" "$rto_seconds"
"${restore_compose[@]}" down --volumes >/dev/null
trap - EXIT
