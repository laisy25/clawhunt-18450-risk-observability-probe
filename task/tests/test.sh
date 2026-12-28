#!/bin/bash
set -euo pipefail

mkdir -p /logs/verifier
export GOCACHE=/tmp/gocache
cd /tests

if go test -count=1 -v ./... > /logs/verifier/test.log 2>&1; then
  echo 1 > /logs/verifier/reward.txt
else
  echo 0 > /logs/verifier/reward.txt
  tail -80 /logs/verifier/test.log
fi
