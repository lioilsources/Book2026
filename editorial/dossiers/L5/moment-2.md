# L5 · moment 2: zamítnutí App Review (commit 2c69f5518d)

**Co se stalo.** Commit ze 2026-08-20 řeší zamítnutí App Review ve třech bodech. <!-- fact: Kiran@2c69f5518d 2026-08-20 -->

- **Název appky (Guideline 2.3.8).** Obchod hlásil „Kirian", ale zařízení ukazovalo „Tyrian Mobile" (iOS `CFBundleDisplayName`) a „tyrian_mobile" (iOS `CFBundleName`, macOS, Android). Všechny zobrazované názvy jsou nyní „Kirian"; bundle identifikátory se nemění. <!-- fact: Kiran@2c69f5518d 2026-08-20 -->
- **Jména skinů (Guideline 5.2.1).** Obchodní záznamy už byly neutrální, ale ve hře stálo „Space Invaders (1978)", „R-Type (1987)" a podobně. Ve hře i v obchodě jsou nyní jména z jednoho slovníku. Product ID a adresáře `skins/<id>` zůstaly, protože App Store product ID nelze přejmenovat ani znovu použít. Commit také odstranil poslední odkaz na Tyrian v UI. <!-- fact: Kiran@2c69f5518d 2026-08-20 -->
- **macOS hosting.** `Release.entitlements` neměl klíč `com.apple.security.network.server`. Byl jen v `DebugProfile.entitlements`, takže hostování co-op hry fungovalo při vývoji, ale ne v release buildu. Commit klíč doplnil. <!-- fact: Kiran@2c69f5518d 2026-08-20 -->

**Změna jmen skinů** (`tyrian_mobile/lib/services/skin_registry.dart`):

```dart
// before
  SkinInfo('space_invaders', 'Space Invaders (1978)',
// after
  SkinInfo('space_invaders', 'Monochrome Invader (1978)',
```

<!-- fact: Kiran@2c69f5518d 2026-08-20 -->

**Co zůstalo otevřené.** Guideline 2.1(b): 11 skin IAP potřebuje screenshot pro App Review a odeslání spolu s binárkou. To se dělá v portálu, ne v repu. <!-- fact: Kiran@2c69f5518d 2026-08-20 -->

**Kapitola pět.** Commit původní jména (Space Invaders, Asteroids, R-Type …) nevrací. Nahradil je neutrální popisy, např. „Monochrome Invader", „Vector Wireframe", „Biomech Cruiser". Slib „v páté kapitole se to vrátí" tímto commitem splněn není. Zda se jména vrátila jinde, z tohoto dumpu nepoznám; ověřit v textu kapitoly a v repu.

**Poznámka k rozsahu.** `skin_registry.dart` má 66 řádků odstraněno a 66 přidáno, ačkoli se změnilo 11 názvů. Pravděpodobně jde o změnu konců řádků; neověřeno, před citací zkontrolovat.
