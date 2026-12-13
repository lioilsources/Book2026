# L8, moment 1: Dva klienti najednou

## Co se stalo
Commit přidal dodatek `Prompts/01-METROPOLE_DUALSTACK_PLAN.md` (389 řádků) k hlavnímu plánu. <!-- fact: GTT@5561725261 2026-11-21 -->
Zavádí druhého klienta **W** (TypeScript, Babylon.js, GitHub Pages, hra bez instalace) vedle klienta **F** (Flutter, Flame, obchody). <!-- fact: GTT@5561725261 2026-11-21 -->
Commit sám složku `web/` nevytváří; vznikne až v fázi D0. <!-- fact: GTT@5561725261 2026-11-21 -->
Jediná jiná změna je přejmenování `car_painter.dart` z `packages/drive_core/lib/src/` do `app/lib/game/paint/` bez změny obsahu. <!-- fact: GTT@5561725261 2026-11-21 -->
Plán přitom v §3 říká, že „nic existujícího se nestěhuje“. <!-- fact: GTT@5561725261 2026-11-21 -->

## Proč
Plán chce, aby se zdvojila jen prezentace. Obsah, pravidla, čísla, texty a testy existují jednou ve sdílené vrstvě (§1). <!-- fact: GTT@5561725261 2026-11-21 -->

## Jak se chovají stejně
- Každý modul s chováním má `specs/<modul>.md` s celočíselnou verzí; kód bez specifikace se nepíše (§5.3). <!-- fact: GTT@5561725261 2026-11-21 -->
- Pravidla miniher mají v obou jazycích stejný tvar: `init`, `legalActions`, `apply`, `aiAction`, `result` (§5.4). <!-- fact: GTT@5561725261 2026-11-21 -->
- Zlaté vektory P0 nahraje vedoucí klient, po kontrole se zmrazí a druhý klient je musí přehrát krok po kroku (§5.4). <!-- fact: GTT@5561725261 2026-11-21 -->
- Fyzika a provoz jsou P1: scénáře s tolerancí ±5 % (§4, §5.5). <!-- fact: GTT@5561725261 2026-11-21 -->
- Konstanty se generují z `tuning.yaml`, `i18n/` a `design/tokens.json` příkazem `metro gen` a CI hlídá, že jsou aktuální (§5.2). <!-- fact: GTT@5561725261 2026-11-21 -->

## Rozdělení práce
- Vlastnictví cest: FLUTTER `app/**` a `packages/**`, WEB `web/**`, SHARED zbytek. Každá session má vlastní worktree a větev, `metro guard` shodí PR mimo své cesty (§3). <!-- fact: GTT@5561725261 2026-11-21 -->
- Feature `F-###` postupuje: SHARED specifikace, vedoucí klient, SHARED nahraje vektory, druhý klient dohání, SHARED nastaví `done` (§8). <!-- fact: GTT@5561725261 2026-11-21 -->
- Novou implementaci vede W, převzetí existující Flutter hry vede F (§8). <!-- fact: GTT@5561725261 2026-11-21 -->
- Matice `parity.yaml` a limit jedné feature pozadu hlídají rozcházení klientů (§5.6, §8). <!-- fact: GTT@5561725261 2026-11-21 -->
- Pojistka: druhý klient se zmrazí, pokud je pozadu o víc než milník nebo má přes 5 červených řádků déle než 14 dní (§11). <!-- fact: GTT@5561725261 2026-11-21 -->

Otevřené: rozhodnutí o výkonu na telefonech (brána G1) a default pro W1 až W7 rozhoduje Ol1n (§10, §12). <!-- fact: GTT@5561725261 2026-11-21 -->
