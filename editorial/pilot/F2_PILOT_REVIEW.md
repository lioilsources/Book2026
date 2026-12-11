# Pilot karet F2: posouzení pravdivosti

U každého repa porovnej karty a napiš, která sedí víc a co je v ní nepravda.
Rozhoduje pravdivost, ne styl.

## Souhrn

| backend | prošlo validátorem | nevalidní | pokusů | vstup tok. | výstup tok. | čas (s, součet) |
|---|---|---|---|---|---|---|
| A: Haiku | 9 | 1 | 13 | 114667 | 42020 | 207 |
| B: Qwen3.6-35B-A3B (L40S) | 9 | 1 | 13 | 90559 | 19901 | 492 |

---

## AiStack

### A: Haiku
- **Dospělý:** Modulární AI inference stack: LLM, generování obrázků a hudby, OCR a správa GPU na SPARKu, v Go a Pythonu.
- **Dítě:** Stavebnice počítačových mozků, které umí psát, kreslit, zpívat a číst rukopisy.
- infra · v provozu · hratelné: none · jistota 0.6
- stack: Go, Python, Docker, Docker Compose, Makefile, LiteLLM, vLLM
- 2026-05-19: Počáteční implementace ai-stack (+845 −0).
- 2026-06-03: Rozdělení služeb od infrastruktury (+8 −686).
- 2026-06-14: controller-manager: přidána služba pro přepínání stacků, napojená na gateway a cloudflared (+803 −6).
- 2026-09-26: feat(spark): OOM guard — GPU kontejner umře dřív než celý SPARK (+819 −2).
- 2026-10-23: spark-broker: fronta úloh SPARKu — okno na vyžádání, jinak priorita (+3201 −0).
- ❌ 2026-09-08: Director na SPARKu s FULL CUDA grafy kazil tokeny na GB10; commit nastavil cudagraph_mode=PIECEWISE.
- ❌ 2026-08-31: Noční director s util 0.80 nechával stroj na swapu; commit snížil util na 0.75.
- ❌ 2026-06-28: Healthcheck gen-queue selhával, protože v base image chyběl wget; commit přepnul na alpine.
- vznikly nástroje: CLAUDE.md, SKILL.md (commit 062abb200e, 2026-06-25)
- otázky: Co je cílem projektu a pro koho stack vzniká? Podklady to neuvádějí. · Odkud plyne stav „v provozu“? Podklady ukazují pouze commity do 2026-12-10, nikoli nasazení. · Proč byl OOM guard zaveden? Commit 0bb4d58951 popisuje co dělá, ne motivaci. · Proč byl nim-kontext-proxy nahrazen gen-queue v Go? Podklady uvádějí jen výsledek. · Je repozitář veřejný? Commit 45721a77d9 zmiňuje „public repo“, ale nepotvrzuje to viditelnost.

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** Modular AI inference stack s podporou LLM, obrázků, OCR a audia v Dockeru.
- **Dítě:** Modular AI inference stack s podporou LLM, obrázků, OCR a audia v Dockeru.
- infra · v provozu · hratelné: store · jistota 0.9
- stack: Go, Python, Docker, Docker Compose, LiteLLM
- 2026-05-19: Initial implementation of ai-stack
- 2026-06-03: add swarm stack
- 2026-06-25: docs: CLAUDE.md + SKILL.md
- 2026-06-27: fix: oprava 5 kritických bugů ImageStudio
- 2026-08-21: UGC: verified TRELLIS img->textured-GLB
- 2026-09-07: feat(audio): služba pro generování hudby
- vznikly nástroje: spark-broker, gen-queue, cloudflared
- otázky: Proč byl použit Go pro gateway a Python pro služby? · Jaké jsou specifické požadavky na hardware pro SPARK orchestraci?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## GTT

