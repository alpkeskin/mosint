#!/bin/sh
# Render every diagram page to static/<name>.png at 2x with headless Chrome.
# Usage: docs/diagrams/render.sh   (run generate.py first)
set -eu
here=$(cd "$(dirname "$0")" && pwd)
out="$here/../../static"
chrome=${CHROME:-"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
for f in "$here"/*.html; do
	size=$(sed -n 's/.*name="render-size" content="\([0-9]*\)x\([0-9]*\)".*/\1,\2/p' "$f")
	name=$(basename "$f" .html)
	"$chrome" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=2 \
		--virtual-time-budget=8000 --window-size="$size" \
		--screenshot="$out/$name.png" "file://$f" 2>/dev/null
	echo "$out/$name.png"
done
