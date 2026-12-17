#!/usr/bin/env bash
set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root_dir"

command -v openssl >/dev/null 2>&1 || {
	printf 'FAIL: openssl is required\n' >&2
	exit 1
}
[[ ! -f .env && ! -f .backup-encryption-key ]] || {
	printf 'FAIL: local credentials already exist; existing values were preserved\n' >&2
	exit 1
}

umask 077
temporary_env=".env.tmp.$$"
temporary_key=".backup-encryption-key.tmp.$$"
trap 'rm -f "$temporary_env" "$temporary_key"' EXIT
{
	printf 'POSTGRES_PASSWORD=%s\n' "$(openssl rand -hex 32)"
	printf 'S3_ACCESS_KEY=%s\n' "$(openssl rand -hex 16)"
	printf 'S3_SECRET_KEY=%s\n' "$(openssl rand -hex 32)"
	printf 'BACKUP_UID=%s\n' "$(id -u)"
	printf 'BACKUP_GID=%s\n' "$(id -g)"
} > "$temporary_env"
openssl rand -hex 32 > "$temporary_key"
mv "$temporary_key" .backup-encryption-key
mv "$temporary_env" .env
trap - EXIT
mkdir -p backups/dev
chmod 700 backups/dev
printf 'PASS: local DEV and backup credentials created\n'
