# STATUS.md

## Lokalizace L0 — infrastruktura (2026-12-17)

- Plán `Prompts/10-LOKALIZACE_PLAN.md`: en, de, pt-BR, ja, es, fr, pl, uk, vi.
- Hotovo: jazykové profily Quarta (generuje `bookharvest i18n profile`), popisky bloků v 10 jazycích (Lua), Atlas a Rok v číslech s `-lang` z katalogů (`cs`, `en`), termbase 29 pojmů v 10 jazycích, `i18n check` (bloky, nadpisy, fakta, kód, odkazy, zastaralost), `i18n translate` (kapitoly, katalog, Atlas) přes `claude-cli` nebo `litellm`.
- Brána L0 splněna: `make lang L=en` sestaví prázdnou anglickou knihu (HTML, PDF, EPUB bez chyb) vedle české.
- Rozhodnuto 2026-12-17: překládá Qwen na L40S (`bin/l40s-translate.sh`), písmo Noto Serif JP (`make fonts`), anglický pilot hned, názvy podle langs.csv.
- 2026-12-31 (Olin „pilot přelož přes Sonnet, zbytek na L40S; pak mě nech porovnat překlady“): anglická L1 a atlas od Sonnetu v knize, L1 od Qwenu v `editorial/i18n/compare/en-qwen/` pro porovnání (`bin/i18n-compare.py`). Katalogy a atlas pro 8 jazyků od Qwenu (ja katalog ručně opraven).
- Otevřené: volba modelu pro zbytek kapitol (Sonnet / Qwen / kombinace), zmrazení češtiny před plným překladem, rodilá revize katalogů (např. mezery v ja „… から …“).

## F5 — pilotní kapitola L1 (návrh 2026-12-12)

- `book/chapters/01-ctyri-na-klavesnici.qmd`, podklady v `editorial/dossiers/L1/`. Prošla dvěma zkušebními čtenáři na Haiku a jedním kolem oprav.
- Odpovědi Ol1na zapracované (`editorial/answers/L1.md`), tón schválil. Brána F5 ještě chybí: jedno dítě, jeden vývojář, zkušební tisk, čtečka.
- Doodlebugs nemají webový build, blok „Zahraj si“ proto vede na stránku hry (`mode="page"`).

## F6 — kapitola L2 (návrh 2026-12-12)

- `book/chapters/02-stary-kod-novy-kun.qmd`, podklady v `editorial/dossiers/L2/`. Odpovědi i připomínky dvou zkušebních čtenářů zapracované (`editorial/answers/L2.md`).
- Autor původní hry je v knize jen „kamarád“, beze jména, dokud sám nedá souhlas. Souhlas s předělávkou a uvedením u hry na Steamu podle repa Kiran existuje, na knihu se musí zeptat zvlášť.
- Screenshoty Kirianu z olin.now nepoužívat bez kontroly: na jednom je vidět adresa v domácí síti.

## F6 — kapitola L3 (návrh 2026-12-13)

- `book/chapters/03-krabice-z-5-dubna.qmd`, podklady v `editorial/dossiers/L3/`, odpovědi v `editorial/answers/L3.md`. Prošla dvěma zkušebními čtenáři a jedním kolem oprav.
- Rozhodnuto (Ol1n, 2026-12-13): AI jako důvod konce práce a odstupné bez částky smějí ven, básník pod pseudonymem. Zaměstnavatel se nejmenuje.
- Až se přepíše historie repa Kiran, změní se sha commitů od 2026-08-26: spustit znovu `make tier0` a opravit odkazy v osnově.

## F6 — kapitola L4 (návrh 2026-12-13)

- `book/chapters/04-tovarna-na-obrazky.qmd`, podklady v `editorial/dossiers/L4/`, odpovědi v `editorial/answers/L4.md`. Prošla dvěma zkušebními čtenáři a jedním kolem oprav.
- Ilustrace `book/assets/play/kirian-promeny.png`: dva nepřátelé ze čtyř commitů repa Kiran (2. 6., 7. 6., 9. 6., 14. 6.).

## F6 — kapitola L8 (návrh 2026-12-13)

- `book/chapters/08-mesto-a-navrat-domu.qmd`, podklady v `editorial/dossiers/L8/` (4 sondy), proužek `book/diary/08-mesto.csv` (2789, data jen do 2026-12-11: před vydáním znovu `make tier0`). Prošla dvěma zkušebními čtenáři a jedním kolem oprav.
- Chybí blok „Zahraj si“ (GTT a BabylonWars v prohlížeči): headless snímek zachytí jen načítání, potřeba snímek od Ol1na. Průšvih z osnovy „ověřit v rozhovoru“ zatím nahrazuje neměřitelná brána BabylonWars.
- Neověřeno: Doodlebugs na App Store 3. 12. (osnova); v kapitole proto není.

## F6 — kapitola L7 (návrh 2026-12-13)

