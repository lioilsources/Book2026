# Moment 5: prodej jednotlivých skinů v Kiranu

## Co se stalo
Commit `6f1e671f` zavedl nákup skinů jednotlivě jako non-consumable IAP. Zdarma zůstávají Kiran (2026), Galaga a Geometry Wars; zbylých 11 skinů je placených, každý za 0,99 (podle testovacího souboru StoreKit). <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->
Zamčená karta ukazuje zámek a lokalizovanou cenu; tap spustí nákup přímo v selectoru. <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->

## Jak to funguje
`SkinStoreService` je jediné místo, které mluví se StoreKit a Play Billing. Odemčené skiny se cachují v SharedPreferences, aby selector fungoval offline. Tlačítko Restore Purchases obnoví nákupy na novém zařízení. <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->
Všechny vstupy (dotyk, klávesnice, gamepad) končí v jedné bráně, která zamčený skin přesměruje na nákup:

<!-- fact: Kiran@6f1e671f0c 2026-08-05 -->
```dart
Future<void> _selectAndPlay(String id) async {
  if (_loading) return;
  // Locked skin: every input path (tap, keyboard, gamepad) converges here,
  // so this one gate turns "select" into "buy" for skins not yet owned.
  if (!SkinStoreService.instance.isUnlocked(id)) {
    SkinStoreService.instance.buy(id);
    return;
  }
```
Zdroj: `tyrian_mobile/lib/ui/skin_selector.dart`

## Proč na tom záleží
Existující instalace zůstávají grandfathered: pokud má uložený `selected_skin`, odemknou se všechny placené skiny. <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->
Desktopové buildy mají všechny skiny odemčené. <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->

## Co to stálo postavit
Diff má 12 souborů, +557 a −39 řádků. <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->
Největší díly jsou nová služba `skin_store_service.dart` (176 řádků) a testovací `SkinStore.storekit` (177 řádků). <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->
Přibyla závislost `in_app_purchase ^3.2.0` a úprava Xcode projektu (přesun entitlements, nová fáze „Embed Pods Frameworks“). <!-- fact: Kiran@6f1e671f0c 2026-08-05 -->
Dump neobsahuje čas ani náklady na vývoj, takže cenu v penězích nebo hodinách z něj nelze odvodit. Potřebný údaj je třeba doplnit z jiného zdroje.
