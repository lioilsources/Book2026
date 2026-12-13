# Osnova — Rok ohnivého koně

F3, **schváleno Ol1nem 2026-12-12.** Opraveno podle sond: 26. 12. se hrálo na dvou počítačích po síti, jedna klávesnice přišla 10. 1. Podtitul: *Nekonečný vibe* (Ol1n 2026-12-13, podle obálky).

**Teze knihy:** Za rok se z jednoho člověka s jednou hrou stala dílna, která vydává appky. Nezměnilo se, kolik toho umí napsat, ale co musí rozhodnout sám.

**Oblouk:** Začíná hrou Doodlebugs pro dva hráče na dvou počítačích (26. 12. 2025). Končí tím, že tatáž hra vyjde na App Store (3. 12. 2026). Spark není dárek pod stromečkem: přichází až 5. dubna, ve třetím levelu, když už je jasné, na co je potřeba.

Čísla jsou z `data/` (vlastní commity, stav 2026-12-11). Před F8 se přepočítají. „Ověřit“ znamená, že to data neříkají a čeká se na rozhovor nebo sondu. Hratelnost v prohlížeči potvrdí až F4.

## Část A — Start

- **A1 Co je vibe coding.** Scéna: 26. prosince, hra pro dva na dvou počítačích. Teprve potom vysvětlení.
- **A2 Co umět, než začneš.** Dvě verze, pro dítě a pro vývojáře. Co dala praxe a co jde bez ní.

## Část B — Cesta

| Level | Období | Commitů | Nových rep | Vlajkové |
|---|---|---|---|---|
| L1 Čtyři na jedné klávesnici | 2025-12-24 → 2026-02-16 | 116 | 6 | doodlebugs-revival, DuolingoCards |
| L2 Starý kód, nový kůň | 2026-02-17 → 04-04 | 86 | 8 | Kiran |
| L3 Krabice z 5. dubna | 2026-04-05 → 05-31 | 191 | 15 | Ol1nLLM, AiStack |
| L4 Továrna na obrázky | 2026-06-01 → 07-26 | 545 | 10 | Kiran (skiny), DuolingoCards |
| L5 Boss jménem obchod | 2026-07-27 → 09-06 | 847 | 9 | MirrorBooth, Kiran |
| L6 Kdo hlídá stroj | 2026-09-07 → 10-24 | 1 357 | 22 | storyteller, AiStack (broker) |
| L7 První verze za den | 2026-10-25 → 11-20 | 1 700 | 28 | Chess4Princesses, Kaceny |
| L8 Město a návrat domů | 2026-11-21 → 12-24 | 2 989 | 17 | GTT, doodlebugs-revival |

### L1 Čtyři na jedné klávesnici
- **Teze:** Nejdřív hra, kterou chce někdo hrát hned; technika se učí cestou. Prolog: ještě rok Hada.
- **Doprovod:** OrbitronTactics, HandWrittenStickers, katastr-p6.
- **Odemčeno:** zadat úkol agentovi a výsledek hned spustit · CLAUDE.md.
- **Momenty:**
  - `doodlebugs-revival@4b3728092d` (2025-12-26) Co přesně agent dostal za úkol a co odevzdal?
  - `doodlebugs-revival@2c8ea9df8e` (2026-01-01) Jak se rychlost motoru sladila s technem?
  - `doodlebugs-revival@947e8d0d57` (2026-01-10) Jak se čtyři hráči vešli na jednu klávesnici?
  - `DuolingoCards@b6feb049a0` (2026-01-25) Jak vypadal první generátor karet s překlady a obrázky?
  - `HandWrittenStickers@fb8d6d5124` (2026-02-08) Jak se ručně psané písmo dostalo do appky?
- **Zahraj si:** Doodlebugs. **Průšvih:** hráči a mraky, které jsou na druhém zařízení vidět jinak (`doodlebugs-revival@737ecbe7aa`).
- **Mise ★:** Napiš zadání své hry jednou větou.

### L2 Starý kód, nový kůň
- **Teze:** Agent umí vzít hru ze starých nástrojů a přeložit ji do dneška. Poznat, že se hraje špatně, musí člověk. 17. února začíná rok Ohnivého koně.
- **Doprovod:** DoggioWars, SwypeKids, PoetryStream.
- **Odemčeno:** přenos starého kódu do nového jazyka · Flutter a Flame.
- **Momenty:**
  - `Kiran@d52b81a42f` (2026-03-03) Co zvládl první port z VB6 a co v něm chybělo?
  - `Kiran@1eefcda98d` (2026-03-29) Proč se velikosti lodí vracely k původním poměrům?
  - `doodlebugs-revival@db67eb474c` (2026-03-13) Jak se z pozadí stal rozbitný svět?
  - `SwypeKids@f7664c9f35` (2026-03-15) Co znamená „skutečný swype“?
