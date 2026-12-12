# Moment 3: první den obchodu ol1n.now

**Co se stalo.** Počáteční commit přidal statický „app store“ pro vlastní aplikace: 27 nových souborů, 1107 řádků. <!-- fact: ol1n.now@b6812cc91d 2026-06-29 -->

**Které aplikace.** Šest karet podle `apps/<slug>/meta.md`: DoodlebugsRevival, Kirian, Lexify, MirrorBooth, StreamPoetry, SwypeKids. Pořadí řídí pole `order`, odznak „Doporučeno“ měly Kirian a StreamPoetry. <!-- fact: ol1n.now@b6812cc91d 2026-06-29 -->

**Co návštěvník mohl dělat.** Procházet karty na úvodní stránce („Moje aplikace“), na detailu stáhnout build pro macOS, Windows, Linux nebo Android, prohlédnout screenshoty a přečíst popis. Odkazy do App Store, Google Play a TestFlight byly prázdné, takže se nezobrazily. Skript `assets/js/store.js` jen zvýrazňoval tlačítko odpovídající systému návštěvníka. Screenshoty ani ikony v commitu nejsou, jsou tam jen prázdné složky `.gitkeep`. <!-- fact: ol1n.now@b6812cc91d 2026-06-29 -->

**Jak byl postavený.** Generátor v bash, sed a awk (`scripts/build-site.sh`) skládá HTML do `dist/`, bez externích generátorů. `scripts/fetch-artifacts.sh` přes `gh api` vybere nejnovější asset pro každou platformu a zapíše manifest; binárky se nehostují, tlačítka vedou přímo na GitHub Release. Workflow `deploy.yml` při pushi na `main` publikuje `dist/` na větev `gh-pages` pro GitHub Pages. Doména jde přes Cloudflare Tunnel, jehož výchozí cíl je lokální server, ne Pages. <!-- fact: ol1n.now@b6812cc91d 2026-06-29 -->

Úryvek: `scripts/build-site.sh`, funkce `downloads_html` (beze změny)

```
downloads_html() {
  _slug="$1"; _manifest="$DIST/downloads/$_slug.tsv"; _any=0
  if [ -f "$_manifest" ]; then
    while IFS="$TAB" read -r plat name url mb tag; do
      [ -n "${plat:-}" ] || continue
      case "$plat" in
        macos) l="macOS";; windows) l="Windows";; linux) l="Linux";;
        android) l="Android (APK)";; *) l="$plat";;
      esac
      printf '<a class="dl-btn" href="%s" download>⬇ %s <span class="dl-meta">%s · %s MB</span></a>\n' \
        "$url" "$l" "$tag" "$mb"
      _any=1
    done < "$_manifest"
  fi
  [ "$_any" = 0 ] && printf '<p class="dl-empty">Buildy brzy k dispozici.</p>\n'
  return 0
}
```
<!-- fact: ol1n.now@b6812cc91d 2026-06-29 -->

**Proč na tom záleží.** Je to první den vlastního distribučního kanálu, který obchází Google Play a App Store a odkazuje přímo na releasy.

**Pro devítiletého.** Byl to malý web, kde si lidé mohou stáhnout autorovy hry a aplikace a tlačítko je stáhne přímo z místa, kam je autor nahrál.

**Co commit neukazuje.** Jak web vypadal vizuálně (`assets/css/store.css` není v dumpu rozebraný). Zda `make fetch` na GitHubu něco našel, protože manifesty vznikají až při buildu. Zda workflow `deploy.yml` proběhl a web se opravdu zobrazil. Zda se něco stáhlo.
