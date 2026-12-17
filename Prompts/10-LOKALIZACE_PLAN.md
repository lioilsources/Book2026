# Lokalizace knihy (plán, 2026-12-17)

Zadání Ol1na: angličtina, němčina, brazilská portugalština, japonština, španělština, francouzština, polština, ukrajinština, vietnamština.

## 1. Jazyky a kódy

| Kód | Jazyk | Pracovní název | Poznámka |
|---|---|---|---|
| `cs` | čeština | Rok ohnivého koně · Nekonečný vibe | zdroj |
| `en` | angličtina | Year of the Fire Horse · Endless Vibe | most pro kontrolu ostatních jazyků |
| `de` | němčina | Das Jahr des Feuerpferdes · Endloser Vibe | |
| `pt-BR` | brazilská portugalština | O Ano do Cavalo de Fogo · Vibe sem fim | |
| `ja` | japonština | 丙午の一年 · 終わらないバイブ | 2026 je rok 丙午 (hinoeuma); název ověřit s rodilým mluvčím. Tisk potřebuje písmo CJK |
| `es` | španělština | El año del caballo de fuego · Vibe sin fin | neutrální španělština |
| `fr` | francouzština | L'année du cheval de feu · Vibe sans fin | |
| `pl` | polština | Rok Ognistego Konia · Nieskończony vibe | |
| `uk` | ukrajinština | Рік Вогняного Коня · Нескінченний вайб | |
| `vi` | vietnamština | Năm Bính Ngọ · Vibe bất tận | 2026 je rok Bính Ngọ |

## 2. Zásady

- **Překládá se až zmrazená čeština.** Každý překlad nese `source-sha` (hash českého souboru); `bookharvest i18n check` hlásí zastaralé překlady.
- **Co se nepřekládá:** kód v `.hood`, názvy rep a appek, commit zprávy citované doslova (zůstávají v originále, překlad v závorce), značky `<!-- fact: … -->`, atributy bloků, odkazy a QR.
- **Generované části** (Atlas, Rok v číslech, popisky bloků) se nepřekládají modelem: `bookharvest atlas|stats -lang <kód>` je skládá z přeložených řetězců. Věty Atlasu: `editorial/i18n/<kód>/atlas.csv` (repo,line), skupiny `editorial/i18n/<kód>/groups.csv`.
- **Termíny** v `editorial/i18n/termbase.csv`: jeden sloupec na jazyk, stejný překlad v celé knize. Slovníček se překládá z něj.
- **Styl platí dál:** dětský pruh ≤ 20 slov na větu i v překladu, žádný hype, pocity jen z rozhovoru. Překlad nesmí nic přidat ani vysvětlit navíc.
- **Soukromí:** `scrub` běží nad každým jazykem; překladový model dostává jen text kapitoly, ne data.
- **QR:** všechny jazyky sdílejí `olin.now/k/<id>`; jazyk cílové stránky řeší web později (F7).

## 3. Struktura

- `book/_quarto.yml` společný základ, `profile: default: cs`.
- `book/_quarto-<kód>.yml`: jazyk, název, seznam kapitol, `output-dir: _book-<kód>`.
- Přeložené kapitoly v `book/chapters-<kód>/` se stejnými jmény souborů jako v `book/chapters/` (ne `book/<kód>/`: Quarto by `lang: en` přepsal na cestu ke složce `en`).
- Build: `make lang L=en`, všechny `make langs`. Výstup `book/_book-<kód>/` (český build čistí `book/_book/`).

## 4. Postup (fáze L0–L4)

| Fáze | Co | Brána |
|---|---|---|
| L0 | Infrastruktura: profily, popisky bloků, `-lang` v atlas/stats, termbase, `i18n check` | Prázdná anglická kniha se sestaví ve všech třech formátech |
| L1 | Pilot: L1 + Atlas do angličtiny, jeden čtenář-model v roli dítěte a jeden vývojář | Ol1n schválí tón anglického pilotu |
| L2 | Celá kniha do angličtiny | `i18n check` zelený, scrub čistý |
| L3 | Ostatních 8 jazyků z češtiny (angličtina jen jako kontrola) | `i18n check` zelený; u ja a vi tisk s písmy |
| L4 | Kontrola rodilým mluvčím aspoň u ukázky každého jazyka; metadata pro obchody | podle §5.7 hlavního plánu |

## 5. Obchody podle jazyka (ověřeno 2026-12-17)

KDP: en, de, es, fr, pt, ja jako e-kniha i tisk; pl a uk jen tisk; vi vůbec. Apple Books, Google Play Books a Kobo berou všechny jazyky.
