#!/usr/bin/env python3
"""Seed editorial/atlas.csv: one row per repo for the generated Atlas (KNIHA_PLAN Part D).

Usage: bin/atlas-seed.py <ol1n.now clone> [--out editorial/atlas.csv]

Sources, in order of trust:
  - olin.now app pages (origin/main:apps/<slug>/meta.md): name, Czech tagline, slug
  - data/cards/<repo>.json (Tier 1 cards): one_liner where no app page exists
  - data/raw/<repo>/signals.json: technologies present at HEAD
Existing rows in --out keep their hand-edited name and line; only new repos are added.
"""
import csv, json, os, re, subprocess, sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
# Languages and engines a reader recognises, in display order; tooling labels are left out.
STACK = [("Unity", "Unity"), ("Godot", "Godot"), ("Flutter", "Flutter"), ("Flame (herní engine)", "Flame"),
         ("Go", "Go"), ("Rust", "Rust"), ("Python", "Python"), ("Python (requirements)", "Python"),
         ("Lua", "Lua"), ("TypeScript", "TypeScript"), ("Babylon.js", "Babylon.js"), ("SvelteKit", "SvelteKit"),
         ("Astro", "Astro"), ("Swift Package", "Swift"), ("Quarto", "Quarto"), ("Supabase", "Supabase"),
         ("Node.js", "Node.js")]
FIELDS = ["repo", "name", "group", "line", "stack", "slug"]


def groups():
    out, group = {}, None
    for line in open(os.path.join(ROOT, "editorial/ATLAS_GROUPS.md"), encoding="utf-8"):
        if line.startswith("## "):
            group = line[3:].strip()
        elif group and line.strip():
            for r in line.split(","):
                out[r.strip()] = group
    return out


def app_pages(clone):
    def git(*a):
        return subprocess.run(["git", "-C", clone, *a], capture_output=True, text=True, check=True).stdout
    pages = {}
    for path in git("ls-tree", "--name-only", "origin/main", "apps/").split():
        slug = path.split("/")[-1]
        try:
            meta = git("show", f"origin/main:apps/{slug}/meta.md")
        except subprocess.CalledProcessError:
            continue
        head = meta.split("---")[1] if meta.startswith("---") else ""
        kv = dict(re.findall(r"^(\w+):[ \t]*(.*)$", head, re.M))
        repo = kv.get("repo", "").split("/")[-1]
        pages[repo or slug] = {"slug": slug, "name": kv.get("name", ""), "line": kv.get("tagline", "")}
    return pages


def stack(repo):
    p = os.path.join(ROOT, "data/raw", repo, "signals.json")
    if not os.path.exists(p):
        return ""
    have = {s["label"] for s in (json.load(open(p)) or []) if s.get("at_head")}
    out = []
    for label, shown in STACK:
        if label in have and shown not in out:
            out.append(shown)
    return " · ".join(out[:4])


def main():
    clone = sys.argv[1]
    out = sys.argv[sys.argv.index("--out") + 1] if "--out" in sys.argv else os.path.join(ROOT, "editorial/atlas.csv")
    old = {}
    if os.path.exists(out):
        old = {r["repo"]: r for r in csv.DictReader(open(out, encoding="utf-8"))}
    grp, pages = groups(), app_pages(clone)
    lower = {k.lower(): v for k, v in pages.items()}
    rows = []
    for repo in sorted(grp, key=str.lower):
        page = pages.get(repo) or lower.get(repo.lower())
        card_p = os.path.join(ROOT, "data/cards", repo + ".json")
        card = json.load(open(card_p)) if os.path.exists(card_p) else {}
        row = {
            "repo": repo,
            "name": (page or {}).get("name") or repo,
            "group": grp[repo],
            "line": (page or {}).get("line") or card.get("one_liner") or "",
            "stack": stack(repo),
            "slug": (page or {}).get("slug", ""),
        }
        if repo in old:
            row["name"], row["line"] = old[repo]["name"], old[repo]["line"]
        rows.append(row)
    with open(out, "w", newline="", encoding="utf-8") as f:
        w = csv.DictWriter(f, FIELDS)
        w.writeheader()
        w.writerows(rows)
    print(f"{len(rows)} rows, {sum(1 for r in rows if r['slug'])} with an app page -> {out}")


main()
