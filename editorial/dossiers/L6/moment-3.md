# Moment 3: Glóbus jako domovská obrazovka a filtr pohádek

## Co se stalo
Commit `2837657f56` udělal z glóbu vstup do appky. Je to otočná planeta: táhnutím se otáčí, s setrvačností dojíždí, ťuknutí na zemi ji otočí kratší cestou a tlačítko „Roztočit“ ji hodí na náhodné místo. Uprostřed se zvýrazní země a vizitka pod ní řekne, kolik odtud máme motivů. <!-- fact: storyteller@2837657f56 2026-09-25 -->

Glóbus je vlastní `CustomPainter` s ortografickou projekcí, ne 3D scéna. Geometrie jsou Natural Earth 110m (public domain), převedené nástrojem `corpus/cmd/build-geo` z 819 KB na 114 KB. <!-- fact: storyteller@2837657f56 2026-09-25 -->

## Proč to důležité
Glóbus je zároveň mapa pokrytí a filtr. Zelené jsou země, ze kterých `rag.extract` něco vytáhl: DE 785 motivů z 65 pohádek, DK 224 z 18, FR 119 z 10. Ostatní jsou šedé. <!-- fact: storyteller@2837657f56 2026-09-25 -->

Výběr země zapíše zemi do `storyDraftProvider` a rozpracovaný příběh se restartuje. Obsazení i všechny tři pickery se pak zúží na tu tradici. Šedá země má vstup vypnutý, protože by jinak připadl celý pool a německá pohádka by běžela pod českou nálepkou. <!-- fact: storyteller@2837657f56 2026-09-25 -->

Úzká tradice ukáže méně karet. Francie má jeden motiv na kategorii, Německo 5 postav proti `maxCastSize` 6. <!-- fact: storyteller@2837657f56 2026-09-25 -->

## Bug, který našel test
Filtr byl v `MotifPickerScreen`, ale nepředával se ani jedné ze tří tras (úkol, problém, konec). U obsazení fungoval, u zbytku tiše nedělal nic. Trasy teď staví jeden helper a zapisují přes `setMotif`. <!-- fact: storyteller@2837657f56 2026-09-25 -->

```dart
// app/lib/main.dart
GoRoute _motifRoute({required String path, required MotifCategory category, required String next}) => GoRoute(
      path: path,
      builder: (context, state) => Consumer(
        builder: (context, ref, _) => MotifPickerScreen(
          category: category,
          countryIso: ref.watch(storyDraftProvider).countryIso,
          onSelected: (m) {
            ref.read(storyDraftProvider.notifier).setMotif(category, m);
            context.go(next);
          },
        ),
      ),
    );
```
<!-- fact: storyteller@2837657f56 2026-09-25 -->

## Stav a rozsah
- Do appky přibylo 18 postav z korpusu (DK 7, DE 5, FR 6) s flux-schnell artworkem a 3 francouzské motivy. <!-- fact: storyteller@2837657f56 2026-09-25 -->
- Testů je 28 (6 obsazení, 3 flow, 19 glóbus). `flutter analyze` je čistý a `flutter build apk --debug` prošel. <!-- fact: storyteller@2837657f56 2026-09-25 -->
- Plán §1.1b zůstává nesplněn v jednom bodě: točení v každém rozhodovacím bodě, tedy hlavní USP mix-kultur. Dnes vybraná země platí pro celou pohádku. <!-- fact: storyteller@2837657f56 2026-09-25 -->