### A: Haiku
- **Dospělý:** Městská jízda na výšku jedním palcem: skutečná města, Flutter a Babylon.js.
- **Dítě:** Hra, kde jezdíš autem po skutečném městě a hraješ minihry jedním palcem na telefonu.
- hra · hratelné · hratelné: web · jistota 0.6
- stack: Dart, Flutter, Flame, Go, TypeScript, Node.js, Babylon.js, Vite, Xcode projekt, Android, Lokalizace (.arb), Docker, Docker Compose, GitHub Actions
- 2026-11-21: První commit: citypack pipeline, 2.5D world engine, drive core a aplikace (+14876 −0).
- 2026-11-21: M0: herní čísla jen z tuning.yaml, logika bez UI, deterministický balíček.
- 2026-11-23: M2-S9 dávka A: vektory minihry, parita pro web hotová (F-047…F-053).
- 2026-12-10: Gamepad v2 a drive v8: plyn na R2, boost a ruční brzda na páčce, nové mapování.
- 2026-12-11: Shared: pět nových měst – Havana, Paris, London, Berlin, Rome (M13–M17 bod 1).
- ❌ 2026-12-06: Smoke jízdy na CI software GPU spouštěly CPU guard; opraveno vynucením Q2.
- ❌ 2026-12-10: Dogfooding ovladače na iPhonu ukázal chyby HUD a kolize s neviditelnými auty (plán 09, D1–D4).
- vznikly nástroje: metro CLI – sdílená vrstva, generování kódu a sync do klientů, citypack – stavba a publikace balíčků měst přes GitHub Releases
- otázky: Motivace projektu není v podkladech; pole why_interesting u většiny událostí je proto stručné a vychází jen z commitů. · Na co autor cílí s tituly Spolu (koop) a s rozšířením na další města – co je plánovaný konec, není zřejmé. · Jaký je aktuální stav Spolu na serveru (plán 07 zmiňuje, že nasazení čeká na pokyn Ol1na)? · Která verze je v obchodě (TestFlight 2026-12-09 zmíněn, App Store ne)?

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** Grand Theft Turbo – hra na výšku ovládaná jedním palcem: ježdění po skutečných městech (Flutter + webový klient v Babylon.js)
- **Dítě:** GTT
- hra · v provozu · hratelné: video · jistota 0.9
- stack: Flutter, Babylon.js, Go, Dart, TypeScript
- 2026-11-21: Založení repozitáře a spuštění vývoje: citypack pipeline, 2.5D world engine, drive core a aplikace.
- 2026-11-22: Implementace minihier (Kuličky, Čára, Nohejbal) a weather module (déšť, mlha, mokré silnice).
- 2026-11-23: Parita funkcí F-044 a F-026 a přidání 40 aut pro NYC s vlastními tvary pro každou třídu.
- 2026-11-29: Zavedení sdílené vrstvy pro multiplayer 'Spolu' (specs/coop.md, coop.proto).
- 2026-12-02: Úprava fyziky jízdy (drive v4) pro snadnější 180 stupňové otáčky a přidání tlačítka ruční brzdy.
- 2026-12-06: Dokončení optimalizace kvality obrazu a diagnostiky pro web (MSAA, DPR, substeps).
- vznikly nástroje: citypack, metro CLI
- otázky: Jaké jsou konkrétní technické detaily implementace 'Spolu' multiplayeru na serverové straně? · Proč je vybrán právě Babylon.js pro webový klient a jaké má výhody oproti jiným enginům v tomto kontextu? · Jak probíhá synchronizace dat mezi Flutter klientem a webovým klientem v reálném čase?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## Kaceny

