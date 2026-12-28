#!/usr/bin/env bash
# The tests with the race detector and the coverage threshold of CI: 90 % of statements, the entry
# point (main.go) left out.
set -euo pipefail

threshold=90

go test -race -covermode=atomic -coverprofile=coverage.out.raw ./...
grep -v '^github\.com/hubloo/pages/main\.go:' coverage.out.raw >coverage.out
total="$(go tool cover -func=coverage.out | awk '/^total:/ { sub("%", "", $3); print $3 }')"
echo "coverage: ${total}% of statements (threshold ${threshold}%)"
awk -v total="$total" -v threshold="$threshold" 'BEGIN { exit !(total + 0 >= threshold) }' || {
  echo "coverage below ${threshold}%: test what the change added" >&2
  exit 1
}
