# Moment 2: 112 skinů v jednom commitu

**Co se stalo.** Commit ff27f863aa přidal 112 skinů (kachna a pozadí ve 11 balíčcích) a 58 alternativních cílů. Změna má 261 souborů a 1560 vložených řádků. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->
Z commitu nelze vyčíst, kolik dní práce trvalo, jen že vznikl tento den.

**Pipeline.**
- `tool/skins/generate.py`: obrázky na ComfyUI, model Flux schnell, 4 kroky; kachna 1024×1024, pozadí 768×1344. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->
- `tool/skins/export_to_app.py`: vyříznutí modelem RMBG-2.0, oříznutí na tělo, 256px PNG do `assets/skins/`. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->
- `tool/skins/animate.py`: Flux Kontext upraví křídla na dva další snímky (nahoru, dolů) a tělo zarovná podle osy. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->

**Kontrola kvality.** `build_html.py` vytvoří kurátorskou stránku. Verze pro claude.ai ukládá hlasy každého člena týmu do sdílené databáze artefaktu. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->
Plán říká: ven jde jen to, co obstojí, „lepší 50 dobrých než 110 průměrných". <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->
`animate.py` odmítne prázdný snímek po vyříznutí. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->

**Výběr ve hře.** Nastavení ukládá `settings.skin` (výchozí `vector`). V menu přibylo tlačítko „Skiny" a mřížka seskupená po balíčcích. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->
Sestavení je testovací, všechny skiny jsou odemčené. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->

**První animované kachny.** Šest skinů má tři snímky mávání: classic, pixel16, kawaii, stainedglass, robot a gold. Skin bez snímků hra simuluje stlačením kachny na šířku 0,78 / 1,0 / 0,9. <!-- fact: Kaceny@ff27f863aa 2026-10-30 -->

```dart
// lib/game/components/duck_component.dart
    final sprites = this.sprites;
    if (sprites == null) {
      painter.paint(canvas, frame, opacity: _opacity.clamp(0, 1));
    } else if (sprites.length == DuckPainter.frames) {
      _paintSprite(canvas, sprites[frame]);
    } else {
      canvas.scale(_spriteFlap[frame], 1);
      _paintSprite(canvas, sprites.first);
    }
```
<!-- fact: Kaceny@ff27f863aa 2026-10-30 -->
