#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/../.."
out="$PWD/assets/graphics/effects"
work=$(mktemp -d "$PWD/tools/xuzhou.XXXXXX")
trap 'python3 -c "import shutil,sys; shutil.rmtree(sys.argv[1])" "$work"' EXIT
unzip -q ../docs/intro_new_concept/xuzhou-east-flow.zip -d "$work"
cat "$work/village.js" tools/title_reel/coalition.js > "$work/bake.js"
cd "$work"
node extract.js
node bake.js "$out" xuzhou
