#!/usr/bin/env bash
set -euo pipefail

mode=${1:-}
manifest=${2:-}
if [[ -z "$mode" || -z "$manifest" ]]; then
  echo "usage: $0 snapshot|verify MANIFEST" >&2
  exit 2
fi

case "$mode" in
  snapshot)
    if [[ ! -d .mindfs ]]; then
      echo "expected existing .mindfs data directory" >&2
      exit 1
    fi
    find .mindfs -type f -print0 | sort -z | xargs -0 sha256sum > "$manifest"
    ;;
  verify)
    test -s "$manifest"
    sha256sum --check --status "$manifest"
    test -s LICENSE
    test -s THIRD_PARTY_NOTICES.md
    test -s docs/upstreams.md
    if find . -mindepth 2 -name .git -print -quit | grep -q .; then
      echo "nested upstream .git directory found" >&2
      exit 1
    fi
    ;;
  *)
    echo "unknown mode: $mode" >&2
    exit 2
    ;;
esac
