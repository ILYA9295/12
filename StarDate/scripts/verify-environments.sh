#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

fail() {
	printf 'FAIL: %s\n' "$*" >&2
	exit 1
}

required=(
	APP_ENV
	HTTP_ADDR
	HTTP_MAX_BODY_BYTES
	LOG_LEVEL
	DATABASE_NAME
	DATABASE_MAX_CONNS
	DATABASE_MIN_CONNS
	DATABASE_MAX_CONN_LIFETIME
	DATABASE_MAX_CONN_IDLE_TIME
	BACKUP_RETENTION_DAYS
	BACKUP_ENCRYPTION
	JOB_POLL_INTERVAL
	JOB_MAINTENANCE_INTERVAL
	JOB_LEASE_DURATION
	JOB_QUEUE_LAG_THRESHOLD
	JOB_RETRY_BASE_DELAY
	JOB_RETRY_MAX_DELAY
	DATABASE_SECRET_NAME
	OBJECT_STORAGE_ENDPOINT
	PROFILE_BUCKET
	EVIDENCE_BUCKET
	OBJECT_STORAGE_SECRET_NAME
	KMS_KEY_ALIAS
)
forbidden=(
	POSTGRES_PASSWORD
	DATABASE_URL
	S3_ACCESS_KEY
	S3_SECRET_KEY
	AWS_ACCESS_KEY_ID
	AWS_SECRET_ACCESS_KEY
	ENCRYPTION_KEY
	BACKUP_ENCRYPTION_KEY
)
unique=(
	DATABASE_NAME
	DATABASE_SECRET_NAME
	PROFILE_BUCKET
	EVIDENCE_BUCKET
	OBJECT_STORAGE_SECRET_NAME
	KMS_KEY_ALIAS
)
declare -A seen=()

for environment in dev staging prod; do
	file="deploy/environments/$environment.env.example"
	declare -A values=()
	while IFS= read -r line || [[ -n "$line" ]]; do
		line="${line%$'\r'}"
		[[ -z "$line" || "$line" == \#* ]] && continue
		[[ "$line" == *=* ]] || fail "invalid line in $file"
		key="${line%%=*}"
		value="${line#*=}"
		[[ "$key" =~ ^[A-Z_][A-Z0-9_]*$ ]] || fail "invalid key in $file"
		values["$key"]="$value"
	done < "$file"

	for key in "${required[@]}"; do
		[[ -n "${values[$key]:-}" ]] || fail "$file misses $key"
	done
	for key in "${forbidden[@]}"; do
		[[ -z "${values[$key]+present}" ]] || fail "$file contains secret field $key"
	done

	expected_env="${environment^^}"
	[[ "${values[APP_ENV]}" == "$expected_env" ]] || fail "$file has an invalid APP_ENV"
	for key in "${unique[@]}"; do
		identity="$key=${values[$key]}"
		[[ -z "${seen[$identity]+present}" ]] || fail "$key is shared between environments"
		seen["$identity"]="$environment"
	done
done

printf 'PASS: environment schemas, secret exclusions and resource isolation\n'