### A: Haiku
- **Dospělý:** Portrétní arkádová střílečka pro iOS a Android: kačeny letí shora dolů a hráč je sestřeluje tapem během 90 sekund.
- **Dítě:** Kačny lítají shora dolů a ty na ně klepáš prstem, dokud běží devadesát vteřin.
- hra · hratelné · hratelné: store · jistota 0.6
- stack: Flutter, Flame, Dart, Android, Xcode projekt, Nákupy v aplikaci, Lokalizace (.arb), GitHub Actions, Node.js, TypeScript, Vite, Babylon.js
- 2026-10-29: První commit: hra Kačeny v1 jako portrétní střílečka ve Flutter + Flame.
- 2026-10-30: Skiny: 112 AI generovaných stylů kachen a pozadí, výběr a první animované kačeny.
- 2026-11-06: Příprava vydání do obchodů: 8 jazyků, skin packy jako nákupy v aplikaci, store listing.
- 2026-11-08: Balíček všech placených packů: jeden produkt za 4,99 USD odemkne všechny placené packy.
- 2026-11-23: Web (Babylon.js) F1: pravidla, spawner a náhodné letové dráhy v golden vektorech.
- ❌ 2026-10-30: Oprava černé obrazovky na konci kola a při pauze.
- ❌ 2026-11-22: CI pro iOS přepnuto na xcode-27 runner (iOS 27 SDK, ITMS-90725).
- vznikly nástroje: CLAUDE.md (přidán 2026-11-17), Prompts/00-KACENY_PLAN.md (handoff plán)
- otázky: Je hra už v obchodech? Podklady mají přípravu vydání a verze 1.0.2, ale žádný potvrzený odkaz na obchod. · Proč vznikla hra a proč je v repu webová verze v Babylon.js? Motivace v podkladech chybí. · Zůstanou leaderboard ID z README jako placeholdery (kaceny.alltime), nebo už byla nastavena v App Store Connect a Play Console? · Co znamená 'F0 audit and spike' a 'F1' ve webové větvi? Podklady obsahují jen názvy commitů. · Jaký je plán pro reálnou grafiku a zvuky (assets/SPRITES.md, SfxCatalog)? README je uvádí jako otevřené.

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** Mobilní arcade střílečka na kačeny (Flutter/Flame) s AI generovanou grafikou, IAP a plánovanou web verzí (Babylon.js).
- **Dítě:** Kaceny
- hra · v provozu · hratelné: video · jistota 0.9
- stack: Flutter, Flame, Dart, Babylon.js, Node.js, TypeScript
- 2026-10-29: Vytvoření projektu Kačeny (Flutter + Flame, portrait shooter)
- 2026-10-30: Implementace systému skinů: 112 AI-generovaných kachen, picker a animace
- 2026-11-06: Příprava na vydání: lokalizace do 8 jazyků a nastavení IAP (in-app purchases)
- 2026-11-07: Nastavení distribuční pipeline (align-project.sh) a CI úprav
- 2026-11-23: Web verze: Audit a spike s Babylon.js
- vznikly nástroje: tool/asc_store.py, tool/play_store.py
- otázky: Proč byl zvolen Babylon.js pro web verzi místo Flutter Web nebo jiného engine? · Jaké jsou konkrétní technické překážky při portování Flame logiky do Babylon.js? · Byly AI generované assety (Wan 2.2) licenčně ověřeny pro komerční použití?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## Kiran

