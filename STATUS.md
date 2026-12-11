# STATUS.md

## F1a — Tier 0 (GitHub) hotovo 2026-12-11, brána splněna

- `bookharvest` umí `repos`, `sync`, `extract`, `global`, `scrub`, `bundle`, `summary` a vše najednou přes `tier0` (`make tier0`). Druhý běh trvá kvůli cache `repo@HEAD` asi 1 s.
- **Výsledek prvního běhu** (detail v `data/raw/_summary.md`, mimo git):
  - 116 veřejných rep (44 z klonu bez blobů). Přeskočeno 10 soukromých rep a 1 vyřazené podle D4.
  - Okno D2 obsahuje 7 831 vlastních commitů, z toho 645 ve 27 hromadných zásazích (sweepech), 50 aktivních týdnů. 69 % commitů má Claude v Co-Authored-By.
  - Nejvíc commitů je v listopadu 2026 (2 505).
  - Bundly mají nejvýš 7 933 tokenů z 8 000. `scrub` je čistý.
- **Ochrana soukromí při sběru:** jména soukromých rep, e-maily a IP adresy se nahrazují zástupným textem už v `extract`. Jména autorů se neukládají. Statistiky počítají jen vlastní commity; cizí a botí commity (778 v okně, hlavně převzatá historie ComfyUI) se jen sečtou.
- Gitleaks: jediná výjimka (`harvest/gitleaks.toml`) jsou názvy modelů NIM („ocr-api: Nemotron…“).

## Čeká na Ol1na

- **D4 rozhodnuto 2026-12-11:** schváleno 11 označených rep, 1 vyřazeno. Rozhodnutí je v `harvest/d4.yaml`. Vyřazené repo se nesbírá a scrub hlídá jeho jméno stejně jako u soukromých rep.

1. Žádosti o exporty podle `ACCOUNTS.md` (Claude konverzace, Telegram, Steamworks, Cloudflare token, e-mail).
2. Transkripty Claude Code: na MacBooku je od 2026-12-11 nastavené `cleanupPeriodDays: 3650`. Na M2 a SPARKu zatím ne.

## Otevřené

- F0 nechal ukázkovou kapitolu se zástupnými daty (`book/diary/00-spike.csv`, řádky „spike“ v `links.csv`). Je potřeba je nahradit před F7.
- Kontrola na čtečce a zkušební tisk proběhnou v F5.

## Další

- **F1b** (adaptéry účtů) poběží, až dorazí exporty. Jako první má kanál bota na Discordu, který nepotřebuje balíček.
- **F2** (karty na lokálním modelu nebo Haiku): pilot A/B na 10 repech. Vstupem jsou hotové `data/raw/<repo>/bundle.md`.

## F0 — hotovo 2026-12-11

Kostra repa, Quarto spike (HTML, PDF 170 × 240 mm, EPUB bez chyb), `ACCOUNTS.md`. D1–D12 platí podle výchozích hodnot, D2 je potvrzená (uzávěrka 2026-12-24). Repo je od 2026-12-11 veřejné.
