#!/bin/bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

cp "$SCRIPT_DIR/files/engine_handler.go" /app/risk_engine/api/engine_handler.go
cp "$SCRIPT_DIR/files/observability.go" /app/risk_engine/api/observability.go
cp "$SCRIPT_DIR/files/router.go" /app/risk_engine/api/router.go

cd /app/risk_engine
go build -mod=vendor -o bin/risk_engine ./cmd/risk_engine
