#!/usr/bin/env bash
# Tests scripts/version.sh. Run: bash scripts/version_test.sh
set -euo pipefail
cd "$(dirname "$0")"

check() {
  local got
  got="$(bash version.sh "$1" | tr '\n' ' ')"
  if [[ "$got" != "$2 " ]]; then
    echo "FAIL $1: got '$got' want '$2'"
    exit 1
  fi
}
check v0.1.0-alpha.1 "VERSION=0.1.0-alpha.1 FILEVER=0.1.0"
check v1.2.3 "VERSION=1.2.3 FILEVER=1.2.3"
check v0.4.0-rc.2 "VERSION=0.4.0-rc.2 FILEVER=0.4.0"
if bash version.sh v1.2 >/dev/null 2>&1; then echo "FAIL: v1.2 accepted"; exit 1; fi
if bash version.sh 1.2.3 >/dev/null 2>&1; then echo "FAIL: tag without v accepted"; exit 1; fi
echo PASS
