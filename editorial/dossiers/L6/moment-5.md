# Moment 5: ne-pohádky ve free desítkách

**Co se stalo.** Validátor pohádek (`rag/rag/pack_check.py`) neměl kontrolu druhu textu. Předmluvy a dějepisné kapitoly ze sbírek proto prošly, protože nesou motivy jako pohádky. Commit 179b2dc přidal kontrolu `kind` nad souborem `tale_kind.jsonl` (klasifikace LLM) a test, že předmluva se do výběru nedostane <!-- fact: storyteller@179b2dcb0c 2026-10-11 -->. Odpoledne téhož dne commit 6df6975 vyměnil 18 textů za pohádky, balíček cs-12 přešel na cs-13 a free verze na 2 <!-- fact: storyteller@6df6975cb3 2026-10-11 -->.

**Mechanismus.** Kontrola `kind` byla přidána do `STATIC_CHECKS`, takže vadná pohádka jde na konec fronty a její místo zaujme další text. Vady z této množiny pipeline sama neopraví <!-- fact: storyteller@179b2dcb0c 2026-10-11 -->.

```diff
# rag/rag/region_packs.py
-STATIC_CHECKS = frozenset({"motifs", "cards", "characters", "texts"})
+STATIC_CHECKS = frozenset({"kind", "motifs", "cards", "characters", "texts"})
```
<!-- fact: storyteller@179b2dcb0c 2026-10-11 -->

**Příklady.** Ze jmen v dumpu vypadají jako úvod nebo historie: `000-preface` a `001-life-of-aesop` (Aesop, MEDI), `000-how-swiss-fairy-tales-came-to-america` (DACH) a úvodní text s titulem podle autora (NAMC). Druh textu dump neuvádí, takže jde jen o odhad z názvů <!-- fact: storyteller@6df6975cb3 2026-10-11 -->.

**Počet a regiony.** Vyměněno 18 textů v 10 regionech. NAMC 6, DACH 2, EASI 2, MEDI 2, po jednom v BRIT, FRBX, IBER, INDI, MEAS a SEAO <!-- fact: storyteller@6df6975cb3 2026-10-11 -->. Odebrané texty se přesunuly na konec fronty a nové pohádky byly doplněny z fronty do free desítek <!-- fact: storyteller@6df6975cb3 2026-10-11 -->.
