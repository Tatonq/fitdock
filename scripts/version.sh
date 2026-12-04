#!/usr/bin/env bash
# Prints VERSION and FILEVER for a git tag (docs/release.md section 1).
#   scripts/version.sh v0.4.0-beta.1   ->  VERSION=0.4.0-beta.1 FILEVER=0.4.0
# Without a tag argument it uses `git describe`, falling back to 0.0.0-dev+<sha>.
set -euo pipefail

tag="${1:-}"
if [[ -z "$tag" ]]; then
  tag="$(git describe --tags --exact-match 2>/dev/null || true)"
fi
if [[ -z "$tag" ]]; then
  echo "VERSION=0.0.0-dev+$(git rev-parse --short HEAD)"
  echo "FILEVER=0.0.0"
  exit 0
fi
if [[ ! "$tag" =~ ^v([0-9]+\.[0-9]+\.[0-9]+)(-[0-9A-Za-z.]+)?$ ]]; then
  echo "invalid version tag: $tag (want vMAJOR.MINOR.PATCH[-pre])" >&2
  exit 1
fi
echo "VERSION=${tag#v}"
echo "FILEVER=${BASH_REMATCH[1]}"
