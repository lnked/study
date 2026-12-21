#!/bin/sh
set -eu
exec 3<"${1:?Pass a trusted study dump}"
cd "$(dirname "$0")/.."
local_docker=$(node scripts/docker-host.mjs)
unset DOCKER_CONTEXT
export DOCKER_HOST="$local_docker"
db() { docker compose -p study -f compose.yaml exec -T db "$@"; }
target="study_restore_$(date +%s)_$$"
db createdb -U study -T template0 "$target"
trap 'db dropdb -U study "$target"' EXIT
db psql -X -U study -v ON_ERROR_STOP=1 -d "$target" -c "DROP SCHEMA public"
db pg_restore -U study --exit-on-error --single-transaction --no-owner --no-acl -d "$target" <&3
db psql -X -U study -v ON_ERROR_STOP=1 -d "$target" <<'SQL'
DO $$
BEGIN
 IF to_regclass('public.study_telegram') IS NOT NULL THEN
  IF EXISTS (SELECT FROM study_telegram) THEN RAISE EXCEPTION 'Telegram consent must not be restored'; END IF;
 END IF;
 IF EXISTS (SELECT FROM study_sessions) OR EXISTS (SELECT FROM study_codes) THEN
   RAISE EXCEPTION 'Authentication data unexpectedly restored';
 END IF;
END $$;
SELECT (SELECT count(*) FROM study_accounts) accounts,
       (SELECT count(*) FROM study_progress) lessons,
       (SELECT count(*) FROM study_assessments) stages,
       (SELECT count(*) FROM study_calculator) projects;
SQL

if [ "${2:-}" = "--pilot" ]; then
 db psql -X -U study -v ON_ERROR_STOP=1 -d "$target" <<'SQL'
DO $$
BEGIN
 IF NOT EXISTS (SELECT FROM study_progress WHERE draft_version>0 AND octet_length(draft_source)>0)
 OR NOT EXISTS (SELECT FROM study_assessments WHERE passed)
 OR NOT EXISTS (SELECT FROM study_calculator WHERE passed AND version>0) THEN
   RAISE EXCEPTION 'Missing pilot draft, assessment or project';
 END IF;
END $$;
SQL
fi
