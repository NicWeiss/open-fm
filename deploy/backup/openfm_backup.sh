#!/bin/bash
# Copies the daily dumps of the open-fm database from the VPS
# (made there by /root/projects/open-fm/backup.sh at 03:30 UTC).
# The VPS keeps 14 dumps, here they are kept for KEEP_DAYS.
set -euo pipefail

REMOTE="myvps.com:/root/projects/open-fm/backups/"
LOCAL="/mnt/nvme/openfm_backups"
KEEP_DAYS=60

mkdir -p "$LOCAL"
chmod 700 "$LOCAL"

# only the finished dumps, no --delete: the local copies live longer
rsync -a --include='openfm-*.dump' --exclude='*' "$REMOTE" "$LOCAL/"

find "$LOCAL" -name 'openfm-*.dump' -mtime +"$KEEP_DAYS" -delete

LAST=$(ls -1t "$LOCAL"/openfm-*.dump | head -n1)
SIZE=$(du -h "$LAST" | cut -f1)
COUNT=$(ls -1 "$LOCAL"/openfm-*.dump | wc -l)

# a dump which is not a postgres archive is a failure
if [ "$(head -c 5 "$LAST")" != "PGDMP" ]; then
    echo "$(date '+%F %T') ERROR: $LAST is not a pg_dump archive" >&2
    exit 1
fi

# the newest dump must be fresh (the VPS cron could be broken)
if [ -n "$(find "$LAST" -mmin +1560)" ]; then
    echo "$(date '+%F %T') WARNING: the newest dump $(basename "$LAST") is older than 26 hours" >&2
fi

echo "$(date '+%F %T') ok: $(basename "$LAST") $SIZE, dumps: $COUNT"
