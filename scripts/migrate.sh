#!/bin/bash

set -a
source .env
set +a

DATABASE_URL="postgres://${DB_USER}:${DB_PASSWORD}@${DB_HOST}:${DB_PORT}/${DB_NAME}?sslmode=${DB_SSLMODE}"

COMMAND=$1
NAME=$2

case "$COMMAND" in
    "up")
        migrate -path migrations -database "$DATABASE_URL" up
        ;;
    "down")
        COUNT=${NAME:-1}
        read -p "Rolling back $COUNT migration(s). Continue? [y/N] " confirm
        if [ "$confirm" = "y" ]; then
            migrate -path migrations -database "$DATABASE_URL" down "$COUNT"
        fi
        ;;
    "create")
        migrate create -ext sql -dir migrations -seq "$NAME"
        ;;
    "force")
        migrate -path migrations -database "$DATABASE_URL" force "$NAME"
        ;;
    *)
        echo "Usage: $0 {up|down|create|force} [name]"
        exit 1
        ;;
esac