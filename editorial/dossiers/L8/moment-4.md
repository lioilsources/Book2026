# Moment 4: Naproti, hra pro dva naproti sobě

**Co se stalo.** Commit `7860e82` přidal plán `Prompts/00-NAPROTI_PLAN.md` (832 řádků) pro mobilní appku s 50 hrami pro dva u jednoho zařízení. <!-- fact: Naproti@7860e82d87 2026-11-30 -->

**Jak plán popisuje stůl.** Telefon nebo tablet leží na výšku. Hráč A sedí u spodní hrany, hráč B u horní. Obrazovka má tři pásy: zástěra B otočená o 180°, stůl a zástěra A. <!-- fact: Naproti@7860e82d87 2026-11-30 -->

**Ovládání.**
- Víc prstů naráz je základní požadavek. Zástěra přijímá dotyky jen od svého hráče. <!-- fact: Naproti@7860e82d87 2026-11-30 -->
- V tahových hrách se stůl naklání k hráči na tahu jako houpačka, default 16°. Je to jen pohled, pravidla zůstávají v rovině. <!-- fact: Naproti@7860e82d87 2026-11-30 -->
- Skrytá informace se řeší kukátkem (přidržení prstu), výběrem naslepo nebo otevřenou variantou. <!-- fact: Naproti@7860e82d87 2026-11-30 -->
- Režimy sedadel: `naproti`, `solo` (proti průvodci AI), `loutky` (ladicí, jeden člověk za oba). <!-- fact: Naproti@7860e82d87 2026-11-30 -->

**Pravidla.** Kontrakt v2 nahrazuje „hráč proti AI" dvěma rovnocennými sedadly. <!-- fact: Naproti@7860e82d87 2026-11-30 -->

```dart
enum Seat { a, b }                       // a = dole, b = nahoře
enum TurnModel { turns, simultaneous, realtime }
```
<!-- fact: Naproti@7860e82d87 2026-11-30 -->

Pravidla jsou čisté moduly s celočíselnou logikou a determinismem ze seedu. Dáma, Mlýn a další hry z GTT se přebírají kopií s vyznačeným původem. <!-- fact: Naproti@7860e82d87 2026-11-30 -->

**Rozsah.** 50 her, z toho 21 převzatých z GTT a 29 nových. Hry jsou rozdělené do pěti kategorií s vlastními průvodci. <!-- fact: Naproti@7860e82d87 2026-11-30 -->

**První milník M0 Kostra.** Repozitář, převzetí `rules_core` a `mg_physics`, `table_kit` s houpačkou, Galerie a Dáma se zástupnou grafikou ve třech režimech. Hotovo je, když dva lidé dohrají partii dámy naproti sobě na telefonu i tabletu a projde test souměrnosti. <!-- fact: Naproti@7860e82d87 2026-11-30 -->

**Proč to záleží.** Plán stanovuje, že appka je offline, bez reklam a bez peněz ve hře, a že grafika jde paralelně přes session na L40S. Otevřené otázky (16 bodů) zůstávají pro vlastníka. <!-- fact: Naproti@7860e82d87 2026-11-30 -->
