# Moment 3: první den v prohlížeči (BabylonWars F0)

**Co se stalo.** Commit „F0: Babylon.js spike with 6DoF flight and tilting horizon“ přidal webový spike hry DoggioWars: TypeScript strict, Vite, Babylon.js, 149 souborů a 6 072 přidaných řádků. <!-- fact: BabylonWars@c874c56c35 2026-11-20 -->

**Co šlo.** Let v režimech `free` a `direct`: myš nebo páčka táhne zaměřovač, looping jde uletět tahem nahoru a `direct` dává výkrut přes A/D bez samosrovnávání. <!-- fact: BabylonWars@c874c56c35 2026-11-20 --> Kamera se slerpem mezi horizontem bez rollu a plným rollem a interpolací mezi ticky. <!-- fact: BabylonWars@c874c56c35 2026-11-20 --> Ostrovy jsou přeneseny z Lua mapgenu a ověřeny golden testem. <!-- fact: BabylonWars@c874c56c35 2026-11-20 --> Greedy LOD mesher běží ve workerech. <!-- fact: BabylonWars@c874c56c35 2026-11-20 --> Fungují klávesnice, gamepad, dotyk a počítadlo FPS a draw callů. <!-- fact: BabylonWars@c874c56c35 2026-11-20 -->

**Co nešlo.** Režim `classic` byl jen částečný: zaměřovač s Luanti stropem pohledu, plná parita až ve F3. <!-- fact: BabylonWars@c874c56c35 2026-11-20 --> Kolize, textury, AO, dekorace, zvuk a HUD podle `hud.lua` zůstaly na další fáze. <!-- fact: BabylonWars@c874c56c35 2026-11-20 -->

**Čísla.** Měřeno jen na MacBooku M2 v Chrome s displejem 60 Hz: 60 FPS (strop vsync), 60 až 115 draw callů, cca 600 k trojúhelníků. <!-- fact: BabylonWars@c874c56c35 2026-11-20 --> Řádek pro telefon zůstal prázdný. <!-- fact: BabylonWars@c874c56c35 2026-11-20 -->

**Proč na tom záleží.** Plán F0 jako brána požadoval na telefonu aspoň 50 FPS a na desktopu aspoň 120 FPS při 3×3 ostrovech v dohledu. <!-- fact: BabylonWars@c874c56c35 2026-11-20 --> Na 60Hz displeji nelze 120 FPS ověřit a telefon nebyl změřen, takže brána v tomhle commitu neprošla. Plán při méně než 30 FPS na telefonu říká zastavit a přejít na Godot (Příloha B). <!-- fact: BabylonWars@c874c56c35 2026-11-20 -->
