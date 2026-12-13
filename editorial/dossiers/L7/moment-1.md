# L7 · Moment 1: první den Chess4Princesses

**Co se stalo.** Commit `f5b3a91b3a` z 2026-10-25 je celé první zadání repa: 136 souborů, 8 604 vložených řádků, nic smazáno. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
Zpráva commitu: „M0 + M1 (modules 0–3) + B1“. Obsahuje šachovnici, pravidla, lekce a bitvy: vlastní generátor tahů bez krále (commit uvádí ověření perftem), lekce v YAML s BFS lintem, mapu království s postupem, bitevní overlay ve Flame s náhradními figurkami, nástroj `pack_sheet.py`, úrovně bota a armády Víly a Čarodějky. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->

**Počty z dumpu.**
- 3 plánovací dokumenty v `Prompts/` (163, 193 a 125 řádků). <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
- 16 lekcí (moduly 0–3 po 3, 5, 4 a 4) plus `index.yaml`. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
- Úkolů v dumpu čítám 36 a README uvádí 37; dump je ořezaný, takže poslední lekce není celá. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
- Testy: 6 souborů `*_test.dart` a fixture `attack.json`. Počet jednotlivých testů z dumpu nelze určit. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
- CI spouští `flutter analyze`, `flutter test`, lint lekcí a kontrolu atlasů bitev. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->

**Proč tak rychle.**
- **Plán předem.** Tři handoff dokumenty popisují architekturu, milníky M0–M6 a datový model armád. Kód tak nebyl hledání, jen plnění zadání. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
- **Data místo kódu.** Lekce jsou YAML soubory nad jedním enginem, armády jsou `manifest.json`. Další lekce proto nevyžadují nový kód. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
- **Opakovaná pipeline.** Lint lekcí a kontrola atlasů běží v CI nad každým commitem, takže chyby v datech se hned ukážou. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->
- **Knihovny.** Flutter, Flame pro bitvy a `shared_preferences` pro postup; lokalizace cs/en přes ARB. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->

**Mimo rozsah dne.** Hlasový doprovod, M2 (skutečné sprity armád) a test s dítětem zůstaly na další fáze. <!-- fact: Chess4Princesses@f5b3a91b3a 2026-10-25 -->

**Pozor na čísla.** Velikost 8 604 řádků tvoří z velké části YAML, plány a šablony iOS a Androidu. Nejde tedy o měření složitosti kódu (to by vyžadovalo čtení samotných `lib/` souborů).
