# Moment 5: „real swype“ (SwypeKids)

Commit `f7664c9f35` ze 2026-03-15 nese jen zprávu „real swype behaviour“, tělo je prázdné. Co „real swype“ znamená, z dumpu nepoznám. Níže je jen to, co commit mění v kódu.

## Co se stalo
Commit mění `lib/widgets/keyboard_widget.dart`:

- Dřív se písmeno přidalo při každém pohybu prstu nad klávesou, bez prodlevy. <!-- fact: SwypeKids@f7664c9f35 2026-03-15 -->
- Teď se první písmeno přidá hned při dotyku (`_startSwype`), každé další až po 100 ms setrvání prstu na téže klávese (`_dwellMs = 100`). <!-- fact: SwypeKids@f7664c9f35 2026-03-15 -->
- Kandidát je písmeno pod prstem (`_letterAt`). Při změně kandidáta `_updateSwype` zruší předchozí časovač a spustí nový. Časovač přidá písmeno, jen pokud tah stále běží (`_swyping`). Konec tahu (`_endSwype`) časovač ruší. <!-- fact: SwypeKids@f7664c9f35 2026-03-15 -->
- Ve stejném commitu se mění měřítko: `scale = constraints.maxWidth / refWidth` nemá horní mez 1.0, klávesnice se tedy může i zvětšit. <!-- fact: SwypeKids@f7664c9f35 2026-03-15 -->

## Proč na tom záleží
Dítě, které jen přejede prstem přes klávesu, písmeno nedostane. Přidá se to, na čem prst chvíli zůstane.

Pro devítileté: Dřív se písmenko napsalo, jakmile prst přelétl přes klávesu. Teď musí prst na klávese chvilku poležet, aby se písmenko napsalo.

## Před a po
`lib/widgets/keyboard_widget.dart`, před:
```dart
  void _updateSwype(Offset globalPosition) {
    if (!_swyping) return;
    _addFingerPoint(globalPosition);
    final letter = _letterAt(globalPosition);
    if (letter != null) _addLetter(letter);
  }
```
Po:
```dart
  void _updateSwype(Offset globalPosition) {
    if (!_swyping) return;
    _addFingerPoint(globalPosition);
    final letter = _letterAt(globalPosition);
    if (letter != _candidateLetter) {
      _dwellTimer?.cancel();
      _candidateLetter = letter;
      if (letter != null) {
        _dwellTimer = Timer(const Duration(milliseconds: _dwellMs), () {
          if (_swyping) _addLetter(letter);
        });
      }
    }
  }
```

## Co commit neukazuje
- Význam „real swype“: tělo zprávy je prázdné a dump neobsahuje žádný odkaz na zadání.
- Implementaci `_letterAt` a `_addLetter`. Nevím, jak se klávesa počítá a zda se písmena deduplikují.
- Důvod hodnoty 100 ms. Dump neobsahuje testy ani záznam o ověření na zařízení.
