# Book2026 — kniha „Rok ohnivého koně"

<!-- Max 80 řádků. VEŘEJNÉ repo: žádné LAN IP, domovské cesty, ID, e-maily ani jména soukromých rep. -->

## Účel
Kniha-deník o roce s Claude Code (Vánoce 2025 → 2026-12-24); Spark koupen 2026-04-05, ne na Vánoce. Jeden zdroj (Quarto) → tisk PDF (Typst), EPUB, web olin.now/kniha. Plán: `Prompts/00-KNIHA_PLAN.md` (repo „Kniha" z plánu = tohle repo).

## Start session
Každá fáze = nová session. Přečti z plánu jen §2, §8 a svou fázi v §7, pak `STATUS.md`. Na konci fáze aktualizuj `STATUS.md` a `BUDGET.md`.

## Build a test
```
make test     # go vet + go test (harvest/)
make book     # bookharvest qr+diary, pak quarto render (html, typst, epub)
make check    # gate: test + book + epubcheck
make tier0    # F1a: repos → sync → extract → global → bundle → summary → scrub
make html|pdf|epub
```
Quarto a epubcheck leží lokálně v `.tools/` (gitignored, tarball z GitHub releases; Homebrew cask chce sudo). Výstup v `book/_book/`.

## Mapa
- `Prompts/` — plán a zadání fází
- `harvest/` — Go CLI `bookharvest` (F0: `qr`, `diary`; F1a: Tier 0), `aliases.yaml`
- `book/` — Quarto book; `_extensions/ol1n-blocks/` Lua filtr bloků; `chapters/`; `assets/`
- `book/diary/*.csv` — vstup proužků deníku (date,count)
- `play/links.csv` — cíle všech QR (`olin.now/k/<id>`)
- `editorial/atlas.csv` — věta a appka ke každému repu; `bookharvest atlas` z ní při buildu generuje `book/chapters/90-atlas.qmd` (necommituje se). Nová repa: `bin/atlas-seed.py <klon ol1n.now>` + skupina v `editorial/ATLAS_GROUPS.md`.
- `data/stats.json` — souhrny pro „Rok v číslech“: `bookharvest stats -collect` (z `raw/`, po tier0), build pak `bookharvest stats` → `89-rok-v-cislech.qmd`.
- Lokalizace: `Prompts/10-LOKALIZACE_PLAN.md`. Jazyky `editorial/i18n/langs.csv`, termíny `termbase.csv`; překlady `book/chapters-<kód>/` (ne `book/<kód>/`), texty generovaných částí `harvest/internal/locale/catalogs/`. `bookharvest i18n status|check|translate|profile`, build `make lang L=en`.
- `data/` — výstupy sběru; `raw/`, `inbox/`, `media/`, `private_names.txt` jsou mimo git. Commitují se jen odvozené soubory: `repos.json`, `timeline.csv`, `weeks/`, `first_seen.md`, `sweeps.json`, `d4_review.md`
- `harvest/detectors.yaml`, `harvest/gitleaks.toml` — detektory technologií, výjimky scrubu
- `editorial/` — osnova, styl, rozhovor, sondy
- `.claude/agents/moment-digger.md` — sonda na Haiku (F4)
- `run/` — binárky a náhledy (gitignored)

## Invarianty
- **Surová data nikdy do kontextu hlavní session.** Skripty píšou do souborů, čte se souhrn ≤ 150 řádků (§8).
- **Soukromá repa neexistují** (D4): ani jméno, ani obsah, ani počet. `scrub` hlídá `book/` i `data/`.
- Zprávy jiných lidí jen počítat, neukládat (D11). Tokeny jen z `.env`.
- Do tisku nikdy přímé adresy obchodů ani GitHubu; každý QR přes `play/links.csv`.
- Pruhy se liší ikonou a rámečkem, ne barvou (e-ink). Kód v `.hood` ≤ 60 znaků na řádek, ≤ 25 řádků.
- Atlas, statistiky, deník a QR generuje `bookharvest`, model je nepíše.
- `extract` čte jen publikovaný stav (`origin/<default>`), nikdy lokální nepushnutou práci. Jména autorů neukládá (jen `who`: own/bot/other; vlastní autoři v `.env` `OWN_AUTHORS`). Soukromá jména rep, e-maily a IP nahrazuje zástupným textem už při sběru.
- Statistiky počítají jen vlastní commity; sweepy (≥ 8 rep v jedné hodině) jsou jedna událost.
- Generované soubory (`book/assets/qr/`, `book/assets/diary/`, `book/index.typ`) se necommitují.
- Tisk 170 × 240 mm: rozměr nastavuje `book/assets/print/typst-show.typ` (kopie partialu orange-book s parametry width/height). Při upgradu Quarta ji porovnej s originálem.

## Bloky (zdroj)
`::: {.play slug="…"}`, `::: {.video id="…" frames="a.svg,b.svg"}`, `::: {.hood}`, `::: {.unlock skill="…" tool="…"}`, `::: {.mission stars="1-3"}`, `::: {.diary data="<csv>" from="…" to="…" commits="…"}`. Ukázka: `book/chapters/00-spike.qmd`.

## Odchylky
- `bin/` není ignorovaný (go šablona ho ignoruje); binárka `bookharvest` jde do `run/`.

## Kam dál
`STATUS.md`, `ACCOUNTS.md`, `BUDGET.md`, `Prompts/00-KNIHA_PLAN.md`.
