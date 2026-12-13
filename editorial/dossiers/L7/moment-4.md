# Moment 4: z rozhovorů k trénovacím datům

**Co se stalo.** Commit `bb7fcb9d7e` přidal do repa agenttune builder datasetů: z lokálních přepisů Claude Code se staví SFT a DPO soubory pro QLoRA na L40S. Přidáno 13 souborů, 1 289 řádků. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Surové přepisy nikam neodcházejí, ven jde jen `data/out/`. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 -->

**Co se bere.** Epizoda je jedno zadání od člověka a vše, co agent na něm udělal, až do další lidské zprávy. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Povolených je šest nástrojů (read_file, write_file, edit_file, bash, grep, glob). Epizoda s jiným nástrojem, například subagentem nebo MCP, jde celá pryč. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Přerušené a neukončené epizody vypadnou, myšlení (thinking) se zahazuje. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Výsledky nástrojů delší než zhruba 2 000 znaků se zkrátí na začátek a konec. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 -->

**Co se maže.** Domovské cesty se nahradí `~`, svazky `/work`, LAN a veřejné IP `<IP>` (127.0.0.1 zůstává), e-maily `<EMAIL>`, jména `<NAME>`, Apple klíče a team ID, SSH veřejné klíče, URL sessions a řádky s atribucí Claude v commitech. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Epizoda s tajemstvím kdekoli se zahodí celá, nemaskuje se. Tajemstvím jsou tokeny se známým prefixem, JWT, Bearer, přiřazení k `*token*` nebo `*secret*` a hodnoty z lokálních `.env`. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Seznam jmen a `.env` cest žije v gitignorovaném `config.private.json`. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 -->

```python
# data/agentdata/build.py (excerpt)
            msgs = finalize(ep.messages)
            if msgs is None:
                stats["drop_incomplete"] += 1
                continue
            clean, secret = scrub_messages(s, msgs)
            if secret:
                stats["drop_secret"] += 1
                stats[f"secret_{secret}"] += 1
                continue
```
<!-- fact: agenttune@bb7fcb9d7e 2026-11-16 -->

**DPO.** Tři deterministická pravidla (přidání souborů po jménech, žádný force push, žádné `--no-verify`) dělají páry: chosen je skutečný tah, rejected tentýž tah s porušeným pravidlem. Limit je 400 párů na pravidlo a 15 na session. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Odmítnutá volání a česká závěrečná odpověď jdou do kandidátů, které `synth_dpo.py` doplní na L40S; nevalidní odpověď se přeskočí a započítá. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 -->

**Výstup.** `sft.jsonl` a `dpo.jsonl` s eval variantami (zhruba 5 % epizod podle hashe), `dpo_candidates*.jsonl`, `report.json` s počty a `sample/` s přibližně 20 příklady ke kontrole. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 --> Každý řádek nese stejný seznam šesti nástrojů a `arguments` jako JSON string. <!-- fact: agenttune@bb7fcb9d7e 2026-11-16 -->

**Pozor.** Pravidla z vlastních CLAUDE.md se tu mění v trénovací signál. Čištění je ale regexpové a testy běží jen na smyšlených přepisech; na reálných datech úplnost nikdo neověřil.
