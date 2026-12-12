# Moment L2-1: VBA hra na 64bitovém Office 365

**Co se stalo.** Repo Kiran začíná importem původního kódu: 22 tříd `.cls`, 3 moduly `.bas` (Module, WinAPI, GdiPlus) a složka `img/` s obrázky. Hra běžela uvnitř databáze Access. <!-- fact: Kiran@3c695454 2026-03-02 -->

Hlavní změna je commit `3c92b035`: `PtrSafe` u všech `Declare`, handle a ukazatele z `Long` na `LongPtr` ve 9 souborech, `ByVal` u `hSrcDC` v `BitBlt` a `LenB` místo `Len` u `wcex.cbSize`. <!-- fact: Kiran@3c92b035 2026-03-02 --> Následovaly opravy typů: `b5cd268e` obalil `Chr` přes `CLng` <!-- fact: Kiran@b5cd268e 2026-03-02 --> a `a484db94` rozdělil proměnnou `val` na `hImg` typu `LongPtr` a `val` typu `Long`. <!-- fact: Kiran@a484db94 2026-03-02 --> Commit `a025dc17` odstranil závislost na formuláři databáze (`Forms!SplitDatabase`). <!-- fact: Kiran@a025dc17 2026-03-02 -->

Příklad změny (`Module.bas`, commit `a484db94`, bez úprav):

```vb
     Dim i As New Image
+    Dim hImg As LongPtr
     Dim val As Long
     i.filename = name
-    s = GdipLoadImageFromFile(StrConv(imgDir & name, vbUnicode), val)
-    i.handle = val
+    s = GdipLoadImageFromFile(StrConv(imgDir & name, vbUnicode), hImg)
+    i.handle = hImg
```

**Starý bug.** Commit `b0b8b883` opravil chybu z původního kódu: funkce `CreateBlaster` ukládala výsledek do `CreateStarGun`. <!-- fact: Kiran@b0b8b883 2026-03-02 --> Porovnávací dokument z `872193e8` uvádí, že verze Codexu chybu neopravila a verze Claude ano. <!-- fact: Kiran@872193e8 2026-03-03 --> Skutečná změna je jeden řádek ve `Vessel.cls`: `Set CreateStarGun = …` → `Set CreateBlaster = …` (zbytek diffu jsou konce řádků). Porovnávací dokument uvádí sedm bodů proti Codexu a tři proti Claude.

**Stav.** Commit `872193e8` přidává binární soubor databáze (864 kB) a zprávu „game is working on Office 365 64bit“. <!-- fact: Kiran@872193e8 2026-03-03 --> Funkčnost je jen tvrzení v commit zprávě.

**Co commity neukazují.** Kdo původní kód napsal a kdy: import `3c695454` ukazuje jen datum vložení do repa, ne autorství ani vznik. <!-- fact: Kiran@3c695454 2026-03-02 --> Proč se hra dělala v Access a proč se přecházelo na 64bit, z commitů nevyplývá. Commity `3c92b035` a `b5cd268e` nesou trailer `Co-Authored-By: Claude Opus 4.6`. <!-- fact: Kiran@3c92b035 2026-03-02 --> Jak hra prošla testem mimo zprávy commitů, nevím.
