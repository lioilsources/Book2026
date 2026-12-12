# Moment 2: první port TyrianVB do Flutter/Flame a dva dny oprav

## Co se stalo
Plán `Prompts/01-PLAN-mobile-tyrian-port.md` chtěl přenést VBA hru na Android a iOS na enginu Flame. Požadavky na ověření: "**Overeni:** Sektor 1 hratelny se spravnym chovanim nepratelu" (Faze 4) a "**Overeni:** vsech 7 levelu hratelnych, nahodne levely se generuji" (Faze 5). <!-- fact: Kiran@d52b81a42f 2026-03-03 -->

První commit přinesl 24 souborů `lib/*.dart` (součet přidaných řádků z diffu: 4144). Největší je `sector.dart` s 583 řádky a sedmi ručně psanými sektory (`_sector0` až `_sector6`) plus náhodným generátorem. <!-- fact: Kiran@d52b81a42f 2026-03-03 -->

## Co chybělo nebo bylo špatně
- Plán chtěl `fonts/`, commit žádné fonty nepřidal. <!-- fact: Kiran@d52b81a42f 2026-03-03 -->
- Jediný test je `widget_test.dart`, který ověří jen text "COMMAND CENTER". <!-- fact: Kiran@d52b81a42f 2026-03-03 -->
- `_load` polyká chyby a komentář mluví o placeholderu, který tam nevzniká. Doc u `getOrPlaceholder` mluví o barevném obdélníku, kód vrací první načtený sprite nebo vessel. <!-- fact: Kiran@d52b81a42f 2026-03-03 -->

## Opravy
- `77448ec7` "fix alpha" (2026-03-03): přepsáno 30 PNG, `asset_library.dart` +4/−1. <!-- fact: Kiran@77448ec7 2026-03-03 -->
- `1d27c088` "gameplay phase 1 - waves" (2026-03-03): 8 souborů, +1187/−413, `sector.dart` z velké části přepsán. <!-- fact: Kiran@1d27c088 2026-03-03 -->
- `af8d381f` "fix weapon/vessel/score values to match VB6 1:1" (2026-03-04): loď startuje se 125 HP a 100 štítu, dříve 100/0/5/0.02. <!-- fact: Kiran@af8d381f 2026-03-04 -->
- `7e40c0e7` "gameplay phase 4 - full VB6 alignment (19 fixes)" (2026-03-04): kill kredit byl 10× nízko, fleet 5 až 20 nepřátel. <!-- fact: Kiran@7e40c0e7 2026-03-04 -->

## Kód (d52b81a42f, `tyrian_mobile/lib/services/asset_library.dart`)
```dart
  Future<void> _load(String name, String path) async {
    try {
      final image = await Flame.images.load(path);
      _images[name] = image;
      _sprites[name] = Sprite(image);
    } catch (_) {
      // Asset not yet converted — will use placeholder
    }
  }

  /// Get sprite or a colored rectangle placeholder
  Sprite getOrPlaceholder(String name) {
    return _sprites[name] ?? _createPlaceholder();
  }
```
<!-- fact: Kiran@d52b81a42f 2026-03-03 -->

## Co commity neukazují
- Commity "phase 2" a "phase 3" v dumpu nejsou, nevím, co v nich bylo.
- Čísla "phase N" jsou gameplay fáze z `Prompts/02-PLAN-phase-1-gameplay.md`, ne fáze portu.
- Výsledky testů, hraní a důvod oprav v commitech nejsou.
- Zda je port 1:1 s VB6, commity nedokazují; plyne jen ze zpráv commitů.
