#!/bin/bash
# Landscape regression capture: plays the demos below one at a time (8 GiB Mac: never parallel)
# and saves PNG frames under <root>/<size-tag>/<demo>/frame-NNNN.png.
# usage: reports/portrait-baseline/capture.sh [output-root] [only-demo-name...]
#   output-root defaults to reports/portrait-baseline (relative to ver5/)
set -u
SELF="$(cd "$(dirname "$0")" && pwd)/$(basename "$0")"
cd "$(dirname "$SELF")/../.." || exit 1
ROOT="${1:-reports/portrait-baseline}"
[ $# -gt 0 ] && shift
ONLY=" $* "
if [ -z "${PB_LOCKED:-}" ]; then
	PB_LOCKED=1 exec lockf /tmp/portrait-baseline.lock "$SELF" "$ROOT" "$@"
fi

# the title screen prints the executable time and git HEAD: pin them so captures do not differ
export GOFLAGS='"-ldflags=-X srpg/internal/gui.BuildTime=2000-01-01_00:00 -X srpg/internal/gui.BuildRef=baseline"'
BIN="$(mktemp -d)/uidemo-vm"
trap 'rm -rf "$(dirname "$BIN")"' EXIT
go build -o "$BIN" ./cmd/_uidemo-vm || exit 1

# size-tag|size|uiscale
SIZES=(
	"desktop|1280x850|0"
	"phone130|2400x1080|130"
	"phone160|2400x1080|160"
)
# name|demo flags|frames|frames to save
DEMOS=(
	"uiscale|-ui uiscale -stage B03|760|260,380,480,720"
	"popups|-ui popups|560|30,90,180,240,300,360,420,540"
	"deploy|-ui deploy -stage B03|180|20,100,175"
	"deploy-deputy|-ui deploy-deputy -stage B10|230|70,100,220"
	"duel|-ui duel|420|60,200,350"
	"dialogue|-ui dialogue|400|60,150,300"
	"explore|-ui explore|600|100,300,590"
	"scenenode|-ui scenenode -stage c25-e04,c25-e05|600|60,300,590"
	"hudpanel|-ui hudpanel -stage B03|900|20,100,190,280,480,600"
	"menu|-ui menu -stage B03|240|60,115,190"
	"forecast|-ui forecast -stage B03|30|20"
	"party|-ui party|360|160,220,280,340"
	"officercards|-ui officercards -node c10-battle|90|20,40,60,80"
	"equip|-ui equip|340|100,160,330"
	"settings|-ui settings|60|50"
)

fail=0
for s in "${SIZES[@]}"; do
	IFS='|' read -r tag size pct <<<"$s"
	for d in "${DEMOS[@]}"; do
		IFS='|' read -r name flags frames at <<<"$d"
		[ -n "${ONLY// /}" ] && [[ "$ONLY" != *" $name "* ]] && continue
		out="$ROOT/$tag/$name"
		rm -rf "$out"; mkdir -p "$ROOT/$tag"
		echo "== $tag/$name"
		# shellcheck disable=SC2086
		caffeinate -d -i "$BIN" $flags -frames "$frames" -at "$at" -size "$size" -uiscale "$pct" -out "$out" >"$out.log" 2>&1 || { echo "FAILED $tag/$name (see $out.log)"; fail=1; }
	done
done
exit $fail
