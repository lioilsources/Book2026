# Moment 3: lodě a nepřátelé ve správné velikosti (L2)

**Co se stalo.** Commit Kiran@1eefcda98d přidal konstantu `spriteScale = 0.37` do `game_config.dart` a násobí jí velikost sprite u lodi (`vessel`), nepřátel (`hostile`), střel (`projectile`) a staveb (`structure`). Dřív se velikost brala přímo z `srcSize`, tedy z rozměru obrázku v pixelech. <!-- fact: Kiran@1eefcda98d 2026-03-29 -->

**Proč to vadilo.** Zpráva commitu uvádí, že cílem jsou proporce původní VBA verze. Komentář u konstanty odkazuje na `VBA SIZE_UNIT ~0.0378`. <!-- fact: Kiran@1eefcda98d 2026-03-29 -->

**Čísla.** Koeficient je 0.37, tedy 37 % rozměru obrázku. Záložní velikosti z kódu se po změně počítají takto: nepřítel 40×40 na 14.8×14.8, stavba 50×50 na 18.5×18.5, loď 50×40 na 18.5×14.8. <!-- fact: Kiran@1eefcda98d 2026-03-29 -->

**Výřez** (`tyrian_mobile/lib/entities/hostile.dart`, před a po):

```dart
// před
      size = _sprite!.srcSize;
// po
      size = _sprite!.srcSize * config.spriteScale;
```
<!-- fact: Kiran@1eefcda98d 2026-03-29 -->

**Pro devítiletého.** Obrázky lodí se zmenšily na zhruba třetinu, aby seděly na tvary ze staré hry.

**Co commit neukazuje.**
- Jak se 0.37 odvodilo z 0.0378. Rozdíl je zhruba desetinásobný a commit ho nevysvětluje.
- Původní VBA hodnoty ani měření, ani porovnání obrazovek před a po.
- Zda byla hodnota ověřena vizuálně.
- Import `game_config.dart` ve `vessel.dart`, `structure.dart` a `projectile.dart`: v diffu není, takže nevíme, zda už existuje. <!-- fact: Kiran@1eefcda98d 2026-03-29 -->
