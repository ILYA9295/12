#!/usr/bin/env bash
set -euo pipefail

trap 'exit 0' TERM INT
rm -f /tmp/backup-ready
/usr/local/bin/stardate-backup >/dev/null
touch /tmp/backup-ready
while true; do
	sleep 86400 &
	wait $!
	/usr/local/bin/stardate-backup >/dev/null
	touch /tmp/backup-ready
done
