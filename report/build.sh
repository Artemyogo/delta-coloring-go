#!/bin/sh
# Builds delta_coloring_report.pdf from the Markdown source.
# Needs pandoc and Google Chrome (or Chromium).
set -e
cd "$(dirname "$0")"
CHROME="${CHROME:-/Applications/Google Chrome.app/Contents/MacOS/Google Chrome}"
pandoc delta_coloring_report.md -f gfm -s --embed-resources --css report.css \
  --metadata title="Distributed (Δ+1)-coloring in O(Δ) + ½ log* n rounds" \
  --variable title= -o report.html
"$CHROME" --headless --disable-gpu --no-pdf-header-footer \
  --print-to-pdf=delta_coloring_report.pdf report.html 2>/dev/null
rm report.html
echo "written: delta_coloring_report.pdf"
