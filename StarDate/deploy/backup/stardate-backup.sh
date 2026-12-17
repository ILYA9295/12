#!/usr/bin/env bash
set -euo pipefail
umask 077

: "${BACKUP_KEY_FILE:?}"
: "${BACKUP_DIR:?}"

name="stardate-dev-$(date -u +%Y%m%dT%H%M%SZ)-$$.dump.enc"
temporary="$BACKUP_DIR/.$name.tmp"
final="$BACKUP_DIR/$name"
trap 'rm -f "$temporary"' EXIT
pg_dump --host=postgres --username=stardate --dbname=stardate_dev --format=custom --no-owner --no-acl \
	| openssl enc -aes-256-cbc -pbkdf2 -iter 600000 -salt -pass "file:$BACKUP_KEY_FILE" -out "$temporary"
mv "$temporary" "$final"
find "$BACKUP_DIR" -type f -name '*.dump.enc' -mtime "+${BACKUP_RETENTION_DAYS:-35}" -delete
trap - EXIT
printf '%s\n' "$name"