- **Zahraj si:** SwypeKids nebo Kirian (ověřit web). **Průšvih:** pád s gamepadem (`Kiran@12b28744e0`).
- **Mise ★★:** Najdi starou hru a popiš tři věci, které ji dělají zábavnou.

### L3 Krabice z 5. dubna
- **Teze:** Vlastní stroj nedá chytřejší odpovědi, dá svobodu zkoušet. A taky práci správce.
- **Motiv z L2:** první skiny stály 25 $ (xAI) a zvuky 6 $ měsíčně (ElevenLabs); Ol1n chtěl přes 100 skinů a neplatit. Jestli to byl důvod koupě, zeptat se.
- **Opora v datech:** 5. 4. koupě (Ol1n), 7. 4. vzniká Ol1nLLM. Dny kolem koupě dokládá i chat; použít jen se souhlasem Ol1na.
- **Doprovod:** MirrorBooth, PoetryStream, BiPolarMonitor, ComfyUI-Custom-SPARK.
- **Odemčeno:** pustit model doma · LiteLLM, NIM, Cloudflare Tunnel · první plán v Markdownu (7. 5.).
- **Momenty:**
  - `Ol1nLLM@e02c2daea3` (2026-04-07) Co uměla první verze vlastního chatu?
  - `ComfyUI-Custom-SPARK@525f265a62` (2026-04-19) Co se muselo opravit, aby 3D model běžel na Sparku?
  - `MirrorBooth@d0458bbe56` (2026-04-28) Jak si agenti psali filtry sami?
  - `AiStack@1fb4bb3aa9` (2026-05-19) Z čeho se skládal první vlastní stack?
- **Zahraj si:** MirrorBooth (video). **Průšvih:** PoetryStream padá hned po startu (`PoetryStream@23ca60cf9a`).
- **Mise ★★:** Polož stejnou otázku dvěma modelům a porovnej odpovědi.

### L4 Továrna na obrázky
- **Teze:** Jeden obrázek je hračka. Sto stejně dobrých obrázků je výroba: zadání, kontrola, opakování.
- **Doprovod:** Ol1nLLM (Image Studio), FineTuneGallery, genealogy-matriky, ol1n.now, Distribution.
- **Odemčeno:** výroba grafiky v sérii · ComfyUI, Flux, LoRA · vlastní obchůdek olin.now.
- **Momenty:**
  - `Kiran@31a42bcbe8` (2026-06-03) Co se změnilo přechodem z Groku na vlastní Flux?
  - `Kiran@f9d424309b` (2026-06-14) Jak funguje smyčka na ladění zadání?
  - `ol1n.now@b6812cc91d` (2026-06-29) Jak vypadal obchůdek první den?
  - `doodlebugs-revival@3b1b72365b` (2026-07-06) Proč si dvě zařízení myslela, že jsou šéf?
- **Zahraj si:** galerie skinů Kirianu před a po. **Průšvih:** „flux skins needs polish“ (`Kiran@68f7d956c6`).
- **Mise ★:** Popiš postavu tak, aby ji kamarád nakreslil bez otázek.

### L5 Boss jménem obchod
- **Teze:** Hotová appka je půlka práce. Druhá půlka je přesvědčit cizí lidi, že je hotová.
- **Opora v datech:** 30. 7. Apple schválil MirrorBooth, 15. 8. Kirian, 20. 8. oprava po zamítnutí Kirianu (pořadí ověřit).
- **Doprovod:** video-stack, UGCFactory, pico8-hollow-vibe, DoggioWars.
- **Odemčeno:** vydat appku do obchodu · fastlane, TestFlight · video z vlastního stroje.
- **Momenty:**
  - `PoetryStream@e8c4be39a9` (2026-05-28) Co chtělo pravidlo 3.1.1? (návrat do L3)
  - `Kiran@2c69f5518d` (2026-08-20) Co přesně App Review vadilo a co se změnilo?
  - `video-stack@24dd6e5317` (2026-08-01) Co ukázalo 12 měření videa?
  - `pico8-hollow-vibe@0463dc49dc` (2026-08-14) Jak se plánuje vibe coding s dětmi?
- **Zahraj si:** pico8-hollow-vibe. **Průšvih:** zamítnutí Kirianu.
- **Mise ★★:** Napiš popis své hry do obchodu, nejvýš 30 slov.

### L6 Kdo hlídá stroj
- **Teze:** Když pracuje víc agentů najednou, úzké místo už není kód, ale pořadí a dohled.
- **Doprovod:** SwypeKids, WorldLibraryProject, PromoClown, Ol1nDevBot.
- **Odemčeno:** fronta a pravidla místo hlídání · spark-broker, boti na Discordu a Telegramu, schvalování člověkem.
- **Momenty:**
  - `AiStack@0bb4d58951` (2026-09-26) Proč musí jeden program umřít dřív než celý stroj?
  - `AiStack@ceb83634de` (2026-10-23) Jak fronta rozhoduje, kdo je na řadě?
  - `storyteller@2837657f56` (2026-09-25) Jak se z pohádek stal glóbus?
  - `PromoClown@3a8ea1b47e` (2026-09-11) Co smí robot zveřejnit sám a co ne?
