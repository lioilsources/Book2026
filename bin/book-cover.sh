#!/bin/bash
# Adds a cover image as the first page of a book PDF (170 x 240 mm, black margins).
# Usage: bin/book-cover.sh <cover.jpg> <book.pdf> <out.pdf>
set -euo pipefail
here="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
cp "$1" "$tmp/cover.${1##*.}"
cat > "$tmp/cover.typ" <<T
#set page(width: 170mm, height: 240mm, margin: 0pt, fill: black)
#align(center + horizon, image("cover.${1##*.}", width: 100%, height: 100%, fit: "contain"))
T
"$here/.tools/quarto/bin/quarto" typst compile "$tmp/cover.typ" "$tmp/cover.pdf"
swift "$here/bin/pdf-prepend.swift" "$tmp/cover.pdf" "$2" "$3"
