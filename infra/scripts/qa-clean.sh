#!/usr/bin/env bash
# Removes what the journeys (e2e/) left in QA's database (apps/api/cmd/qa-clean): only rows whose
# name carries the journeys' own stamp. QA only: it refuses any other stage.
#   qa-clean.sh <env>          make qa-clean: says what would go, and changes nothing
#   qa-clean.sh <env> apply    the pipeline, before each run of the journeys: removes it
# The database URL is read from SSM into this process only, never printed.
source "$(dirname "$0")/lib.sh"

stage="$(field stage)"
[ "$stage" = qa ] || { echo "qa-clean is for QA only; $ENV_NAME is $stage." >&2; exit 1; }
args=()
case "${2:-}" in
  "") ;;
  apply) args=(-apply) ;;
  *) echo "usage: $0 <env> [apply]" >&2; exit 2 ;;
esac

DATABASE_URL="$(aws ssm get-parameter --name "$PREFIX/database-url" --with-decryption \
  --query Parameter.Value --output text)"
export STAGE="$stage" DATABASE_URL
cd "$REPO/apps/api"
go run ./cmd/qa-clean ${args[@]+"${args[@]}"}
