# L8 · moment 2: Parita obou klientů (Taxi)

**Co se stalo.** Commit `2d8770e189` z 01:39 (2026-11-22) označil minihru Taxi jako hotovou ve Flutteru i na webu. <!-- fact: GTT@2d8770e189 2026-11-22 --> V `parity.yaml` přešla pole `flutter` a `web` z `todo` na `done` a přibylo `checks: {flutter: pass, web: pass}`. <!-- fact: GTT@2d8770e189 2026-11-22 -->

```yaml
# parity.yaml, před (2d8770e189^)
  lead: web
  flutter: todo
  web: todo

# parity.yaml, po (2d8770e189)
  lead: web
  flutter: done
  web: done
  checks: {flutter: pass, web: pass}
```
<!-- fact: GTT@2d8770e189 2026-11-22 -->

**Jak se pozná shoda.** Jsou tři vrstvy:

1. **Paritní matice** (`parity.yaml`): jeden řádek na minihru, s odkazem na specifikaci (`specs/minigames/taxi.md@1`), vektory a stavem u každého klienta. <!-- fact: GTT@2d8770e189 2026-11-22 -->
2. **Testovací vektory** (`vectors/taxi.json`): sdílené vstupy a očekávané výsledky. Oba klienti musí na každém případu dát stejný výsledek. Taxi má 5 případů. <!-- fact: GTT@2d8770e189 2026-11-22 -->
3. **Checks**: výsledek testů pravidel a widgetu u každého klienta. <!-- fact: GTT@2d8770e189 2026-11-22 -->

**Co znamená „Taxi done in both clients“.** Je to zápis v titulku commitu a ve `progress.yaml` (D2-9): hotovo v obou klientech, zelené vektory a testy, ale „chybí telefon“. Položka má stav „čeká na Ol1na“, tedy je technicky hotová a čeká na potvrzení vlastníka. <!-- fact: GTT@2d8770e189 2026-11-22 --> Shoda je ověřená na vektorech a v Chromu, ne na zařízeních. <!-- fact: GTT@2d8770e189 2026-11-22 -->

**Dopad.** Matice parity pro rozsah M1 (D3-2) se přepnula na hotovo: report ukazuje F-001 až F-027 zelené. <!-- fact: GTT@2d8770e189 2026-11-22 --> Celá smyčka M1 (D3-1) ale zůstává čekat na telefony. <!-- fact: GTT@2d8770e189 2026-11-22 -->

**Pozor pro text knihy.** „Zelená“ znamená, že vektory a testy v repu prošly. Neznamená, že se klienti chovají stejně na všech zařízeních, ani že hra běží na telefonu s požadovaným fps.
