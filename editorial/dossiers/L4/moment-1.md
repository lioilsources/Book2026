# L4, moment 1: skiny z placeného Grok API na vlastní Flux

**Co se stalo.** Commit `31a42bcbe8` (2026-06-03) nese zprávu „replace skins by Grok -> self hosted diffusers Flux“. <!-- fact: Kiran@31a42bcbe8 2026-06-03 -->
Ve statistice jsou jen soubory dvou skinů (`asteroids`, `blazing_lazers`): 74 PNG včetně dvou `atlas.png` a 2 `atlas.json`. <!-- fact: Kiran@31a42bcbe8 2026-06-03 -->
Obrázky se přegenerovaly, velikosti PNG se výrazně změnily, například `asteroids/backgrounds/layer_0.png` z 351 424 na 130 802 B. <!-- fact: Kiran@31a42bcbe8 2026-06-03 -->
Atlas se přepočítal: sprite `falconxt` má místo 67×54 rozměr 63×67 a pozice ostatních sprite se posunuly. <!-- fact: Kiran@31a42bcbe8 2026-06-03 -->

Úryvek `tyrian_mobile/assets/skins/asteroids/atlas.json` (diff, řádky 86–100):

```
@@ -5,794 +5,794 @@
     "falconxt": {
       "x": 0,
       "y": 0,
-      "w": 67,
-      "h": 54
+      "w": 63,
+      "h": 67
     },
-    "explosion1": {
-      "x": 68,
+    "bouncer": {
+      "x": 64,
       "y": 0,
-      "w": 90,
```

**Co se zjednodušilo a co ztížilo.** Z dumpu to nejde poznat. Dump neobsahuje žádný kód pipeline, takže nejsou vidět klienti, kroky, rozlišení, seed ani model Flux. Pozdější commit `f9d424309b` (2026-06-14) smazal klienta Grok (`grokimage/client.go`, 174 řádků) a další dva obrazové backendy; ComfyUI zůstal jediným. <!-- fact: Kiran@f9d424309b 2026-06-14 -->

**Proč je to důležité.** Commit ukazuje výměnu obrazových aktiv, ne novou infrastrukturu. Důvod (cena, provoz, kvalita) z dumpu neplyne.

**Co commit neukazuje.**
- počet skutečně vygenerovaných obrázků a náklady na Grok,
- nastavení Flux (kroky, rozlišení, seed),
- kód, který přepíná backend,
- výsledek kontroly obrázků.

**Omezení dumpu.** Dump má 2581 řádků a končí uprostřed diffu `atlas.json`. Ostatní soubory jsou vidět jen ve statistice, ne v diffu. Statistika nemá souhrnný řádek „N files changed“, takže celkový počet nelze ověřit.

**Pro devítiletého:** Místo placené služby, která na internetu kreslila obrázky hry, si projekt postavil vlastního kreslíře na vlastním počítači a obrázky nakreslil znovu.

Název hry v cestě `tyrian_mobile` je jen cesta v repu, není to prompt.
