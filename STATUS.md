# STATUS.md

## F0 — hotovo 2026-12-11

- **Rozhodnutí:** D1–D12 platí podle defaultů. D2 Ol1n potvrdil 2026-12-11: uzávěrka 2026-12-24, bez posunu na konec roku Koně. Repo „Kniha" = `Book2026`, od 2026-12-11 veřejné (rozhodnutí Ol1na).
- **Kostra repa** podle §10. Konvence přes sdílený `align-repo.sh` (stack go).
- **Quarto spike:** brána splněna. `book/chapters/00-spike.qmd` má všechny bloky (`diary`, `play`, `video`, `hood`, `unlock`, `mission`) a projde do:
  - HTML: hra se načte na tlačítko, video je vložené, `hood` je rozbalovací, mise mají zaškrtávátko v localStorage, heatmapa má tooltipy;
  - PDF (Typst): 170 × 240 mm, rámečky se liší čarou (plná, čárkovaná, tečkovaná) a ikonou, QR 22 mm s krátkou adresou;
  - EPUB: epubcheck 5.4.0 vrátil 0 chyb a 0 varování.
  - D10: Quarto stačí, nativní přepis webu není potřeba.
- **`bookharvest`** (Go): `qr` (z `play/links.csv`) a `diary` (proužky z CSV), s testy.
- **Paměť Claude:** export a `aliases.yaml` uloženy v `data/inbox/claude-memory/` (mimo git). Kopie `aliases.yaml` je v `harvest/` jako základ kroku `link`.
- **ACCOUNTS.md:** inventura 17 zdrojů s exportem, třídou soukromí a prioritou. Obsahuje i seznam žádostí, které musí udělat Ol1n.

## Čeká na Ol1na

1. Žádosti o exporty podle `ACCOUNTS.md` → „Co má Ol1n udělat teď“ (Claude export, Telegram, Steamworks, Cloudflare token, e-mail).
2. Transkripty Claude Code: na MacBooku jsou jen od 2026-10. Je potřeba zastavit mazání (`cleanupPeriodDays`) a sesbírat sessions z dalších strojů.

## Otevřené (nebrání F1a)

- Kontrola na skutečné čtečce a zkušební tisk: F5.
- Ukázková kapitola obsahuje zástupná data (`book/diary/00-spike.csv`, `links.csv` řádky „spike“). Před F7 je nahradit nebo smazat.
- Obálka a barvy (main-color orange-book je zatím modrá): F3/F8.

## Další: F1a

`bookharvest` Tier 0 nad GitHubem (§6.2): `repos`, `sync`, `extract`, `global`, `scrub`, `bundle`, `summary`. Brána: `_summary.md` existuje, `scrub` je čistý a Ol1n schválil `d4_review.md`.
