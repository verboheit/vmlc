#!/bin/sh
set -eu
database_url="$(cat /run/secrets/database-url)"
exec migrate -path /migrations -database "$database_url" up