- `book/chapters/07-prvni-verze-za-den.qmd`, podklady v `editorial/dossiers/L7/` (4 sondy), proužek `book/diary/07-za-den.csv` (1322; osnova uvádí 1700 i se sweepy), snímek `book/assets/play/kaceny.png`. Průšvih: adaptivní ikony Androidu, 20. 11. v šesti repech. Prošla dvěma zkušebními čtenáři a jedním kolem oprav.
- Historie Kiranu přepsána 2026-12-13 (sekce Provenance v community-posts.md). Změnily se dva citované commity: 68ccda885c → af3d49c1bf, 3a93c67889 → 9781a22a27; opraveno. Lokální klon ~/Dev/GitHub/Kiran stojí na staré historii, srovnává ho Ol1n.
- Otevřené: Ol1nův názor na otázku z osnovy „je víc appek lepší?“ (v kapitole zatím jen jako otázka v misi).

## F6 — kapitola L6 (návrh 2026-12-13)

- `book/chapters/06-kdo-hlida-stroj.qmd`, podklady v `editorial/dossiers/L6/` (5 sond), proužek `book/diary/06-hlidac.csv` (1347), snímek glóbusu `book/assets/play/storyteller.png`. Prošla dvěma zkušebními čtenáři a jedním kolem oprav.
- Veřejné repo PromoClown má v docs a výchozí konfiguraci LAN IP (8 výskytů na main); čeká na rozhodnutí Ol1na.

## F6 — kapitola L5 (návrh 2026-12-13)

- `book/chapters/05-boss-jmenem-obchod.qmd`, podklady v `editorial/dossiers/L5/` (5 sond), proužek `book/diary/05-obchod.csv` (847). Prošla dvěma zkušebními čtenáři a jedním kolem oprav.
- Chybí blok „Zahraj si“: pico8-hollow-vibe nemá veřejný odkaz. Data schválení MirrorBoothu a Kirianu z osnovy (30. 7., 15. 8.) v commitech nejsou, v kapitole proto nejsou.
- Otevřené: proběhlo sezení s dětmi (jen plán z 14. 8.)? Co Ol1n v létě hrál?
- Obálky: `bin/cover-popart.py <běh> <seed> <out.jpg>`, vstup je běh portrétů z Ol1nLLM labu (mimo git), výstup 176 × 246 mm se spadávkou.

## F3 — osnova, styl, rozhovor (osnova schválena 2026-12-12)

- Hotový návrh: `editorial/OUTLINE.md` (8 levelů, 36 momentů s ověřeným sha), `STYLE.md`, `INTERVIEW.md`, `ATLAS_GROUPS.md` (všech 116 rep).
- **Oprava premisy:** Spark koupen 2026-04-05, ne na Vánoce. L1 je Claude Code + Doodlebugs, Spark přichází v L3.
- **Zbývá:** odpovědi na INTERVIEW. Do veřejného repa smějí (souhlas Ol1na 2026-12-12). Popisy v `harvest/aliases.yaml` zůstávají (rozhodnutí Ol1na).

## F1b — adaptéry účtů (rozpracováno 2026-12-12)

- `bookharvest ingest -source <zdroj>` → `data/events/<zdroj>.jsonl` (mimo git, obsahuje text zpráv), počty v `run/ingest-<zdroj>.json`.
- **Discord hotovo** z balíčku účtu: 268 událostí ze serveru Ol1n.dev, 36 přiřazených k repu. Balíček má jen vlastní zprávy; soukromé a cizí servery se jen počítají. Zprávy botů se do knihy neberou (rozhodnutí 2026-12-12).
- **Claude chat hotovo** z exportu 2026-12-12: 252 konverzací (27. 3. – 11. 12. 2026), 36 přiřazených k repu, 2 vynechané kvůli soukromým repům. Bere se jen datum, název a první prompt. Nepřiřazené můžou být osobní: do knihy a bundlů nesmí bez kontroly. Konverzace před 27. 3. v exportu nejsou.
- **YouTube:** díly 1–4 z 18 staženy (Takeout platí do 2026-12-18). CSV nemá názvy videí. `bin/move-takeout.sh` přesouvá díly z Downloads.
- **Telegram:** odložen rozhodnutím Ol1na 2026-12-12 (nic velkého tam není), F3 na něj nečeká. Doplní se později.

## F2 — karty a týdny hotovo 2026-12-11, brána splněna

- `bookharvest cards|weeks|index|pilot-review`. Backendy: `claude-cli` (Haiku pod předplatným, `ANTHROPIC_API_KEY` se odebírá) a `litellm` (OpenAI API, JSON schéma).
- Lokální model běží na **L40S**, ne na SPARKu (rozhodnutí Ol1na 2026-12-11). Fronta qctl byla plná, proto se karty přidaly k serveru Qwen3.6 Pohádkomatu (`bin/l40s-cards.sh`, souběh 4).
- Pilot A/B (`editorial/pilot/F2_PILOT_REVIEW.md`): Haiku i Qwen3.6 měly 9/10 validních karet. **Ol1n vybral Qwen3.6-35B-A3B.**
- Plný běh: **116/116 karet prošlo validátorem**, eskalace na Sonnet nebyla potřeba. Tokeny 720k vstup / 218k výstup, 25 min, `data/cards/`.
- `data/weeks.md` je hotové na Haiku (50/50 týdnů). `data/index.md` má 11,7k tokenů (strop 15k) a pokrývá všechna repa.
- Další krok: **F3** (osnova z `data/index.md`). F1b až přijdou exporty.

