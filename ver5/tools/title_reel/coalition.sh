#!/bin/bash
# Rebuild from the approved composition, using its own sprite and shadow renderer.
set -euo pipefail
cd "$(dirname "$0")/../.."
out="$PWD/assets/graphics/effects"
work=$(mktemp -d "$PWD/tools/coalition.XXXXXX")
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
unzip -q ../docs/intro_new_concept/coalition-five-ahead.zip -d "$work"
cp tools/title_reel/coalition.js "$work"
cd "$work"
sh rebuild.sh
cat dots.js coalition.js > bake.js
node bake.js "$out"
