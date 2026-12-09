#!/bin/sh
set -e
mkdir -p "$PLAN_DATA_DIR"
exec /app/planmaster -spa /app/web/dist
