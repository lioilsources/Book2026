# Moment 4: cesta písma z papíru do aplikace

## Co se stalo
1. **Šablona.** Go nástroj `glyph_extractor` vygeneruje A4 PDF s mřížkou 8×10 políček (80 znaků na stranu, 160 celkem), políčko 22,5 × 26,2 mm, okraje 15 mm. <!-- fact: HandWrittenStickers@e0fe9fd606 2026-02-07 -->
2. **Papír a sken.** Šablona se vyplní ručně a sken (PNG/JPG) jde do `--input`. Druhý commit přidal dva JPG listy „matice“ písma blízkého člověka do `glyph_extractor/matrix/`. <!-- fact: HandWrittenStickers@fb8d6d5124 2026-02-08 -->
3. **Vyříznutí.** `ExtractCell` vyřízne políčko podle mřížky (300 DPI), `TrimWhitespace` ořízne bílý okraj s 2px paddingem, `MakeTransparent` udělá bílé pixely průhledné (práh 240). Pořadí znaků určuje `charset.go`. <!-- fact: HandWrittenStickers@e0fe9fd606 2026-02-07 -->
4. **Výstup.** `output/glyphs/<znak>.png` a `glyphs.json` (verze 1, rozměry políček, mapa znak → soubor). Speciální znaky mají slovní názvy (např. `colon.png`, `comma.png`). <!-- fact: HandWrittenStickers@fb8d6d5124 2026-02-08 -->
5. **Samolepka.** Flutter aplikace načte manifest (`GlyphLoader`), `GlyphRenderer.layoutText()` rozloží text, `HandwrittenCanvas` a `StyleParams` (mezery, rotace, měřítko) upraví vzhled, `ImageExporter` uloží PNG. <!-- fact: HandWrittenStickers@e0fe9fd606 2026-02-07 -->

Ukázka výřezu buňky, `glyph_extractor/grid.go`:

```go
// ExtractCell extracts a single cell from the image at the given row and column
func (c GridConfig) ExtractCell(img image.Image, row, col int) image.Image {
	cellW := c.CellWidthPx()
	cellH := c.CellHeightPx()
	marginTop := c.MarginTopPx()
	marginLeft := c.MarginLeftPx()

	x := marginLeft + col*cellW
	y := marginTop + row*cellH

	rect := image.Rect(x, y, x+cellW, y+cellH)
	return cropImage(img, rect)
}
```
<!-- fact: HandWrittenStickers@e0fe9fd606 2026-02-07 -->

## Proč na tom záleží
Plán z prvního commitu popisuje dvoustupňovou pipeline: jednorázová příprava glyphů, potom opakované skládání textu. Druhý commit je první doložený vstup skutečného písma. <!-- fact: HandWrittenStickers@e0fe9fd606 2026-02-07 -->

## Co commity neukazují
- Jak byly listy pořízeny (fotka, nebo sken) a kolik kroků před commitem prošly.
- Zda byly listy vyplněny podle generované šablony; commit to netvrdí.
- Příkaz a parametry běhu extraktoru nad maticí; `glyphs.json` má 168 přidaných řádků, počet znaků jsem neověřil.
- Zda a kdy se výstup zkopíroval do `handwritten_stickers/assets/glyphs/`; ve výpisu druhého commitu nejsou soubory aplikace.
- Jak přesně widgety skládají text: lib/ jsem nečetl, vycházím z plánu a CLAUDE.md.
- Nesoulad: výchozí okraj v `DefaultConfig` je 10 mm, CLI flag `--margin-top` má 15 mm. <!-- fact: HandWrittenStickers@e0fe9fd606 2026-02-07 -->
