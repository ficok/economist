#!/bin/sh
set -eu

: "${DATABASE_URL:?Set DATABASE_URL}"
if [ -n "${DB_PASSWORD_FILE:-}" ]; then
    # Read the owner-only host secret before dropping privileges.
    PGPASSWORD=$(cat "$DB_PASSWORD_FILE")
    : "${PGPASSWORD:?The database password file is empty}"
    export PGPASSWORD
fi

setpriv --reuid=economist --regid=economist --clear-groups \
    goose -dir /opt/economist/migrations postgres "$DATABASE_URL" up
if [ "${SEED_DEMO:-false}" = true ]; then
    setpriv --reuid=economist --regid=economist --clear-groups \
        psql -X --set=ON_ERROR_STOP=1 --dbname="$DATABASE_URL" --file=/opt/economist/seed.sql
fi

exec setpriv --reuid=economist --regid=economist --clear-groups economist
