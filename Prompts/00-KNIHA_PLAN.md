# KNIHA_PLAN.md — „Rok ohnivého koně"

> Handoff pro Opus v Claude Code. Napsáno 2026-12-11. Stav: F0 hotovo 2026-12-11 (viz `STATUS.md`). Repo „Kniha" = tohle repo `Book2026`; plán leží v `Prompts/00-KNIHA_PLAN.md`.
> Každá fáze = nová session. Session začíná přečtením tohoto souboru (jen §2, §8 a své fáze v §7) a `STATUS.md`.

## 0. Co stavíme

Kniha-deník o roce s Claude Code: Vánoce 2025 (Doodlebugs) → Vánoce 2026. NVIDIA DGX Spark přibyl 5. 4. 2026 (opraveno 2026-12-12: nebyl to vánoční dárek).

- Jeden zdroj textu → tři výstupy: tištěné PDF, EPUB pro e-ink, interaktivní web na olin.now/kniha.
- Dvě publika: vývojáři a děti (se zvědavým dospělým po boku).
- Zdroj faktů: GitHub účet `lioilsources` jako páteř + ostatní digitální účty (Discord Ol1n.dev, Telegram, TikTok, YouTube, obchody, Steam, Nintendo, Cloudflare, telemetrie… viz §3.1) + krátký rozhovor s Ol1nem (data vědí *co*, ne *proč*).
- Tvrdé omezení: nespálit týdenní limit předplatného. Surová data proto nikdy nejdou do kontextu drahého modelu.

## 1. Výchozí stav (zjištěno 2026-12-11)

