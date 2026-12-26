#!/bin/sh
set -eu

marker="${MARKER:-/usr/local/share/dcbuild-smoke-feature}"
mkdir -p "$(dirname "$marker")"
printf 'feature-smoke\n' > "$marker"
