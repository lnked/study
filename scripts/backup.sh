#!/bin/sh
set -eu
umask 077
cd "$(dirname "$0")/.."
local_docker=$(node scripts/docker-host.mjs)
unset DOCKER_CONTEXT
export DOCKER_HOST="$local_docker"
db=$(node --input-type=module -e '
  import { parseEnv } from "node:util";
  import { readFileSync } from "node:fs";
  const address = process.env.STUDY_DATABASE_URL || parseEnv(readFileSync(".env", "utf8")).STUDY_DATABASE_URL;
  let u;
  try { u = new URL(address); } catch { throw Error("Invalid study database address"); }
  if (!["postgresql:", "postgres:"].includes(u.protocol) ||
      !["127.0.0.1", "localhost"].includes(u.hostname) ||
      u.port !== "55491" || !/^\/study[a-z0-9_]*$/.test(u.pathname))
    throw Error("Expected local study database");
  process.stdout.write(u.pathname.slice(1))')
dir=${STUDY_BACKUP_DIR:-"$HOME/.local/share/study/backups"}
mkdir -p "$dir"
tmp=$(mktemp "$dir/study-$(date -u +%Y%m%dT%H%M%SZ).XXXXXX")
trap 'rm -f "$tmp"' EXIT
docker compose -p study -f compose.yaml exec -T db pg_dump -U study -d "$db" -Fc --schema=public --exclude-table-data=public.study_telegram --exclude-table-data=public.study_codes --exclude-table-data=public.study_sessions >"$tmp"
docker compose -p study -f compose.yaml exec -T db pg_restore --list <"$tmp" >/dev/null
mv "$tmp" "$tmp.dump"
printf '%s\n' "$tmp.dump"