- Účet má 135 repozitářů. V rozsahu knihy je 116 veřejných s pushem v roce 2026. Soukromá repa jsou mimo knihu úplně (D4). Repa z let 2017–2020 jsou mimo rozsah (veřejná z nich viz příloha „Pravěk").
- `pushed_at` klame: desítky rep mají push ve stejné minutě (2026-11-17 ~21:30, 2026-11-22 ~16:25, 2026-11-28 ~13:27, 2026-12-10 ~01:00). Časovou osu stavět na author date commitů; hromadné zásahy („sweepy") detekovat a brát jako jednu událost.
- Data vzniku rep a počty commitů jsem neviděl. Osnova v §4.2 je proto hypotéza, kterou potvrdí až data z F1–F2.

## 2. Rozhodnutí s defaulty

Opus je na začátku F0 potvrdí s Ol1nem jedním dotazem. Bez odpovědi platí default.

| # | Rozhodnutí | Default |
|---|---|---|
| D1 | Jazyk | Česky; EN vydání později jako překladový průchod |
| D2 | Rozsah | **Rozhodnuto 2026-12-11: „Ročník 1" 2025-12-24 → uzávěrka dat 2026-12-24.** Rok ohnivého koně trvá 2026-02-17 → 2027-02-05; Vánoce 2025 až 16. 2. 2026 jsou ještě rok Hada, tedy prolog. Posun na 2027-02-05 zamítnut |
| D3 | Edice | Jedna kniha se dvěma pruhy (příběh pro všechny + boxy pro vývojáře). Dětská a vývojářská edice z téhož zdroje až jako rozšíření |
| D4 | Soukromé a cizí věci | **Rozhodnuto 2026-12-11: soukromá repa se v knize nezmiňují vůbec** — ani jménem, ani obsahem, ani v počtech. Sběr je přeskočí už v kroku `repos`. U veřejných rep se klientské práce a projekty na cizím konceptu zařadí až po výslovném schválení; seznam vyrobí F1a |
| D5 | Otevřenost | Náklady (hardware, předplatné, účty) ano. Výnosy a osobní rovina (odchod na volnou nohu) jen v míře, kterou Ol1n určí v rozhovoru |
| D6 | Model pro karty (Tier 1) | Rozhodne pilot A/B na 10 repech: lokální model na Sparku vs. Haiku |
| D7 | Claude jako zdroj: transkripty Claude Code, konverzace z aplikace Claude, paměť Claude | Ano. Z konverzací jen Ol1novy vlastní prompty; z paměti jen soubory o projektech a způsobu práce. Soubory o lidech, kariéře a hledání práce ne. Nic surového se necommituje |
| D8 | Tisk | 170 × 240 mm, barevně, PDF přes Typst; způsob tisku (kopírák / tisk na zakázku) rozhodnout před F8 |
| D9 | Název a průvodci | **Rozhodnuto 2026-12-11: „Rok ohnivého koně"** (podtitul navrhne F3, např. „deník vibe kodéra"). Průvodci z loga Ananas&Bananas: Ananas vede dětský pruh, obvodový had vývojářský |
| D10 | Web | **Spike F0 2026-12-11: Quarto stačí.** Quarto HTML nasazené pod olin.now/kniha (PR do repa webu). Nativní přepis do stacku webu jen pokud spike v F0 ukáže, že Quarto nestačí |
| D12 | Astro appka v knize | Hvězdný deník u klíčových momentů + promo přes QR. Tvrzení „funguje to" jen podle výsledku testů z §4.6, otištěného tak, jak vyjde |
| D11 | Účty mimo GitHub | Zařadit všechny, které projdou inventurou `ACCOUNTS.md`. Obsah: veřejné příspěvky, kanály vlastních botů a Ol1novy vlastní zprávy. Zprávy jiných lidí (DM, skupiny) se nezařazují, jen se počítají |

## 3. Zdroje, seřazené podle „hodnota za token"

| Zdroj | Co dá | Jak se čte | Cena |
|---|---|---|---|
| `*_PLAN.md` v repech + jejich historie | Záměr, návrh, „proč" — nejhutnější materiál | Tier 0 kopíruje, Tier 1 shrne | nízká |
| README, web projektů (repo ol1n.now), store metadata | Hotové popisy, existující screenshoty a videa | Tier 0 indexuje; nic se negeneruje znovu | 0 |
| CLAUDE.md, `.claude/` (agents, skills, commands) + historie | Jak se vyvíjel způsob práce s agentem = „toolkit, který si postavíš" | Tier 0 + cílená sonda v Tier 3 | nízká |
| Commit log (datum, zpráva, soubory, +/−, trailery) | Kostra časové osy, statistiky, vtipné zprávy | Tier 0 → JSONL; LLM vidí jen předměty seskupené po týdnech | 0 / nízká |
| Tagy, releasy, verze buildů | Milníky (první vydání do obchodu) | Tier 0 | 0 |
| Diffy a zdrojáky | Ukázky kódu, před/po | Jen cílené sondy na konkrétní sha (Tier 3) | střední, omezená |
| Transkripty sessions `~/.claude/projects/**/*.jsonl` (D7) | Skutečné Ol1novy prompty; infografika „jak mluvím s agentem" | Lokálně; nejdřív ověřit, co na disku zbylo (staré transkripty Claude Code podle nastavení maže) | 0 (Spark) |
| Rozhovor s Ol1nem | Motivace, pocity, průšvihy, co by udělal jinak | Opus se ptá, Ol1n odpovídá hlasem, přepis lokálně | nízká |

### 3.1 Účty mimo GitHub

Každý účet má v knize svou roli. Všechny procházejí stejným trychtýřem jako GitHub: adaptér → normalizované události (§6.3) → týdenní shrnutí. Vstup pro drahý model se tím nezvětší.

| Účet | Role v knize | Export bez LLM | Soukromí |
|---|---|---|---|
| Discord Ol1n.dev (server, kanály bota) | Provozní deník: deploye, vydání, týdenní changelogy, milníky | Historie kanálů přes API vlastním botem; osobní zprávy jen z oficiálního balíčku dat | kanály bota: vlastní; cizí zprávy: třetí strany |
| Telegram (notifikace PromoClown, vlastní kanály) | Deník průšvihů: co selhalo a kdy se muselo zasáhnout ručně | Export historie chatu do JSON z desktopové aplikace | vlastní; cizí chaty ven |
| TikTok @lioilsocial | Jak to vypadalo navenek; krátká videa → snímky + QR | Oficiální stažení dat (seznam videí, data, popisky); originály z PromoHubu | veřejné |
| YouTube @OlíVořechovský | Delší ukázky a dema | YouTube Data API nebo `yt-dlp --flat-playlist --dump-json`; titulky; originály z Takeoutu | veřejné |
| App Store Connect, Google Play Console, StoreMetrics | Kdy to začalo být doopravdy: vydání, zamítnutí, první recenze, čísla | Data, která už StoreMetrics sbírá; reporty z konzolí | vlastní; čísla podle D5 |
| Claude Code: transkripty sessions | Jak se mluví s agentem při stavbě | Lokální JSONL (ověřit, co na disku zbylo) | vlastní |
| Aplikace Claude: prompty z konverzací | Zrod nápadů: první prompt o projektu, vznik každého plánu | Export dat účtu (ověřit, co obsahuje); brát jen zprávy psané Ol1nem | vlastní |
| Paměť Claude (soubory o projektech) | Hotový rejstřík: ~90 projektů s popisem, aliasy, názvy plánů a daty; pohled „co si o mně pamatuje stroj" | Jednorázový export projektových souborů do `data/inbox/claude-memory/` | vlastní; soubory o lidech, kariéře a hledání práce se neexportují |
| Grafana / telemetrie Sparku | Pohled stroje: vytížení GPU, pády, migrace modelů | Export časových řad do CSV | vlastní |
| Fotky z mobilu | Fyzický svět: rozbalení Sparku, pracovní stůl, lidé u prototypů | Ruční výběr ~50 fotek do složky | vlastní; lidé na fotkách se souhlasem |
| E-mail (potvrzení a zamítnutí z obchodů, účtenky) | Přesná data byrokracie, časová osa nákladů | Ruční export jednoho štítku | vlastní |
| Cloudflare | Mapa infrastruktury v čase: kdy která subdoména a služba začala žít (DNS, tunely, nasazení) | API s tokenem jen pro čtení: zóny, DNS záznamy s datem vzniku, tunely, nasazení; ověřit, jak daleko sahá audit log | vlastní; nezveřejňovat IP adresy, ID tunelů a účtu |
| Steam | Dvě role: Kirian jako vydaná hra (stránka, vydání, recenze, čísla) a Ol1n jako hráč (knihovna, odehraný čas) | Hra: veřejná data obchodu + reporty ze Steamworks (CSV). Hráč: Steam Web API nebo export dat účtu | veřejné / vlastní; prodeje a wishlisty podle D5 |
| Nintendo | Co hrál, když co stavěl: koupené a hrané hry jako rodokmen inspirace | Historie nákupů z webu účtu; odehraný čas z profilu konzole nebo z aplikace. Když export neexistuje, ruční seznam do `data/inbox/nintendo/games.csv` (hra, datum koupě, hodiny) | vlastní |
| Další (X, Roblox, e-shop, generované obrázky s metadaty…) | Doplní inventura | Podle inventury | Podle inventury |

Postup:
1. V F0 vznikne `ACCOUNTS.md`, předvyplněný z tabulky výše (Ol1n 2026-12-11 potvrdil, že další účty ho nenapadají — neptat se znovu, jen doplnit, co vyplyne z dat). Opus ke každému doplní roli, způsob exportu (ověřit aktuální postup u každé služby), třídu soukromí a prioritu.
2. **O exporty požádat hned v F0** — balíčky dat z TikToku, Discordu a Googlu chodí hodiny až dny.
3. Exporty dělá Ol1n sám oficiální cestou a ukládá je do `data/inbox/<zdroj>/`. Agent nedostává hesla; API tokeny jen z prostředí, nikdy do repa. Žádné stahování přes uživatelské tokeny mimo podmínky služeb.
4. Videa: `ffmpeg` vytáhne 4–8 klíčových snímků, přepis řeči běží lokálně na Sparku. Do knihy jdou snímky + QR, video samo jen na web.
5. Stav exportů k 2026-12-11: Google Takeout (jen YouTube: kanály, videa, metadata, playlisty, komentáře, demografie) a TikTok (JSON: příspěvky, komentáře, profil) jsou vyžádané; odkazy přijdou e-mailem, respektive do TikToku na kartu „Stáhnout data".
6. Discord: balíček dat účtu `lioilsources` je vyžádaný 2026-12-11 (kategorie Account, Messages, Servers); může trvat až 30 dní, odkaz přijde na e-mail účtu. Účet má nově heslo a ověřený e-mail. Historii kanálů serveru brát tokenem bota z jeho běžícího nasazení; na balíček se nečeká.
7. Paměť Claude: export existuje (2026-12-11) — `claude-memory-export.md` (91 souborů z areas a topics, oddělených řádkem `<!-- FILE: ... -->`) a `aliases.yaml` (366 aliasů z frontmatteru jako základ pro krok `link`). Ol1n je uloží do `data/inbox/claude-memory/`; adaptér `claude-memory` z nich čte, nic dalšího z paměti nežádat.

## 4. Struktura knihy

### 4.1 Doporučení: hybrid, ne jedna osa

- **Páteř = chronologie po etapách („levely"), ne po kalendářních týdnech.** Týdny jsou nerovnoměrné a čtou se jako changelog. Pocit deníku udrží datumová razítka, proužek s heatmapou na začátku kapitoly a citované commit zprávy.
- **Projekty = případovky uvnitř levelů.** Každý level nese 1–2 vlajkové projekty. Zbylých ~100 rep jde do Atlasu (jedna karta na projekt), jinak z knihy bude katalog.
- **Skilly a toolkit = průřezová vrstva.** Každý level něco „odemkne" (skill + nástroj); souhrnně je to v části Dílna a ve stromu dovedností.

### 4.2 Osnova (hypotéza — Opus ji v F3 potvrdí nebo přeskládá podle dat)

> Část B nahrazuje od 2026-12-12 `editorial/OUTLINE.md`. Levely níže vycházely z mylného předpokladu, že Spark byl pod stromečkem.

**Část A — Start**
- A1 Co je vibe coding (a co není). Otevřít scénou, ne definicí.
- A2 Co umět, než začneš. Dvě verze: pro dítě / pro vývojáře. Poctivě říct, co se přeneslo z 20 let praxe (architektura, čich na chyby, vědět, jak vypadá „hotovo") a co jde i bez ní.

**Část B — Cesta (levely)**
- L1 Vánoce 2025 — Krabice pod stromečkem: Spark, Claude Code, Doodlebugs. Prolog: ještě rok Hada (had je i v logu).
- L2 Zima — Stroj se učí mluvit: lokální modely (Ollama → NIM → vLLM), první malé nástroje.
- L3 Jaro — Na vlastní noze (04/2026): z koníčku práce; domácí infrastruktura.
- L4 Léto — Továrna na obrázky: ComfyUI, LoRA, postavy, UGC.
- L5 Pozdní léto — První appka v obchodě; „boss fight" App Store a Google Play. Kirian na Steamu sem nebo do L7 podle data vydání.
- L6 Podzim — Továrna na appky: plán → kódovací model → pipeline; Director a agent hub.
- L7 Podzim/zima — Hry a světy (GTT, DoggioWars/BabylonWars, Naproti, Alchymio).
- L8 Zima 2026 — Stroj, který se učí ode mě (agenttune, swarm, hlídání Sparku); co dál.

**Část C — Dílna (tematicky, kratší kapitoly)**
- C1 Co se musíš rychle doučit (plán před kódem, řízení kontextu, ověřování spuštěním, pipeline místo ručních kroků, vydávání, generování grafiky a zvuku, kdy se vyplatí lokální model).
- C2 Toolkit koupený (stroje, předplatné, vývojářské účty, doména) — s cenovkami podle D5.
- C3 Toolkit postavený — „strom nástrojů": který nástroj vznikl z jaké bolesti v jakém projektu. Kandidáti podle názvů rep (ověřit daty): ol1n_platform_kit, ol1n_store_kit, ol1n_liveops, Ol1nTelemetry, StoreMetrics, status-collector, factory-gate, PromoClown, PromoHub, AiStack, AiController, video-stack, ComfyUI-Custom-SPARK, Distribution, Poster, agenttune.
- C4 Jak se mluví s agentem: anatomie jednoho skutečného plánu s poznámkami, vývoj CLAUDE.md v čase, 20 promptů, které fungovaly, a 5, které ne.
- C5 Co se nepovedlo: hřbitov nápadů, limity, pády, slepé uličky.
- C6 Rok v číslech (generováno z dat).
- C7 Funguje to? Test Astro appky na vlastním roce (§4.6).

**Část D — Atlas projektů** (generovaný ze šablon, ne psaný modelem): karta na projekt — jedna věta, stav, stack, období, QR „zahraj si", z čeho vznikl a co z něj vzniklo.

**Přílohy:** slovníček s obrázky · stránka pro rodiče (účty, náklady, soukromí) · jak vznikla tahle kniha (popis téhle pipeline — kniha je sama poslední případovkou) · „Pravěk": jedna dvoustrana 2017–2020 (ručně psané úlohy na pohovory vs. rok 2026).

### 4.3 Šablona kapitoly (pevné bloky)

| Blok | Pro koho | Obsah |
|---|---|---|
| Deník | všichni | datumy, počet commitů, mini heatmapa etapy |
| Příběh | všichni | co se stalo a proč; hlavní text |
| Zahraj si | děti (a všichni) | QR / tlačítko na hratelný prototyp, screenshot |
| Podívej se | všichni | pásek 3–4 snímků z videa (TikTok / YouTube) + QR na video |
| Pod kapotou | vývojáři | ukázka kódu ≤ 25 řádků, schéma, úryvek skutečného plánu nebo promptu |
| Odemčeno | všichni | nový skill + nový nástroj (posun ve stromu dovedností) |
| Průšvih | všichni | co se rozbilo a jak se to řešilo |
| Mise pro tebe | děti / začátečníci | úkol s obtížností 1–3 hvězdy (např. „napiš zadání své hry jednou větou") |

### 4.4 Pravidla pro dvě publika

1. Dětský pruh (Příběh, Zahraj si, Mise) nikdy nezávisí na vývojářském. Kdo boxy „Pod kapotou" přeskočí, nic neztratí.
2. Věty v dětském pruhu ≤ 20 slov, žádný nevysvětlený žargon; termín při prvním výskytu odkazuje do slovníčku.
3. Vývojářský pruh ukazuje skutečné artefakty (plán, prompt, diff, čísla), ne učebnicové příklady.
4. Herní mechaniky: levely, strom dovedností, „boss fighty", sběratelské karty projektů se statistikami.
5. Každá kapitola má aspoň jednu věc, kterou jde do 10 sekund spustit v prohlížeči.
6. Humor bere materiál ze skutečných commit zpráv, ne z vymyšlených vtipů.
7. Pruhy se odlišují ikonou a rámečkem, ne jen barvou (e-ink je šedý).

### 4.5 Co dalšího se do knihy hodí

„Zrod nápadu": datum prvního promptu o projektu proti prvnímu commitu (jak dlouho trvá cesta od nápadu ke kódu) · stránka „Co si o mně pamatuje stroj" s vybranými záznamy z paměti Claude · pruh „Hraju → stavím" v každém levelu: hry z Nintenda a Steamu hrané v tom období a co z nich přešlo do vlastních her (data řeknou co a kdy, souvislost dodá rozhovor) · mapa domény: jak přibývaly subdomény a služby (z Cloudflare) · den v životě (Director session, řízení z mobilu) · galerie výroby grafiky (varianty a výběr) · deník hardwaru (benchmarky, migrace modelů) · co AI neudělala a muselo se ručně (byrokracie obchodů, vkus, rozhodnutí co stavět) · krátké citace lidí, pro které appky vznikly (se souhlasem) · podíl commitů s Claude v traileru a které modely se v roce střídaly (pokud to trailery obsahují).

Jen web: „stroj času" u 2–3 vlajkových projektů (hratelný build ze tří bodů historie), klikací strom dovedností, průzkumník heatmapy, posuvník před/po, tlačítko „zkopíruj prompt".

### 4.6 Propojení s Astro appkou (AstroMat/EzoMat)

Cíl: promo appky a poctivá odpověď na otázku, jestli funguje. Název knihy to rámuje sám.

**Hvězdný deník.** Ke každému klíčovému momentu z osnovy (40–60 dat) vygeneruje appka svůj výklad pro ten den. V knize je to malá karta v bloku Deník + QR na appku (`olin.now/k/…`; id nese kapitolu, takže promo jde změřit). Na webu navíc pole „zadej své datum" s odkazem do appky. Appka má i vlastní kartu v Atlasu.

**„Funguje to?" jsou dvě různé otázky a kniha testuje obě:**

1. *Počítá appka správně?* Ověřitelné: polohy Slunce, Měsíce a planet, znamení, fáze Měsíce a čínský kalendář pro všechna data momentů se porovnají s nezávislou efemeridou. Výstup: tabulka shoda/neshoda. Zároveň je to regresní test appky.
2. *Sedí výklad na to, co se stalo?* Párování po faktu „potvrdí" cokoli, protože výklady jsou obecné. Tvrdit, že to funguje, jde jen po slepém testu:
   - výklady pro všechna data vygenerovat a zmrazit (hash, čas) dřív, než je kdokoli porovná s událostmi; generování nesmí vidět data z knihy;
   - ke každému momentu dát skutečný výklad a 3 výklady z náhodných jiných dnů;
   - hodnotitel (Ol1n naslepo, ideálně i 2–3 nezávislí lidé) vybere, který ze 4 sedí nejlíp;
   - náhoda = 25 %; uvést počet momentů, podíl zásahů a jednoduchý binomický test;
   - výsledek se otiskne tak, jak vyjde.

Kapitola C7 popíše test a výsledek. Pro děti je to lekce, co je férový pokus; pro vývojáře návrh experimentu. Bez slepého testu se Hvězdný deník prezentuje jako hra („co na ten den říkaly hvězdy"), ne jako důkaz.

Pipeline: §6.8.

## 5. Výstupy a toolchain

### 5.1 Jeden zdroj: Quarto book

- Projekt typu `book`, kapitoly v `.qmd` (Markdown). Formáty: `html` (web), `typst` (tiskové PDF; knihy přes Typst jsou v Quartu od verze 1.9), `epub`.
- Podmíněný obsah přes `::: {.content-visible when-format="html"}`.
- F0 obsahuje spike: jedna ukázková kapitola se všemi bloky musí projít do všech tří formátů. Když Quarto neprojde, záloha je Pandoc + Typst pro PDF/EPUB a web ve stacku olin.now ze stejných Markdown souborů.

### 5.2 Vlastní bloky a jejich podoba v každém formátu

Bloky se píšou jako fenced divs, vykreslí je jeden Lua filtr (`_extensions/ol1n-blocks`).

| Blok ve zdroji | Web | Tisk | E-ink |
|---|---|---|---|
| `::: {.play slug="kaceny"}` | vložená hra / tlačítko | screenshot + QR + krátká adresa | screenshot + odkaz |
| `::: {.video id="…"}` | vložený přehrávač | pásek snímků + QR | pásek snímků + odkaz |
| `::: {.hood}` | rozbalovací box, kopírování kódu | rámeček s hadem | rámeček, kód ≤ 60 znaků na řádek |
| `::: {.unlock skill="…" tool="…"}` | animace ve stromu dovedností | odznak | odznak |
| `::: {.mission stars="2"}` | zaškrtávací úkol | rámeček s Ananasem | rámeček |
| `::: {.diary}` | interaktivní heatmapa | statický proužek | statický proužek |

### 5.3 Tisk
Obrázky 300 dpi, QR aspoň 20 mm, kód neproporcionálním písmem bez zalamování uprostřed tokenu. Barevný tisk je drahý: zkontrolovat, že kniha funguje i černobíle (stejná kontrola poslouží e-inku).

### 5.4 E-ink
EPUB 3, přeformátovatelný. Interaktivita se rovná odkazům — skutečná interakce žije na webu, e-ink na ni odkazuje. Ověřit `epubcheck` a na skutečné čtečce. (V účtu je repo Kindlify; nevím, co přesně dělá — pokud řeší převod pro čtečky, zvážit jeho použití.)

### 5.5 Web
`_book/` se nasazuje pod olin.now/kniha přes PR do repa webu. Hratelné buildy pod `olin.now/play/<slug>/`. Web je průběžně aktuální („živá kniha"), tisk je snímek Ročníku 1. Návody závislé na verzích nástrojů patří jen na web; do tisku principy a příběh.

### 5.6 QR a odkazy
Do tisku nikdy přímé adresy obchodů ani GitHubu. Každý QR míří na `olin.now/k/<id>`, cíl určuje tabulka `play/links.csv`. QR se generují při buildu. Id nese číslo kapitoly, takže jde měřit, odkud čtenáři přicházejí.

### 5.7 Distribuce (doplněno 2026-12-17, ověřeno na stránkách obchodů)
Interaktivita knihy jsou QR a odkazy na web, ne JavaScript v EPUBu. Proto stačí jeden přeformátovatelný EPUB 3 pro všechny obchody.

- **ISBN:** zdarma od Národní knihovny ČR; zvlášť pro tisk, EPUB a PDF. Tištěné vydání odevzdává povinné výtisky.
- **Apple Books:** v Česku prodává knihy („Book purchases“ na stránce dostupnosti Apple Media Services). Jako jediný obchod podporuje JavaScript v EPUB 3; vlastní interaktivní vydání jen pokud se později vyplatí. Účet: Apple Books for Authors přes App Store Connect (přihlašuje Ol1n).
- **Google Play Books:** EPUB i PDF přes Partner Center; JavaScript nepodporuje. Odkazy a QR fungují.
- **Kindle / KDP:** čeština není v seznamu podporovaných jazyků ani pro e-knihy, ani pro tisk. Česká verze přes KDP nejde; možnost až u případného anglického vydání.
- **Česká e-knihkupectví:** Palmknihy (distribuce i do dalších obchodů), Kosmas, eReading, Martinus.
- **Kobo:** Kobo Writing Life.
- **Vlastní prodej:** olin.now/kniha, EPUB a PDF bez prostředníka; web zůstává zdarma jako živá kniha.
- **Tisk:** česká tiskárna, tisk na objednávku nebo malý náklad, formát 170 × 240 mm (D8).

## 6. Pipeline sběru

### 6.1 Zásady
- Jeden Go CLI `bookharvest` (žádný bash, Python jen pokud by ho vyžadoval lokální model).
- Vše idempotentní, klíč cache = `repo@HEAD`. Checkpoint po každém repu (Spark občas spadne — běh musí jít znovu spustit a pokračovat).
- Výstupy do `data/`; hlavní session čte jen souhrny.

### 6.2 Tier 0 — deterministický sběr (0 tokenů)

Podpříkazy:

1. `repos` — `gh repo list lioilsources --limit 300 --json name,createdAt,pushedAt,isPrivate,isFork,primaryLanguage,description,url` → `data/repos.json`. Filtr: bez forků, bez soukromých (D4), v rozsahu D2. Názvy soukromých rep uložit jen do `data/private_names.txt` (mimo git) pro krok `scrub`.
2. `sync` — použít lokální klony (kořen v `REPOS_ROOT`), `git fetch`. Chybějící doklonovat s `--filter=blob:none`; u nich brát změny z `git log --raw` (nestahuje bloby s assety), ne z `--numstat`.
3. `extract` — pro každé repo do `data/raw/<repo>/`:
   - `commits.jsonl`: sha, author date, předmět, tělo (≤ 300 znaků), počet souborů, +/−, dotčené adresáře 1. úrovně, trailery `Co-Authored-By`.
   - `docs/`: README, `*_PLAN.md`, CLAUDE.md, CHANGELOG, `docs/*.md` + u každého datum první a poslední verze a počet revizí.
   - `tree.txt` (hloubka 3) a řádky kódu podle přípon.
   - `assets.json`: obrázky a videa (cesta, rozměry, velikost), zvlášť store screenshoty a ikony.
   - `milestones.json`: první commit, tagy, releasy, první commit dotýkající se vydání (fastlane, zvýšení verze buildu), nejrušnější dny.
   - `signals.json`: technologie podle tabulky `detectors.yaml` (~40 detektorů: `pubspec.yaml`, `go.mod`, `Cargo.toml`, `project.godot`, Unity `ProjectSettings/`, `Dockerfile`, `.github/workflows/`, `fastlane/`, `.claude/agents`, `.claude/skills`, `CLAUDE.md`, `*_PLAN.md`, závislosti flame / in_app_purchase / supabase, ComfyUI workflow JSON, l10n `.arb` …).
4. `global` — `timeline.csv` (den × repo), `weeks/<rok>-W<nn>.json` (commity, aktivní a nová repa, první výskyty technologií, sweepy, top předměty), `first_seen.md` (**časová osa dovedností: kdy se která technologie objevila poprvé napříč účtem**), `sweeps.json` (commity ve stejné hodině napříč ≥ 8 repy), `d4_review.md` (klientské práce a projekty na cizím konceptu ve veřejných repech ke schválení).
5. `scrub` — kontrola tajemství nad vším v `data/` (gitleaks nebo ekvivalent) a hledání názvů z `private_names.txt` v `data/` i v `book/`; nález = stop. Stejně hlídá IP adresy a ID tunelů a účtů z Cloudflare v `book/`. Spouští se znovu před každým buildem knihy.
6. `bundle` — `data/raw/<repo>/bundle.md` s rozpočtem ≤ 8 000 tokenů: metadata, signály, milníky, README (≤ 6 kB), nejvýš 3 plány (nadpisy + první 3 kB), předměty commitů po týdnech (≤ 200 řádků; při přetečení z každého týdne prvních 10, 10 největších, posledních 10), 15 souborů s největším pohybem.
7. `summary` — `data/raw/_summary.md` ≤ 150 řádků: součty, top 20 rep podle aktivity, repa bez README, anomálie.

Volitelně `sessions` (D7): z transkriptů vytáhnout jen zprávy psané uživatelem, statistiky (prompty za den, délka, nejčastější začátky) a lokálním modelem vybrat 5 nejzajímavějších promptů na projekt. Sessions projektů ze soukromých rep přeskočit.

### 6.3 Tier 0b — adaptéry účtů (0 tokenů)

`bookharvest ingest <zdroj>` čte export z `data/inbox/<zdroj>/` a zapisuje `data/events/<zdroj>.jsonl` v jednotném tvaru:

```json
{"id": "stabilní id ze zdroje", "ts": "2026-10-29T18:04:00+01:00",
 "source": "discord|telegram|tiktok|youtube|appstore|play|steam|nintendo|cloudflare|claude-code|claude-chat|claude-memory|grafana|photo|mail",
 "kind": "post|video|release|rejection|review|deploy|infra|purchase|play|alert|note|photo|metric",
 "title": "", "text": "≤ 500 znaků", "url": "", "media": "cesta nebo null",
 "project": "repo nebo null", "privacy": "public|own|third-party"}
```

- Jeden adaptér na zdroj, každý malý (parser exportu → události). Pořadí podle priority v `ACCOUNTS.md`; první Discord a Telegram (botí kanály jsou už hotový deník), potom videa, potom obchody včetně Steamu, potom Cloudflare; Nintendo nakonec (smí být ruční).
- `link`: přiřazení k projektu deterministicky přes `aliases.yaml` (název repa, název v obchodě, pracovní názvy z plánů; základ tabulky dá pole `aliases` ze souborů paměti Claude — řada projektů má víc jmen; např. repo `Kiran` a hra Kirian na Steamu, ověřit, že jde o totéž). Nepřiřazené události zkusí lokální model se seznamem `one_liner`; co nepřiřadí, zůstane `null`.
- Adaptér `claude-chat` bere z každé konverzace datum, název a první Ol1nův prompt (≤ 500 znaků); odpovědi modelu ne. Adaptér `claude-memory` čte frontmatter (název, popis, aliasy) a datované řádky.
- Události `third-party` se do textu neukládají, jen se počítají. Události, které zmiňují soukromé repo, se zahazují.
- Média do `data/media/<zdroj>/<id>/` (video, `frames/`, `transcript.txt`); mimo git.
- `global` (§6.2) potom do `weeks/*.json` přidá počty a top události podle zdroje a do `timeline.csv` sloupec zdroje. `index.md` smí narůst na ≤ 15 000 tokenů.
- Karta repa (§6.4) dostane v `bundle.md` navíc až 20 nejvýznamnějších událostí svého projektu (vydání, zamítnutí, videa, alerty).
- Klíč cache karty = `repo@HEAD` + hash událostí projektu. Když později dorazí další zdroj, přepočítají se jen dotčené karty.

### 6.4 Tier 1 — karty repozitářů a týdenní shrnutí (levný model)

Worker v `bookharvest cards --backend litellm|claude-cli`:
- `litellm`: OpenAI-kompatibilní endpoint lokálního modelu na Sparku, přes noc, 0 tokenů předplatného.
- `claude-cli`: `claude -p --model haiku --output-format json` — jedno volání = jedno repo (každé volání nese režii systémového promptu, proto ne po commitech). Ověřit, že běží pod předplatným, ne pod API klíčem.

Prompt (celý):

```
Jsi archivář. Z podkladů o jednom git repozitáři vyplň kartu přesně podle schématu.
Používej jen to, co je v podkladech. Každá událost musí mít sha a datum z commitů.
Citáty jsou doslovné commit zprávy. Motivace nevymýšlej: co z podkladů neplyne,
dej null a přidej otázku do open_questions. Výstup: pouze JSON.
```

Schéma karty `data/cards/<repo>.json`:

```json
{
  "repo": "", "one_liner": "≤ 20 slov pro dospělého", "kid_liner": "≤ 20 slov pro 9leté dítě",
  "category": "hra|appka|nástroj|infra|web|experiment|obsah",
  "status": "nápad|prototyp|hratelné|v obchodě|uspané",
  "period": {"first": "RRRR-MM-DD", "last": "RRRR-MM-DD", "active_weeks": 0},
  "stack": [],
  "beats": [{"date": "", "sha": "", "what": "", "why_interesting": ""}],
  "skills": [], "toolkit_used": [], "toolkit_born": [],
  "fails": [{"date": "", "sha": "", "what": ""}],
  "playable": {"kind": "web|store|video|none", "hint": ""},
  "snippet_candidates": [{"path": "", "why": ""}],
  "quotes": [], "related": [], "open_questions": [], "confidence": 0.0
}
```

Limity: `beats` 3–6, `fails` ≤ 3, `snippet_candidates` ≤ 3, `quotes` ≤ 3.

Validátor (deterministický): platné schéma · každé sha existuje v `commits.jsonl` a datum sedí · každý citát je doslovný podřetězec commit zprávy · limity délek. Neprošlé karty jednou zopakovat, potom eskalovat na silnější model.

Týdenní shrnutí: ke každému `weeks/*.json` dvě věty „co se ten týden dělo" → `data/weeks.md`.

Výstup pro drahý model: `data/index.md` ≤ 15 000 tokenů = jeden řádek na repo (`repo | kategorie | stav | období | one_liner | hratelné`) + `weeks.md` + `first_seen.md` + sweepy + součty. Plné karty se načítají jen pro repa vybraná do kapitoly.

### 6.5 Tier 2 — osnova a rozhovor (Opus, vyšší effort; tady se drahý model vyplatí)

Vstup: jen `data/index.md`. Výstupy:
- `editorial/OUTLINE.md`: pro každou kapitolu název, období, teze jednou větou, vlajková a doprovodná repa, odemčené skilly a nástroje, 3–5 „momentů" k sondě (`repo@sha` + otázka), co si zahrát, průšvih, nápad na misi.
- `editorial/ATLAS_GROUPS.md`: zařazení všech rep do skupin Atlasu.
- `editorial/INTERVIEW.md`: 5–8 otázek na kapitolu + 10 obecných (z `open_questions` karet a z děr v osnově). V každé kapitole jedna otázka na hry hrané v tom období a co si z nich odnesl.
- `editorial/STYLE.md` (≤ 1 strana): ich-forma, kapitola začíná scénou, poctivá čísla, žádný hype, pravidla z §4.4, hlavní text kapitoly ≤ ~3 000 slov.

Ol1n odpovídá hlasem z mobilu; přepis lokálně na Sparku → `editorial/answers/<kapitola>.md`.

### 6.6 Tier 3 — cílené sondy (subagenti na levném modelu)

Subagent `.claude/agents/moment-digger.md` s `model: haiku` (u složitých momentů `sonnet`), nástroje Read, Grep a `git show`/`git log`. Vstup: cesta k repu, sha, otázka. Výstup do `editorial/dossiers/<kapitola>/moment-N.md`: ≤ 300 slov, ukázka ≤ 25 řádků s cestou k souboru, případně před/po. Hlavní session dostane zpět jen cestu k souboru.

Součást F4 je i matice hratelnosti: u vlajkových projektů zjistit, zda jde udělat webový build (Flutter web, Godot HTML5, Unity WebGL, PICO-8, Babylon.js), a připravit ho pod `play/<slug>`.

### 6.7 Tier 4 — psaní (Opus, jedna kapitola = jedna session)

Vstup ≤ 15 000 tokenů: STYLE.md, zadání kapitoly z OUTLINE, karty zúčastněných rep, odpovědi z rozhovoru, sondy. Výstup `book/chapters/NN-slug.qmd`.

Po napsání:
1. `bookharvest factcheck` — každé tvrzení s datem, číslem nebo sha nese neviditelnou značku `<!-- fact: Repo@sha RRRR-MM-DD -->`; nástroj ověří proti `data/`.
2. Dva čtenáři na Haiku, každý ≤ 15 odrážek: „devítileté dítě" (neznámá slova a nudná místa v dětském pruhu) a „senior vývojář" (mlžení a chybějící detaily v boxech).
3. Jedno kolo oprav; nejvýš dvě.

Atlas, „Rok v číslech", proužky deníku a QR se generují deterministicky (`bookharvest atlas|stats|qr`), model je nepíše.

### 6.8 Astro appka (0 tokenů předplatného)

`bookharvest astro`:
- vstup: data momentů z `OUTLINE.md`;
- nejdřív zjistit, jak appka výklady tvoří (vlastní výpočet, nebo text z modelu). Text z modelu se generuje jednou a zmrazí;
- výstupy: `data/astro/readings.jsonl` (datum, výklad, hash, čas vzniku), `data/astro/ephemeris_check.md`, `data/astro/blind_test/` (sady 1 + 3, klíč uložený mimo dohled hodnotitelů, odpovědi, vyhodnocení);
- pořadí je závazné: zmrazit výklady → sestavit sady → hodnocení → vyhodnocení skriptem.

## 7. Fáze a brány

| Fáze | Co | Kdo | Brána pro další fázi |
|---|---|---|---|
| F0 | Potvrdit D1–D11, inventura účtů `ACCOUNTS.md` a žádosti o exporty, kostra repa `Kniha`, Quarto spike | Opus, střední effort | Ukázková kapitola se všemi bloky se vykreslí do HTML, PDF i EPUB; exporty vyžádané |
| F1a | `bookharvest` Tier 0 (GitHub) a první běh | Opus píše Go; data bez LLM | `_summary.md` existuje, `scrub` čistý, Ol1n schválil `d4_review.md` |
| F1b | Adaptéry účtů (Tier 0b) podle priority; smí běžet souběžně s F2, exporty dorazí postupně | Opus píše Go; data bez LLM | Discord a Telegram v `events/`; ostatní zdroje nejpozději před F3 |
| F2 | Karty a týdny | lokální model / Haiku | Pilot 10 rep A/B → Ol1n za 5 minut posoudí pravdivost a vybere backend → plný běh; ≥ 95 % karet projde validátorem |
| F3 | Osnova, styl, rozhovor | Opus, vyšší effort | Ol1n schválil OUTLINE; odpovědi nahrané a přepsané |
| F4 | Sondy, matice hratelnosti, výběr obrázků | subagenti Haiku/Sonnet | Úplná složka podkladů pro pilotní kapitolu, pak pro ostatní |
| F4b | Astro: zmrazené výklady, kontrola proti efemeridě, slepý test (§4.6, §6.8) | Go + Ol1n a hodnotitelé | `ephemeris_check.md` a vyhodnocení slepého testu existují před psaním C7 |
| F5 | **Pilotní kapitola** (L1 podle `editorial/OUTLINE.md`) ve všech třech formátech | Opus | Přečetlo ji jedno dítě a jeden vývojář; zkušební tisk a kontrola na čtečce; STYLE.md upraven |
| F6 | Zbylé kapitoly + generovaný Atlas | Opus, 1 kapitola na session | `factcheck` zelený u každé kapitoly |
| F7 | Webové interakce, hostování her, redirecty, QR | Sonnet/Opus | Všechny odkazy z `links.csv` fungují, QR otestované z papíru |
| F8 | Výroba: `epubcheck`, tiskový nátisk, kontrola soukromí a souhlasů, nasazení | Opus + Ol1n | Vydáno |
| F8b | Distribuce podle §5.7: ISBN, metadata a obálka pro obchody, nahrání do Apple Books, Google Play Books, Palmknih a Koba, prodej na olin.now, tiskárna | Opus + Ol1n (účty, smlouvy, ceny) | Kniha je ke koupi aspoň na olin.now, v Apple Books a Google Play Books |
| F9 | Živá kniha: měsíční přírůstkový sběr, aktualizace webu | lokální model | — |

Opus nedělá: nečte surová data v hlavní session · nepíše kapitoly před bránou F5 · nemění cizí repa napřímo (web přes PR).

## 8. Tokenový rozpočet a pravidla

Řádové odhady; skutečnost změří pilot v F2 a pilotní kapitola v F5.

| Fáze | Drahý model | Levný model |
|---|---|---|
| F0 | 1 krátká session | — |
| F1a | 1 kódovací session (~800 řádků Go) | 0 |
| F1b | 1–2 kódovací sessions (adaptéry jsou malé parsery) | 0; přiřazení k projektům a přepisy videí na Sparku |
| F2 | jen kontrola pilotu | ~116 repozitářů × (8–15 tis. vstup, ~1 tis. výstup) ≈ 1–2 mil. tokenů; na Sparku 0 |
| F3 | 1 session, vstup ≤ 15 tis. | — |
| F4 | 0 | ~50 sond × ~15 tis. ≈ pod 1 mil. |
| F5–F6 | ~14 sessions: vstup ≤ 15 tis., výstup ~8 tis., ≤ 2 revize | ~5 tis. na kapitolu (čtenáři) |
| F7 | 2–3 sessions | — |

Pravidla:
1. **Surová data nikdy do kontextu.** Žádný `git log` ani výpis velkých souborů v hlavní session; skripty píšou do souborů, session čte souhrn ≤ 150 řádků.
2. **Stav v souborech, ne v kontextu.** Každá fáze začíná novou session; po dokončení zapsat `STATUS.md` (co je hotovo, co dál, na co se čeká).
3. **Cache.** Znovu se počítají jen repa se změněným HEAD.
4. **Pilot → měření → extrapolace.** Před pilotem a po něm odečíst `/usage`, zapsat do `BUDGET.md`. Fáze, která překročí dvojnásobek odhadu, se zastaví a ohlásí.
5. **Rozvětvení jen přes levné modely.** `model: haiku` v definici subagenta; subagent vrací cestu k souboru, ne obsah.
6. **Rozložit v čase.** F2 přes noc na Sparku. Psaní nejvýš jedna kapitola denně. V týdnu, kdy je limit nad 80 %, kniha stojí.
7. **Žádné „přečti celé repo".** Sondy míří na konkrétní sha a soubor.
8. **Co jde vygenerovat šablonou, model nepíše** (Atlas, statistiky, deník, QR).

## 9. Rizika

| Riziko | Ošetření |
|---|---|
| Z knihy bude katalog 120 projektů | 8 levelů s 1–2 vlajkovými projekty, zbytek do Atlasu |
| Dvě publika se nepotkají | Pilotní kapitola testovaná na dítěti i vývojáři před psaním zbytku (brána F5) |
| Changelog bez duše | Rozhovor (Tier 2) je povinný vstup každé kapitoly |
| Vymyšlená fakta v kartách | Validátor sha a citátů, `open_questions`, `factcheck` kapitol |
| Zkušenost autora zkreslí „začít může každý" | A2 výslovně odděluje, co dala praxe a co jde bez ní |
| Nástroje za půl roku zastarají | Principy do tisku, návody jen na web |
| Soukromí, práva, cizí koncepty | D4 (soukromá repa se vůbec nesbírají), `scrub` hlídá i jejich názvy, souhlasy jmenovaných lidí, kontrola screenshotů |
| Cizí hry v knize (Nintendo, Steam) | Jen názvy a vlastní komentář; žádné obaly, loga ani screenshoty cizích her |
| Tvrzení „horoskop funguje" bez důkazu v knize pro děti i vývojáře | Jen výsledek slepého testu s kontrolou (§4.6); jinak hravý rámec |
| Zprávy jiných lidí v exportech | D11: třída `third-party` se neukládá, jen počítá; `data/inbox` a `data/media` mimo git |
| „Kompletní" = zahlcení šumem | Každý zdroj má jednu roli (§3.1); do knihy jdou jen momenty vybrané v osnově, úplná je časová osa, ne text |
| Exporty účtů přijdou pozdě nebo se změní jejich formát | Žádat v F0; adaptéry po jednom podle priority; chybějící zdroj neblokuje psaní |
| Mrtvé odkazy v tištěné knize | Redirecty přes `links.csv` |
| Rozsah se rozplizne | Uzávěrka dat D2; další rok = Ročník 2 |

## 10. Struktura repa `Kniha` (= `Book2026`, veřejné od 2026-12-11)

```
Kniha/
  KNIHA_PLAN.md  STATUS.md  BUDGET.md  ACCOUNTS.md
  harvest/                 # Go: bookharvest
    detectors.yaml  aliases.yaml
  data/
    repos.json
    raw/<repo>/…           # v .gitignore (surová data)
    private_names.txt      # v .gitignore: jen pro scrub
    inbox/<zdroj>/…        # v .gitignore: exporty účtů tak, jak přišly
    media/<zdroj>/<id>/…   # v .gitignore: videa, snímky, přepisy
    events/<zdroj>.jsonl
    astro/                 # readings.jsonl, ephemeris_check.md, blind_test/
    cards/<repo>.json
    weeks/  weeks.md  first_seen.md  sweeps.json  index.md
  editorial/
    OUTLINE.md  ATLAS_GROUPS.md  INTERVIEW.md  STYLE.md
    answers/  dossiers/<kapitola>/
  book/                    # Quarto
    _quarto.yml
    _extensions/ol1n-blocks/
    chapters/  atlas/  assets/
  play/
    links.csv
  .claude/agents/moment-digger.md
```