- **Zahraj si:** glóbus pohádek (video). **Průšvih:** ve výběru pohádek byly texty, které pohádky nejsou (18 výměn, 11. 10.).
- **Mise ★★★:** Vymysli tři pravidla pro robota, který ti pomáhá s úkoly.

### L7 První verze za den
- **Teze:** Rychlost přišla z opakování: stejná pipeline, stejné knihovny, jiný nápad. Tady je potřeba se ptát, jestli je víc appek lepší.
- **Doprovod:** Webtoon, Kiran (Steam), Papanek, CeskyDabing, agenttune, Pass, Astro.
- **Odemčeno:** pracovní postup jako výrobek · sdílené konvence, skilly, L40S · stroj se učí z vlastních sessions.
- **Momenty:**
  - `Chess4Princesses@f5b3a91b3a` (2026-10-25) Co bylo v plánu, že se první den stihlo tolik?
  - `Kaceny@ff27f863aa` (2026-10-30) Jak vzniklo 112 skinů za jeden den?
  - `Kiran@68ccda885c` (2026-11-12) Co chybělo do vydání na Steamu?
  - `agenttune@bb7fcb9d7e` (2026-11-16) Jak se z rozhovorů s agentem stala učebnice pro jiného?
- **Zahraj si:** Kačeny nebo Princess Chess. **Průšvih:** výchozí ikony a texty, které se opravovaly hromadně v řadě rep.
- **Mise ★★:** Vyber ze svých nápadů jeden a dva škrtni. Napiš proč.

### L8 Město a návrat domů
- **Teze:** Za tři týdny město s vlastními pravidly, které by jeden člověk nenapsal. A zároveň malá hra z Vánoc konečně v obchodě.
- **Doprovod:** Naproti, BabylonWars, Alchymio, Commander, OrbitronTactics, Book2026.
- **Odemčeno:** dva klienti podle jedné specifikace · testovací vektory, paritní matice, roj agentů.
- **Momenty:**
  - `GTT@5561725261` (2026-11-21) Proč dva klienti najednou?
  - `GTT@2d8770e189` (2026-11-22) Jak se pozná, že se obě verze chovají stejně?
  - `BabylonWars@c874c56c35` (2026-11-20) Co dokázal první den v prohlížeči?
  - `Naproti@7860e82d87` (2026-11-30) Jak plán popsal hru pro dva u jednoho stolu?
- **Zahraj si:** GTT a BabylonWars v prohlížeči. **Průšvih:** ověřit v rozhovoru.
- **Závěr:** 3. 12. Doodlebugs na App Store; dva hráči na začátku, dva hráči u stolu (Naproti) na konci.
- **Mise ★★★:** Vrať se ke své větě z L1 a napiš k ní plán na jednu stránku.

## Část C — Dílna

- **C1 Co se musíš rychle doučit:** plán před kódem, kontext, ověřování spuštěním, vydávání, kdy se vyplatí lokální model.
- **C2 Toolkit koupený:** stroje, předplatné, účty, ceny podle D5.
- **C3 Toolkit postavený:** z jaké bolesti vznikl AiStack, Distribution, PromoClown, ol1n_platform_kit, ol1n_store_kit, Ol1nTelemetry.
- **C4 Jak se mluví s agentem:** jeden skutečný plán s poznámkami, vývoj CLAUDE.md, prompty, které fungovaly a nefungovaly.
- **C5 Co se nepovedlo:** uspané projekty a slepé uličky.
- **C6 Rok v číslech:** generuje `bookharvest`.
- **C7 Funguje to?** Slepý test Astro appky (F4b musí proběhnout před psaním).

## Část D — Atlas a přílohy

Atlas podle `ATLAS_GROUPS.md`, generovaný. Přílohy: slovníček, stránka pro rodiče, jak vznikla tahle kniha, Pravěk.

## Co se změnilo proti plánu

- Spark se stěhuje z L1 do L3. L1 stojí jen na Claude Code a hře pro dva.
- „Na vlastní noze“ (04/2026) je jen možná vedlejší linka L3 podle rozhovoru (D5).
- GTT a Naproti tvoří samostatný level L8: v GTT je 1 888 commitů za tři týdny.
- „Stroj, který se učí ode mě“ je část L7, ne závěr. Knihu uzavírá Doodlebugs.
- Zprávy botů z Discordu nebudou (rozhodnutí 2026-12-12). Telegram se doplní později.
