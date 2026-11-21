#!/usr/bin/env bash
# Publishes the packages npm/scripts/packages.mjs wrote into <out>: the five
# platform packages first, then devdojo, which depends on them. A package
# already on npm at its version is skipped, so a publish that stopped halfway
# can simply be run again.
#
#   npm/scripts/publish.sh npm/out
set -euo pipefail

out="${1:?usage: npm/scripts/publish.sh <out folder>}"

publish() {
  local dir="$1" name version
  name=$(node -p "require('./$dir/package.json').name")
  version=$(node -p "require('./$dir/package.json').version")
  if npm view "$name@$version" version >/dev/null 2>&1; then
    echo "$name@$version is already on npm, skipped"
    return
  fi
  (cd "$dir" && npm publish --access public --provenance)
}

for dir in "$out"/devdojo-*; do
  publish "$dir"
done
publish "$out/devdojo"