## F1a — Tier 0 (GitHub) hotovo 2026-12-11, brána splněna

- `bookharvest` umí `repos`, `sync`, `extract`, `global`, `scrub`, `bundle`, `summary` a vše najednou přes `tier0` (`make tier0`). Druhý běh trvá kvůli cache `repo@HEAD` asi 1 s.
- **Výsledek prvního běhu** (detail v `data/raw/_summary.md`, mimo git):
  - 116 veřejných rep (44 z klonu bez blobů). Přeskočeno 10 soukromých rep a 1 vyřazené podle D4.
  - Okno D2 obsahuje 7 831 vlastních commitů, z toho 645 ve 27 hromadných zásazích (sweepech), 50 aktivních týdnů. 69 % commitů má Claude v Co-Authored-By.
  - Nejvíc commitů je v listopadu 2026 (2 471).
  - Bundly mají nejvýš 7 933 tokenů z 8 000. `scrub` je čistý.
- **Ochrana soukromí při sběru:** jména soukromých rep, e-maily a IP adresy se nahrazují zástupným textem už v `extract`. Jména autorů se neukládají. Statistiky počítají jen vlastní commity; cizí a botí commity (778 v okně, hlavně převzatá historie ComfyUI) se jen sečtou.
- **D4 rozhodnuto 2026-12-11:** schváleno 11 označených rep, 1 vyřazeno. Rozhodnutí je v `harvest/d4.yaml`. Vyřazené repo se nesbírá a scrub hlídá jeho jméno stejně jako u soukromých rep.
- Gitleaks: jediná výjimka (`harvest/gitleaks.toml`) jsou názvy modelů NIM („ocr-api: Nemotron…“).

## Čeká na Ol1na

1. Žádosti o exporty podle `ACCOUNTS.md` (Telegram, Steamworks, Cloudflare token, e-mail).
2. Transkripty Claude Code: na MacBooku je od 2026-12-11 nastavené `cleanupPeriodDays: 3650`. Na M2 a SPARKu zatím ne.

## Otevřené

- F0 nechal ukázkovou kapitolu se zástupnými daty (`book/diary/00-spike.csv`, řádky „spike“ v `links.csv`). Je potřeba je nahradit před F7.
- Kontrola na čtečce a zkušební tisk proběhnou v F5.

## Další

- **F1b** (adaptéry účtů) poběží, až dorazí exporty. Jako první má kanál bota na Discordu, který nepotřebuje balíček.

## F0 — hotovo 2026-12-11

Kostra repa, Quarto spike (HTML, PDF 170 × 240 mm, EPUB bez chyb), `ACCOUNTS.md`. D1–D12 platí podle výchozích hodnot, D2 je potvrzená (uzávěrka 2026-12-24). Repo je od 2026-12-11 veřejné.

## Odpovědi 2026-12-14
- Zapracováno: L3 (1. 4. bez práce), L5 (sezení s dětmi se nekonalo), L7 (odpověď na „je víc appek lepší?“), L8 (Doodlebugs v App Storu 3. 12., hry srpen–prosinec). Zdroj: `editorial/answers/L5-L8.md`.
- Otevřené: data schválení MirrorBooth a Kirianu; snímky GTT/BabylonWars; druhý běh selfie (zatím 12-09).
- Kiran: lokální klon má pojistku v `pre-push` proti staré historii; pracovní klony přepisu smazány.

## F6 — Atlas projektů (2026-12-15)
- `bookharvest atlas`: karta na každé ze 116 rep (111 karet, 5 obsahových balíčků je u hlavního projektu). Věty v `editorial/atlas.csv`: 52 z olin.now (`apps/*/meta.md`), 64 přepsaných z karet Tier 1. Období a počty commitů z `timeline.csv`, levely z fact markerů kapitol.
- 52 QR `A-<slug>` v `play/links.csv` na `olin.now/<slug>.html`; všechny stránky odpověděly 200.
- Otevřené: přesměrování `olin.now/k/<id>` zatím neexistuje (F7). Technologie BabylonWars (Lua, Swift) zkontrolovat.
- PromoClown: LAN IP odstraněna, PR #31 mergnutý 2026-12-15.
- Rok v číslech hotový (generovaný, `bookharvest stats`, před Atlasem; data do 13. 12., před vydáním `stats -collect` po tier0). Záhlaví nečíslovaných kapitol opraveno, BestBet v Datech a pokusech.
- Distribuce doplněna do plánu (§5.7, fáze F8b): Apple Books v ČR prodává, Google Play Books bez JS, KDP češtinu nepodporuje.
- Slovníček (26 hesel) a stránka Pro rodiče hotové v návrhu; u rodičů čekají ceny předplatného a účtů na Ol1na.
- „Jak vznikla tahle kniha“ hotová v návrhu (93-jak-vznikla.qmd).
- Chybí příloha Pravěk (2017–2020, potřebuje podklady od Ol1na).
