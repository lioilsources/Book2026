#!/bin/bash
# Move finished Google Takeout parts from ~/Downloads to the external inbox (system disk is small).
#   bin/move-takeout.sh <dest-dir>   — runs until killed
DEST=${1:?dest dir}
while true; do
  for f in "$HOME"/Downloads/takeout-*.zip; do
    [ -e "$f" ] || continue
    mv "$f" "$DEST/" && echo "$(date '+%T') moved $(basename "$f")"
  done
  sleep 15
done