### A: Haiku
- **Dospělý:** Vertikální 2D vesmírná střílečka s roguelike smyčkou, portovaná z VBA hry TyrianVB do Flutteru.
- **Dítě:** Vesmírná střílečka: když zemřeš, začneš od začátku, ale s penězi a zbraněmi, které jsi nasbíral.
- hra · v obchodě · hratelné: store · jistota 0.7
- stack: Dart, Flutter, Flame, GLSL, Go, Python, GitHub Actions, fastlane, Xcode, Android, CMake
- 2026-03-02: Počáteční commit s původními soubory TyrianVB (VBA).
- 2026-03-03: Port TyrianVB do Flutter/Flame pro Android a iOS.
- 2026-03-16: Systém skinů: pipeline, 12 skinů a výběr skinu v UI.
- 2026-04-10: GitHub Actions workflow pro vydávání na všechny platformy.
- 2026-08-05: Nákupy v aplikaci po skinech.
- ❌ 2026-03-18: Commit 'shaders fixes but performance sucks' — opravy shaderů s problémy výkonu.
- ❌ 2026-06-01: Revert neúspěšných pokusů o podepisování iOS (ASC API, manuální code sign style).
- ❌ 2026-06-14: Oprava iOS buildu: odstraněn flag --simulator, protože na macos-15 není runtime.
- vznikly nástroje: pipeline/SKILL.md (2026-06-25)
- otázky: Proč byl TyrianVB portován do Flutteru? Commit zprávy motivaci neuvádějí. · Kolik týdnů bylo aktivních? Podklady obsahují jen vybrané týdny (např. W23 vybráno 25 z 34 commitů), proto je active_weeks null. · Status: README uvádí iOS v App Store a Android v uzavřeném testování. Má se status brát jako 'v obchodě'? · Název projektu: README nadpis je 'Kirian', repozitář a většina commitů 'Kiran'. Je to záměr? · Co je zdrojem odkazu na 'MirrorBooth' a 'PoetryStream' v commitech a jsou to související projekty?

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** Cross-platform 2D vertical-scrolling space shooter s roguelike smyčkou, portovaný z TyrianVB, využívající Flutter, Flame a AI pipeline pro generování assetů.
- **Dítě:** Kiran
- hra · v provozu · hratelné: video · jistota 0.9
- stack: Flutter, Flame, Go, GLSL, GitHub Actions
- 2026-03-02: Initial commit - original TyrianVB files
- 2026-03-03: Port TyrianVB to Flutter/Flame for Android/iOS
- 2026-03-16: feat: skin system — pipeline, 12 skins, selector UI
- 2026-03-21: init desktop landscape mode
- 2026-04-01: Add project documentation: README, CHANGELOG, GALLERY, CLAUDE, SKINS
- 2026-04-10: ci: add GitHub Actions release workflow for all platforms
- vznikly nástroje: 2026-03-03, 2026-03-16, 2026-04-10
- otázky: Proč je v popisu uvedeno '—' a chybí podrobnější popis? · Jaký je přesný význam '0 cizích' commitů v kontextu 389 commitů s Co-Authored-By?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## Ol1nLLM

