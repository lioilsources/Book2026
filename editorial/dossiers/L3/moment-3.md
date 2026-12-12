# Moment 3: Trellis2 bez flash_attn na SPARKu

**Co se stalo.** Commit 525f265a62 upravil plugin ComfyUI-Trellis2, aby běžel ve venv bez `flash_attn` a `xformers`. Výchozí backend se přepnul z `flash_attn` na PyTorch `sdpa`, přibyl automatický výběr backendu, větev `sdpa` pro okenní attention a shimy pro chybějící funkce `cumesh` a `o_voxel`. <!-- fact: ComfyUI-Custom-SPARK@525f265a62 2026-04-19 -->

Chyba byla `ModuleNotFoundError: No module named 'flash_attn'` a `DINOv3ViTModel` měl volat `self.model.model.layer`. <!-- fact: ComfyUI-Custom-SPARK@525f265a62 2026-04-19 -->

Změna výchozího backendu v UI (`custom_nodes/ComfyUI-Trellis2/nodes.py`):

```python
-                "backend": (["flash_attn","xformers","sdpa","flash_attn_3"],{"default":"flash_attn"}),
+                "backend": (["sdpa","flash_attn","xformers","flash_attn_3"],{"default":"sdpa"}),
```
<!-- fact: ComfyUI-Custom-SPARK@525f265a62 2026-04-19 -->

**Proč hotové balíčky nefungovaly.** Dokumentace v 90fb34eb uvádí, že ve venv chybí `flash_attn`, `xformers`, `tiled_flexible_dual_grid_to_mesh` a tři funkce v `cumesh.remeshing`. Proč je nešlo doinstalovat, dumpy neuvádějí. <!-- fact: ComfyUI-Custom-SPARK@90fb34eb 2026-04-19 -->

**Cena.** Commit neuvádí čas ani peníze. Známý kompromis je v dokumentaci: shim pro `tiled_flexible_dual_grid_to_mesh` ignoruje `tile_size`, takže se mesh zpracuje najednou a paměť GPU je vyšší. <!-- fact: ComfyUI-Custom-SPARK@90fb34eb 2026-04-19 -->

**Proč na tom záleží.** Program chtěl speciální nástroj, který v krabici nebyl, tak mu dali obyčejný, který tam byl, a přepsali, kde ho má hledat.

**Co commit neukazuje.** Dumpy nezmiňují DGX Spark ani typ hardwaru. Nejsou v nich cena, časy ani měření rychlosti okenního `sdpa`, které se zpracovává ve smyčce okno po okně.
