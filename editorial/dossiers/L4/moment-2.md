# L4, moment 2: špatné skiny a smyčka ladění promptů

**Co bylo špatně.** Commit `68f7d956c6` (2026-06-12) má zprávu jen „flux skins needs polish“ a neříká, co přesně bylo špatně. <!-- fact: Kiran@68f7d956c6 2026-06-12 -->
Diff ukazuje, co se změnilo: u 11 definic skinů se `FrameCount` přepsal z 2, 3 nebo 4 na 6 a vlastní loď v `asset_library.dart` se načítá 6 snímků místo 4. <!-- fact: Kiran@68f7d956c6 2026-06-12 -->
Přegenerováno je 72 PNG, pozadí `asteroids/backgrounds/layer_0.png` se zmenšilo z 614 284 na 54 286 B. <!-- fact: Kiran@68f7d956c6 2026-06-12 -->

**Jak smyčka ladění funguje (commit `f9d424309b`, 2026-06-14).** <!-- fact: Kiran@f9d424309b 2026-06-14 -->
1. Počáteční prompt vznikne ze šablony. ComfyUI z něj vygeneruje obrázek, každá iterace má náhodný seed.
2. Hodnotí vizuální model (`VL_MODEL`), tedy jiný model, ne člověk. Dostane obrázek a seznam omezení (ploché pozadí, bez textu, pohled shora, jeden objekt). Vrátí známku 0–10 a seznam `issues` a `suggestions`. Prompt projde při skóre ≥ 8.
3. Když neprojde, instrukční model (`LLM_MODEL`) přepíše prompt podle připomínek.
4. Smyčka končí, když skóre dosáhne prahu (výchozí 8,0), dojde strop (výchozí 4 iterace), selže validátor, nebo selže přepsání.
5. Do YAML se uloží poslední vyzkoušený prompt, ne nejlepší. <!-- fact: Kiran@f9d424309b 2026-06-14 -->

Úryvek `pipeline/internal/prompttune/tune.go` (diff, řádky 2321–2335):

```
+		if out.Passed || i == maxIters {
+			out.Transcript = append(out.Transcript, rec)
+			break
+		}
+
+		next, ex, rerr := bld.Refine(ctx, cur, t, verdict)
+		rec.Refine = &ex
+		out.Transcript = append(out.Transcript, rec)
+		if rerr != nil {
+			logf(opts.Log, "  [tune] refine failed, keeping last image: %v\n", rerr)
+			break
+		}
+		logRefine(opts.Log, cur, next)
+		cur = next
+	}
```

**Pro devítiletého:** Počítač nakreslí obrázek, jiný počítač ho ohodnotí známkou z deseti; když je dost dobrá, hotovo, když ne, zadání se přepíše a kreslí se znovu, nejvýš čtyřikrát.

**Co commit neukazuje.**
- co přesně na skinech vadilo (zpráva je jen „needs polish“),
- jaké známky a prompty loop v praxi vrátil,
- proč je právě 6 snímků správně,
- kdo a kdy výsledek schválil.

**Omezení dumpu.** `m2.txt` má 2538 řádků a končí uprostřed `validator.go`, takže parsování verdiktu (`extractJSON`) není vidět. `m2b.txt` (237 řádků) je úplný.