### A: Haiku
- **Dospělý:** Flutter appka pro chat s LLM a generování obrázků přes ComfyUI, distribuovaná na pozvání.
- **Dítě:** Telefonní aplikace, kde si povídáš s počítačovým mozkem a necháš si od něj nakreslit obrázky.
- appka · v provozu · hratelné: none · jistota 0.6
- stack: Flutter, Dart, Go, Python, Node.js, SvelteKit, Vite, Docker, Docker Compose, GitHub Actions, Makefile, Xcode, Android, CMake
- 2026-04-07: Počáteční commit: Flutter chat appka pro llm-lab (Ol1nLLM).
- 2026-04-13: Přidány GitHub Actions workflowy pro release buildy na iOS, macOS, Windows a Linux.
- 2026-05-05: Přidány statické persona system prompty (CZ) a následně napojeny do chat flow.
- 2026-06-03: Přidán ComfyUI backend do Image Studio (přepínatelný, asynchronní, s WS progressem).
- 2026-08-16: Image Studio: 3D model z obrázku s 360° viewerem (Trellis2).
- 2026-08-26: Lab: webová appka pro dávkové experimenty v Go, Python harness končí.
- ❌ 2026-07-02: Oprava iOS buildu: pbxproj hlášen jako poškozený, řešeno dvěma sed úpravami UUID.
- ❌ 2026-08-16: Oprava: 3D job byl během běhu falešně hlášen jako ztracený.
- ❌ 2026-08-22: Oprava: druhý job umlčel progress prvního kvůli sdílenému WS clientId.
- vznikly nástroje: tools/lab (Go webová appka pro dávkové experimenty, 2026-08-26, 06c77d9d5c), scripts/style_matrix (srovnání stylů přes modely, 2026-08-25, f09dfdd2fd)
- otázky: Motivace projektu není v podkladech; proč vznikl a komu je určen, zůstává null. · Status 'v provozu' je odvozen z releasů a TestFlight distribuce; potvrdit, zda je appka skutečně používána. · active_weeks=18 odpovídá jen týdnům uvedeným v podkladech (výpis je zkrácen o 213 řádků); úplný počet není známý. · Kdo jsou příjemci TestFlight a Firebase pozvánek a jak dlouho bude distribuce na pozvání trvat? · Co přesně znamená 'Co-Authored-By: Claude' u 332 commitů: míra asistence a rozsah zásahu člověka zůstávají nejasné. · Plán Style Map (STYLEMAP_PLAN.md) je v podkladech jen jako dokument; není jasné, zda byl implementován.

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** Flutter chatová aplikace s podporou více backendů (Ollama, NIM, ComfyUI) a Image Studio pro generování obrázků.
- **Dítě:** Ol1nLLM
- infra · v provozu · hratelné: store · jistota 0.9
- stack: Flutter, Dart, Go, Python, Docker, GitHub Actions, ComfyUI, Cloudflare Access
- 2026-04-07: Vytvoření projektu Ol1nLLM jako nové Flutter aplikace pro chat s LLM.
- 2026-04-07: Oprava Android odpovědí, timeoutů, chybového UI a CI buildu.
- 2026-04-07: Oprava workflow pro Android build v CI.
- 2026-04-08: Oprava černé obrazovky na Androidu a přidání manuálního spouštění release workflow.
- 2026-04-08: Oprava viditelnosti kurzoru AI na AMOLED displejích Androidu.
- 2026-04-08: Robustnější zpracování chyb a použití Cronet HTTP pro Android 16.
- vznikly nástroje: 2026-04-07, 2026-06-03, 2026-08-26, 2026-11-27
- otázky: Proč je popis v metadatech prázdný (—)? · Kdo je autor commitu e02c2daea3 (Initial Flutter chat app...)? · Jaký je přesný význam 'v okně knihy 433 vlastních' v kontextu celkového počtu commitů?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## StoreMetrics

