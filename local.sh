#!/bin/sh
set -eu
cd "$(dirname "$0")"
umask 077
mkdir -p .local
name=dzf-playable-postgres
case "${1:-run}" in
 stop) docker stop "$name"; exit ;;
 run|test) ;;
 *) echo 'Use ./local.sh [run|test|stop]' >&2; exit 2 ;;
esac

if [ -z "${DATABASE_URL:-}" ]; then
 if [ ! -s .local/password ]; then openssl rand -hex 24 > .local/password; fi
 export POSTGRES_PASSWORD="$(cat .local/password)"
 if docker container inspect "$name" >/dev/null 2>&1; then
  docker start "$name" >/dev/null
 else
  docker run -d --name "$name" -p 127.0.0.1:55497:5432 -e POSTGRES_PASSWORD \
   -v dzf-playable-data:/var/lib/postgresql/data postgres:17-alpine >/dev/null
 fi
 attempts=0
 until docker exec "$name" pg_isready -h 127.0.0.1 -U postgres >/dev/null; do
  attempts=$((attempts+1))
  if [ "$attempts" -gt 30 ]; then echo 'PostgreSQL did not start' >&2; exit 1; fi
  sleep 1
 done
 export DATABASE_URL="postgres://postgres:$POSTGRES_PASSWORD@127.0.0.1:55497/postgres?sslmode=disable"
 unset POSTGRES_PASSWORD
fi

if [ "${1:-run}" = test ]; then
 TEST_DATABASE_URL="$DATABASE_URL" go test -race -count=1 ./...
 go vet ./...
 exit
fi
(cd web && npm ci && npm run build)
go build -o .local/dzf .
exec .local/dzf
