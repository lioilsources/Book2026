# Moment 3: Co chybí do Steam launche (plán 31)

**Co se stalo.** Commit přidal `tyrian_mobile/Prompts/31-PLAN-jak-dal.md`, zadání „jak dál“. Nepřidává žádnou mechaniku, jen řadí rozdělanou práci. Stav k 2026-11-12: šest otevřených PR (#49, #54, #55, #59, #60, #61), tři z nich stojí na sobě (#59 → #60 → #61) <!-- fact: Kiran@68ccda885c 2026-11-12 -->. Lokalizace #55 (45 jazyků) mění stejné soubory `lib/ui/*` jako stack, takže se řeší konflikty a doplňují klíče do 29 ARB <!-- fact: Kiran@68ccda885c 2026-11-12 -->.

**Co chybělo.**
- Merge v pořadí bez rebase, protože větve jsou pushnuté a force push je zakázán <!-- fact: Kiran@68ccda885c 2026-11-12 -->.
- Pilot duelu s padem: postoj na RT nebo LT, střelba mířením, rám padu <!-- fact: Kiran@68ccda885c 2026-11-12 -->.
- Verdikt videa LOOP ve třech jazycích a výběr grafiky: 24 trupů a 22 tvorů vygenerováno bez výběru, ve hře jen `default` a `abadox` <!-- fact: Kiran@68ccda885c 2026-11-12 -->.
- Ovládání HANGAR a VAULT padem a klávesnicí, protože `lib/ui/loadout_cursor.dart` o nich neví <!-- fact: Kiran@68ccda885c 2026-11-12 -->.
- Obsah launch buildu: jukebox, Steam Input a průchod celé hry jen padem <!-- fact: Kiran@68ccda885c 2026-11-12 -->.
- Ověření na hardwaru (čisté Windows, SteamOS, Linux) dělá vlastník, Opus připraví jen kontrolní seznam <!-- fact: Kiran@68ccda885c 2026-11-12 -->.
- Stránka ve Steamworks: datum vydání není v repu nastavené, stav stránky a cena také ne. Chybí trailer s duelem a dotazník. Coming Soon běží dva týdny od schválení stránky, ne od odeslání <!-- fact: Kiran@68ccda885c 2026-11-12 -->.

**Proč to záleží.** Tag `v3.*` znamená vydání na všech platformách a živý build na Steamu, protože CI ho nastaví na větvi `default` (PR #57) <!-- fact: Kiran@68ccda885c 2026-11-12 -->. Proto plán drží merge i tag až na slovo vlastníka.

**Rozhodnutí, která platí.** Sigily a duel jen na desktopu. Steam je placená hra se 24 skiny bez IAP. Launch build obsahuje duel <!-- fact: Kiran@68ccda885c 2026-11-12 -->.

**Ke knize.** Dokument ukazuje, že mezi „hotová mechanika“ a „vydaná hra“ leží hlavně ověřování na skutečném padu a hardwaru a rozhodnutí vlastníka, ne programování <!-- fact: Kiran@68ccda885c 2026-11-12 -->.
