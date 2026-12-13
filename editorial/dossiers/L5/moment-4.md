# Moment 4: jak se plánuje vibe coding s dětmi

## Co se stalo
Repo `pico8-hollow-vibe` vzniklo jako scaffold dvouhodinové session. Dospělý živě „vajbí“ s Claude Code a promítá, děti hrají na retro handheldech a přinášejí nápady. Session 1 má pět bloků (pohyb a kamera, dash a wall-jump, boj, nebezpečí a smrt, atmosféra); každý blok je jeden commit a jeden push na hardware. <!-- fact: pico8-hollow-vibe@0463dc49dc 2026-08-14 -->

Role jsou jasně rozdělené: děti nekódí, hrají, testují a odpovědi na úvodní otázku („Co dělá takovou hru cool?“) se stávají vajbícími prompty. <!-- fact: pico8-hollow-vibe@0463dc49dc 2026-08-14 -->

Synchronizace běží přes skript `scripts/push_to_carts.sh`, který paralelně kopíruje cart přes scp na handheldy z lokálního `targets.conf` (gitignored). Příprava (SSH, ověřená cesta, USB jako záloha) se dělá předem, ne živě. <!-- fact: pico8-hollow-vibe@0463dc49dc 2026-08-14 -->

```bash
# scripts/push_to_carts.sh (excerpt)
  echo "-> ${name}: nahrávám ${cart} na ${dest} ..."
  scp "${ssh_opts[@]}" "$cart" "$dest" >/tmp/push_to_carts_"${name}".log 2>&1 &
  pids+=("$!")
  names+=("$name")
done < "$targets_file"
```
<!-- fact: pico8-hollow-vibe@0463dc49dc 2026-08-14 -->

## Session 2
Follow-up plán v commitu `ac7e4ab` ze stejného dne navazuje tématy bossové, zbraně a hudba: recap a hlasování dětí, pět bloků (zbraně, boss aréna, boss fáze 1, fáze 2 „enraged“, hudba a zvuky), závěrečný společný boss fight. Backlog ze Session 1 se má podle dětských nápadů přetřídit. <!-- fact: pico8-hollow-vibe@ac7e4ab 2026-08-14 -->

## Proč to má váhu
Smyčka „vajb → push na HW → děti hrají → feedback → další blok“ dělá z dětí zpětnou vazbu, která řídí další krok. Plán přitom počítá s rizikem: dvě cesty přenosu (síť a USB) a předtest před první session, ne před dětmi. <!-- fact: pico8-hollow-vibe@0463dc49dc 2026-08-14 -->
