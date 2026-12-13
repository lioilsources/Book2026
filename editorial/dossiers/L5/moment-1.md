# Moment 1: Tlačítko „Obnovit nákupy" a pravidlo App Store 3.1.1

**Co se stalo.** Commit přesunul obnovení nákupů z nenápadného textu „OBNOVIT" v záhlaví obchodního listu na samostatné plnošířkové tlačítko „Obnovit nákupy" pod seznam sbírek. <!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->

**Proč to vadilo.** Podle zprávy commitu pravidlo App Store 3.1.1 vyžaduje odlišnou funkci pro obnovení nákupů. Původní tlačítko mělo průhlednost 0.3 a velikost písma 12 pt, takže se prakticky ztrácelo. <!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->

**Jak oprava řeší problém.**
- Záhlaví zůstalo jen s nadpisem „Sbírky básní". <!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->
- Nové tlačítko má rámeček, výplň a text 15 pt s průhledností 0.6, je na konci listu a má odsazení 32 pt dole. <!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->
- Během obnovování se zobrazí indikátor a tlačítko se vypne (`onTap: null`), jako předtím. <!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->
- Upozornění „Obchod není dostupný" ztratilo spodní odsazení 24 pt, aby se tlačítko vešlo pod něj. <!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->

**Rozsah.** Změna se týká jednoho souboru, 49 řádků přidáno a 45 odebráno. <!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->

**Hranice důkazu.** Z diffu ani zprávy commitu nevyplývá, jak Apple na opravu reagoval ani zda byla aplikace znovu schválena. Dump také neobsahuje předchozí verzi zamítnutí. Tyto údaje je třeba doplnit z jiného zdroje.

**Úryvek** (`poetry_stream/lib/widgets/store_button.dart`, nový stav, zkráceno):

```dart
// Restore Purchases button — distinct, as required by App Store guideline 3.1.1
Padding(
  padding: const EdgeInsets.fromLTRB(24, 8, 24, 32),
  child: GestureDetector(
    onTap: purchaseState.isRestoring
        ? null
        : () =>
            ref.read(purchaseProvider.notifier).restorePurchases(),
    child: Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(vertical: 14),
      decoration: BoxDecoration(
        color: Colors.white.withValues(alpha: 0.07),
        border: Border.all(
          color: Colors.white.withValues(alpha: 0.15),
        ),
        borderRadius: BorderRadius.circular(10),
      ),
      // ... Center: spinner while restoring, else 'Obnovit nákupy' text
    ),
  ),
),
```
<!-- fact: PoetryStream@e8c4be39a9 2026-05-28 -->
