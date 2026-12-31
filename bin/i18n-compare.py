#!/usr/bin/env python3
"""Side-by-side comparison of one chapter: Czech source and translations from several models.

  bin/i18n-compare.py <chapter.qmd> <out.html> <label>=<dir> [<label>=<dir> ...]

Paragraphs are aligned by blank lines (the i18n check keeps the block structure identical).
Fact comments and the i18n header are dropped, fenced divs are shown as small labels.
"""
import html
import re
import sys
from pathlib import Path


def blocks(path):
    if not path.exists():
        return None
    text = path.read_text(encoding="utf-8")
    text = re.sub(r"<!--.*?-->\n?", "", text, flags=re.S)
    out = []
    for b in re.split(r"\n\s*\n", text.strip()):
        b = b.strip()
        if b:
            out.append(b)
    return out


def cell(b):
    if b is None:
        return '<td class="miss">—</td>'
    if b.startswith(":::"):
        return f'<td class="div">{html.escape(b)}</td>'
    s = html.escape(b)
    s = re.sub(r"^(#+) (.*)$", lambda m: f"<b>{m.group(2)}</b>", s, flags=re.M)
    s = s.replace("\n", "<br>")
    return f"<td>{s}</td>"


def main():
    chapter, out, cols = sys.argv[1], sys.argv[2], sys.argv[3:]
    name = Path(chapter).name
    columns = [("Čeština", blocks(Path(chapter)))]
    for c in cols:
        label, d = c.split("=", 1)
        columns.append((label, blocks(Path(d) / name)))
    n = max(len(b) for _, b in columns if b)
    head = "".join(f"<th>{html.escape(l)}</th>" for l, _ in columns)
    rows = []
    for i in range(n):
        tds = []
        for _, b in columns:
            if b is None:
                tds.append('<td class="miss">zatím není</td>' if i == 0 else "<td></td>")
            else:
                tds.append(cell(b[i] if i < len(b) else None))
        rows.append("<tr>" + "".join(tds) + "</tr>")
    page = f"""<!DOCTYPE html>
<html lang="cs"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Porovnání překladu: {html.escape(name)}</title>
<meta name="claude:search" content="Tabulka vedle sebe: český odstavec kapitoly knihy a jeho překlady od různých jazykových modelů. Slouží k porovnání kvality strojového překladu po odstavcích.">
<style>
body{{font:15px/1.5 Georgia,serif;margin:0;background:#faf8f4;color:#222}}
h1{{font:600 17px system-ui,sans-serif;margin:12px}}
.wrap{{overflow-x:auto}}
table{{border-collapse:collapse;min-width:900px;width:100%}}
th{{position:sticky;top:0;background:#222;color:#fff;font:600 13px system-ui,sans-serif;padding:8px;text-align:left}}
td{{vertical-align:top;padding:8px 10px;border-bottom:1px solid #ddd;width:{100 // len(columns)}%}}
td.div{{font:12px ui-monospace,monospace;color:#888}}
td.miss{{color:#aaa;font-style:italic}}
tr:nth-child(even) td{{background:#f2efe8}}
</style></head><body>
<h1>{html.escape(name)}</h1>
<div class="wrap"><table><tr>{head}</tr>
{chr(10).join(rows)}
</table></div></body></html>
"""
    Path(out).write_text(page, encoding="utf-8")


if __name__ == "__main__":
    main()