### A: Haiku
- **Dospělý:** Denní sběr metrik App Store a Google Play do Postgresu na domácím serveru.
- **Dítě:** Každý den si program tiše zapíše, kolik lidí si stáhlo naše appky.
- infra · v provozu · hratelné: none · jistota 0.7
- stack: Go, Postgres, Docker Compose, Caddy, Makefile, systemd
- 2026-11-14: První commit: daily App Store + Google Play metrics collector (19 souborů).
- 2026-11-15: Měření: příjemce událostí (protokol v1), klíče, uchování a report (#1), 35 souborů.
- 2026-11-15: deploy: set the tunnel origin via TUNNEL_URL (#3).
- 2026-11-19: Prodeje Google Play a metriky webů z Cloudflare (#5), 9 souborů.
- ❌ 2026-11-15: deploy: raise caddy memory limit to 48 MB (#4) — limit paměti pro Caddy musel být zvýšen.
- otázky: Proč byl limit paměti pro Caddy zvýšen na 48 MB (kde nastal problém)? Podklady neuvádějí motivaci. · Jaký je účel anonymní telemetrie z appek nad rámec popisu v README? Motivace není v podkladech. · Jaký je cíl projektu pro dashboard (kdo a k čemu CSV export používá)? Není uvedeno. · Proč byla appka lexify (a další appky v apps.yaml) zahrnuta do sběru? Podklady neobsahují záměr. · Stav appek v obchodě: README uvádí, že některé appky ještě nejsou vydané, ale nepřiřazuje je ke konkrétním názvům.

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** Denní collector metrik z App Store, Google Play a Cloudflare pro domácí server s podporou anonymní telemetrie.
- **Dítě:** store-metrics
- nástroj · v provozu · hratelné: none · jistota 0.9
- stack: Go, Postgres, Docker, Caddy, Cloudflare
- 2026-11-14: store-metrics: daily App Store + Google Play metrics collector
- 2026-11-15: Měření: příjemce událostí (protokol v1), klíče, uchování a report
- 2026-11-15: deploy: set the tunnel origin via TUNNEL_URL
- 2026-11-15: deploy: raise caddy memory limit to 48 MB
- 2026-11-19: Prodeje Google Play a metriky webů z Cloudflare
- vznikly nástroje: 2026-11-14
- otázky: Proč je v metadata uvedeno 'poslední push: 2026-12-10', ale poslední commit je z 2026-11-19? · Jaké konkrétní změny v souborech obsahují 'statistiky +/-', které nejsou k dispozici?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## doodlebugs-revival

### A: Haiku
- **Dospělý:** Multiplayer 2D arkáda s biplány z první světové války: LAN, couch co-op i mobily.
- **Dítě:** Létáš s historickými letadly a sestřeluješ kamarády. Jeden zásah stačí!
- hra · hratelné · hratelné: none · jistota 0.7
- stack: C#, Unity 6000.3.13f1, Netcode for GameObjects 2.11.0, Unity Input System 1.19.0, ParrelSync, GitHub Actions, fastlane, Firebase App Distribution, Android, iOS
- 2023-08-27: host-client režim: síťový pohyb letadel
- 2025-12-26: [CLAUDE] Make game playable on local desktops for 2 players (#1)
- 2025-12-30: iOS build succeeded under XCode 26 and Unity 6
- 2026-01-04: v0.2.0-alpha
- 2026-06-24: Add native P2P local coop fallback for mobile data (iOS/Android)
- ❌ 2026-01-05: commit 'outline shader looks bad' (+5117 −5)
- ❌ 2026-07-10: oprava Multipeer session handshaku na iOS a přidání opakovaných pokusů o připojení klienta
- ❌ 2026-07-28: oprava nečitelného Android workflow a vysvětlení selhání importu p12; následovalo dalších několik CI oprav podpisu
- vznikly nástroje: CLAUDE.md (2025-12-09), GitHub Actions release workflow (2026-04-10, 7256962b58)
- otázky: Motivace projektu není v podkladech; why_interesting je odvozen jen z commitů. · Je hra publikovaná v obchodě? Commit eee437f835 připravuje App Store podklady, ale vydání není doloženo; status proto zůstává 'hratelné'. · active_weeks = 26 počítá jen týdny viditelné v podkladech (text je zkrácen), skutečná hodnota může být vyšší. · Co je 'Happy Coder' v commitu a9ec545eeb? Je to nástroj, nebo jen autor/popis? · Které nástroje používal autor mimo Claude (gpt-5 jen zmíněn v commitu 1dcb3a37fc)? · Metadata uvádí poslední push 2026-12-10, poslední vlastní commit je 2026-12-06; použit commit.

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** 2D multiplayerová letecká bitva z WWI s lokálním a WiFi hráním
- **Dítě:** 2D multiplayerová arkádová letecká bitva z první světové války s lokálním i síťovým hráním
- hra · v provozu · hratelné: video · jistota 0.9
- stack: Unity 6000.3.13f1, Unity Netcode for GameObjects, Unity Input System, ParrelSync, Fastlane, GitHub Actions
- 2023-07-15: Aktualizace na Unity 2022.3.4.f1
- 2023-08-27: Aktualizace TextMesh Pro
- 2023-08-27: Host-client mode network movement
- 2025-12-09: WIP fix shooting networking by gpt-5
- 2025-12-26: [CLAUDE] Make game playable on local desktops for 2 players (#1)
- 2025-12-30: iOs build succeeded under XCode 26 and Unity 6
- vznikly nástroje: Unity: 2020-11-02, Android: 2025-12-30, GitHub Actions: 2026-04-10, fastlane: 2026-07-27
- otázky: Proč je v metadata uvedeno 'poslední push: 2026-12-10', ale nejnovější commit je z 2026-09-04? · Kdo je 'Happy Coder' zmíněný v commitu a6b1dc7711? · Jaký byl přesný důvod pro nahrazení fotografií reálných značek v mapách?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## ol1n_store_kit

### A: Haiku
- **Dospělý:** Sdílená knihovna pomocných funkcí pro obchody Ol1n Flutter aplikací.
- **Dítě:** Sada hotových kousků, které si appky Ol1n půjčují, když chtějí lidi poprosit o hodnocení.
- nástroj · prototyp · hratelné: none · jistota 0.6
- stack: Flutter, Dart
- 2026-11-17: ol1n_store_kit 0.1.0: review prompt, store links, upsell card, install attribution (+240 −0)
- vznikly nástroje: ol1n_store_kit
- otázky: Podklady obsahují jen 1 commit, takže schéma žádá 3–6 beats, ale nelze je doplnit bez vymyšlení; je k dispozici víc historie? · Jaký je skutečný stav: je knihovna už použitá v nějaké publikované appce, nebo je zatím jen prototyp? · Jaká je motivace založit knihovnu a proč právě těchto pět modulů? Podklady ji neuvádějí, proto why není vyplněné. · Které Ol1n Flutter aplikace knihovnu používají? · Commit nese Co-Authored-By Claude; má být v kartě uvedeno, co přesně Claude na tom dělal? · Patří do skills a toolkit_used nějaké konkrétní dovednosti nebo nástroje? Podklady je nerozebírají. · Co znamená tag v0.1.0 z hlediska vydání: byl balík publikován nebo je jen lokální?

### B: Qwen3.6-35B-A3B (L40S)
⚠️ neprošla validátorem: výstup není platný JSON podle schématu: unexpected end of JSON input

- **Dospělý:** 
- **Dítě:** 
-  ·  · hratelné:  · jistota 0.0

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## pico8-hollow-vibe

### A: Haiku
⚠️ neprošla validátorem: one_liner: 1–20 slov (má 22)

- **Dospělý:** Plošinovka v PICO-8 (Lua) inspirovaná Hollow Knight/Dead Cells, vznikající živě v 2h vibe-coding sessions s dětmi; hra se nasazuje na retro handheldy.
- **Dítě:** Hra o skákání a bojování, kterou jsme s dětmi dělali na dvě hodiny a hrajeme ji na retro handheldech.
- hra · hratelné · hratelné: none · jistota 0.7
- stack: Lua, PICO-8, Shell, Markdown
- 2026-08-14: Initial scaffold: vibe-coding session plan, handheld sync pipeline
- 2026-08-14: docs: add Session 2 plan (bosses, weapons, music) + backlog
- 2026-11-17: chore(conventions): add settings, gitignore block, CLAUDE.md, placeholder handheld IPs
- 2026-11-17: Merge pull request #1 from lioilsources/chore/conventions
- vznikly nástroje: scripts/push_to_carts.sh, .claude/settings.json
- otázky: Kdo je autor PR větve lioilsources/chore/conventions a je to uživatel repozitáře? · Který commit nese Co-Authored-By Claude (1 z 4)? · Je hra aktuálně hratelná, nebo zůstala u prototypu po Session 2? · Proč byla konvenční větev sloučena přes pull request? · Byl plán Session 2 (bosses, weapons, music) realizován v commitech?

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** Plošinovka pro PICO-8 vznikající v reálném čase během interaktivních session s dětmi a AI asistentem.
- **Dítě:** Vibe-coding PICO-8 plošinovka inspirovaná Hollow Knight/Dead Cells — postavená s dětmi na 2h session
- hra · v provozu · hratelné: video · jistota 0.9
- stack: lua, pico-8
- 2026-08-14: Initial scaffold: vibe-coding session plan, handheld sync pipeline
- 2026-08-14: docs: add Session 2 plan (bosses, weapons, music) + backlog
- 2026-11-17: chore(conventions): add settings, gitignore block, CLAUDE.md, placeholder handheld IPs
- 2026-11-17: Merge pull request #1 from lioilsources/chore/conventions
- vznikly nástroje: pico-8, claude-code
- otázky: Proč mezi commity není vidět samotný vývoj herní logiky (ninja.p8), pouze dokumentace a skripty? · Kdo je 'lioilsources' a jaký byl kontext merge requestu #1? · Jak probíhá konkrétní 'vibe-coding' interakce mezi dospělým, dětmi a Claude Code?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)

---

## video-stack

### A: Haiku
- **Dospělý:** ComfyUI video stack na DGX Spark: Wan 2.2, LTX-2.3, workflow knihovna a benchmarky.
- **Dítě:** Z jedné fotky vyrobím krátké animované video, které se hýbe a vypráví příběh.
- nástroj · v provozu · hratelné: video · jistota 0.7
- stack: Python, ComfyUI, Wan 2.2, LTX-2.3, MMAudio, RIFE, FLUX dev, PuLID, InsightFace, ffmpeg, Piper TTS, vLLM (Qwen3-4B-AWQ), bash, systemd, cloudflared
- 2026-07-31: První commit: audit prostředí (read-only), začátek fází projektu.
- 2026-08-04: Přidán validate.py, který ověřuje workflow proti běžícímu ComfyUI, a opraven, co nalezl.
- 2026-08-27: 15s klip z jednoho obrázku řetězením I2V segmentů (beaty, handoff posledního snímku).
- 2026-08-31: Verdikt k LTX-2.3: 6× rychlejší a se zvukem, ale identitu postavy neudrží; nasazen vedle Wan.
- 2026-09-22: Minutové anime příběhy ze záběrů a katalog deseti příběhů.
- ❌ 2026-08-31: Přepis sekce oživení smazal drop_page_cache; vyvolal NameError v submit, který by shodil i serve.py.
- ❌ 2026-09-23: Pole motion u záběru bylo bráno jako síla LoRA; rozbíjelo každý render.
- ❌ 2026-09-24: Vypravěčka vracela šum, protože --sentence-silence místo druhé věty dával špatný výsledek.
- vznikly nástroje: validate.py, api2ui.py, bin/spark-video, chain.py, CLAUDE.md
- otázky: Jaký byl záměr projektu (pro koho a k čemu) — podklady to neuvádějí? · Byla dokončena etapa E0 (měření anime na GPU) z plánu ANIME_STORY_PLAN.md? Ve stavu z 22. 9. stojí jako neproběhlá. · Jak dopadla identita postavy u příběhů po commitech z října a listopadu? Podklady obsahují jen commit z 12. 10. a 17. 11. · Proč byla mezi 27. 8. a 31. 8. vysoká aktivita (46 commitů 29. 8.) — šlo o jednu práci, nebo o více témat?

### B: Qwen3.6-35B-A3B (L40S)
- **Dospělý:** ComfyUI video stack na DGX Spark — Wan 2.2, workflow knihovna, benchmarky
- **Dítě:** video-stack
- infra · v provozu · hratelné: video · jistota 0.9
- stack: python, comfyui, wan-2.2, ltx-2.3, dgx-spark
- 2026-07-31: Phase 0: environment audit (read-only)
- 2026-07-31: Phase 1: SageAttention 2.2.0, launch flags, Wan nodes
- 2026-08-01: Phase 2: Wan 2.2 models (Tier A+B), TI2V-5B baseline 164 s @ 480p/33f
- 2026-08-01: Phase 3: workflow library + 12-run benchmark matrix (0 failures)
- 2026-08-01: Store workflows as bare API node maps, wrap at POST time
- 2026-08-01: Tier D: fun_control verified (v2v driving video works), camera+vace workflows staged
- vznikly nástroje: validate.py, api2ui.py, bin/spark-video, serve.py
- otázky: Proč byl zvolen formát API node maps místo UI formátu jako primární storage? · Jaké byly konkrétní výsledky benchmarku z Phase 3?

**Verdikt:** _____ (sedí víc A / B / obě / ani jedna; co je nepravda)
