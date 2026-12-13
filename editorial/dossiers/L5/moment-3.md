# Moment 3: 12měřená benchmark matice (video-stack)

Commit `24dd6e5317` z 2026-08-01 přidal workflow knihovnu a benchmark: tři workflow × rozlišení × délka, 12 běhů, všechny bez chyby. <!-- fact: video-stack@24dd6e5317 2026-08-01 -->

**Co se měřilo.** Čas od zadání po hotový klip, včetně načtení modelů z disku (každý běh znovu, report uvádí 30–60 s režie). Peak paměti 83,6–90,8 GB z 121 GB. Stack vLLM (~35 GB) zůstal rezidentní a OOM nebyl. <!-- fact: video-stack@24dd6e5317 2026-08-01 -->

| Workflow | 832×480/33f | 832×480/81f | 1280×704/33f | 1280×704/81f |
|---|---|---|---|---|
| t2v_draft_5b (30 kroků) | 215 s | 336 s | 290 s | 711 s |
| t2v_final_14b_lightning (4 kroky) | 135 s | 285 s | 255 s | 780 s |
| i2v_final_14b_lightning (4 kroky) | 155 s | 290 s | 266 s | 806 s |

<!-- fact: video-stack@24dd6e5317 2026-08-01 -->

**Co to ukázalo.** Report tvrdí, že „draft" 5B je pomalejší než „final" 14B Lightning. Data to potvrzují ve třech ze čtyř konfigurací. Výjimkou je 1280×704/81f, kde 5B vyšel rychleji (711 s oproti 780 s). Doporučení „14B Lightning jako default" tedy platí pro 480p a 720p/33f, ne bez výhrad. <!-- fact: video-stack@24dd6e5317 2026-08-01 -->

Časy: 5sekundový klip (81f, 480p) zabere necelých 5 minut (285 s), 720p/81f asi 13 minut. I2V je o 5 až 26 s dražší než T2V; report uvádí přibližně 15 s. <!-- fact: video-stack@24dd6e5317 2026-08-01 -->

**Proč to záleží.** Výsledek určuje výchozí nastavení pro iterace: report doporučuje 480p s následným `upscale_interp`. Otevřené zůstává několik bodů. `camera_control` čeká na checkpoint Tier D a prompt enhancement i RIFE checkpoint nejsou ověřené. <!-- fact: video-stack@24dd6e5317 2026-08-01 -->

**Slabina důkazu.** Každá buňka matice má jeden běh, takže rozptyl časů není znám. `matrix.log` je prázdný. První řádek TSV je zapsán ručně, protože skript kombinaci 14B/832×480/33f přeskakuje. <!-- fact: video-stack@24dd6e5317 2026-08-01 -->
