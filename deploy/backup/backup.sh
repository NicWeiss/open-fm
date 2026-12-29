#!/bin/bash
# Daily dump of the open-fm database (custom format, compressed).
# The dumps are in /root/projects/open-fm/backups, the last KEEP are kept;
# the Orange Pi takes them with rsync (see deploy/backup in the repository).
set -euo pipefail

KEEP=14
DIR=/root/projects/open-fm/backups
NAME=openfm-$(date -u +%Y%m%d-%H%M).dump

mkdir -p "$DIR"
docker exec prod_openfm_postgres pg_dump -U openfm -d openfm -Fc -Z 6 > "$DIR/.tmp-$NAME"

# a broken dump must not replace the good ones
docker exec -i prod_openfm_postgres pg_restore --list < "$DIR/.tmp-$NAME" > /dev/null
mv "$DIR/.tmp-$NAME" "$DIR/$NAME"

ls -1t "$DIR"/openfm-*.dump | tail -n +$((KEEP + 1)) | xargs -r rm --
echo "$(date -u '+%F %T') $NAME $(du -h "$DIR/$NAME" | cut -f1)"
