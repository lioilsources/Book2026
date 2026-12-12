# Moment 6: pád gamepadu a odolnost zvuku (Kiran)

Commit `12b28744e0` z 2026-03-24 má sedm bodů v těle zprávy. Pád je popsán jen tam; kód pádu v dumpu není.

## Co spadlo
- Podle zprávy commitu spadl gamepad plugin ve Windows runneru na „use-after-free“. <!-- fact: Kiran@12b28744e0 2026-03-24 -->
- Příčina podle zprávy: registrar a channel nebyly drženy jako globály, takže mohly zaniknout, dokud je plugin používal. <!-- fact: Kiran@12b28744e0 2026-03-24 -->
- Oprava podle zprávy: přepis na C-API vzor, držení registraru a channelu jako globálů a přidání `flutter_wrapper_plugin` do linku. Řádek linku v `tyrian_mobile/windows/runner/CMakeLists.txt` je v diffu vidět. <!-- fact: Kiran@12b28744e0 2026-03-24 -->
- Zvuk nespadl. Commit mluví o „audio resilience“. `SoundService` teď eviduje selhané cesty a po pěti chybách za sebou zvuk vypne (`_failCount >= 5`). Dřív selhání řešil jen záložní soubor z výchozího skinu. <!-- fact: Kiran@12b28744e0 2026-03-24 -->
- Gamepad „nereagoval při prvním zobrazení“: `_pollGamepad` v `skin_selector.dart` nic nespotřebuje, dokud se načítá. <!-- fact: Kiran@12b28744e0 2026-03-24 -->

Pro devítileté: Program spadl, protože si ovladač hrál s věcí, která už byla pryč. Teď ji program drží, dokud ji potřebuje.

## Před a po
`tyrian_mobile/lib/ui/skin_selector.dart`, před:
```dart
  void _pollGamepad() async {
    await _gamepad.poll();
    if (!mounted) return;
    final gp = _gamepad.primary;
```
Po:
```dart
  void _pollGamepad() async {
    await _gamepad.poll();
    if (!mounted) return;
    // Don't consume edges while loading — otherwise edge detection
    // is "spent" before the UI is ready to act on it.
    if (_loading) return;
    final gp = _gamepad.primary;
```
Tato změna opravuje nereagující gamepad, ne pád.

## Co commit neukazuje
- Diff `gamepad_plugin.cpp` a `gamepad_plugin.h`. Dump ukazuje jen počet řádků (18 +/−). Mechanismus pádu i oprava v C++ tak nejsou ověřitelné, tvrzení o „use-after-free“ je jen z popisu commitu.
- Stack trace, postup reprodukce a verzi Flutteru, na které pád nastal. Také „linker errors with newer Flutter“ je jen tvrzení ze zprávy.
- Zda audio někdy spadlo. Dump to neukazuje.
- Proč `skin_selector.dart` má 591 změněných řádků, ale viditelný obsah se mění jen v `_pollGamepad`. Dump neurčí, zda jde o jiné konce řádků.
