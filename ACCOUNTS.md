# ACCOUNTS.md — inventura účtů pro knihu

Stav k 2026-12-11 (F0). Zdroj: KNIHA_PLAN §3.1. Ol1n 2026-12-11 potvrdil, že další účty ho nenapadají; nové doplňovat jen z dat.

Pravidla (D11, §3.1):

- Exporty dělá Ol1n sám oficiální cestou a ukládá je do `data/inbox/<zdroj>/` (mimo git).
- Agent nedostává hesla. API tokeny jen z prostředí (`.env`), nikdy do repa.
- Zprávy jiných lidí se nezařazují, jen počítají (`privacy: third-party`). Soukromá repa se nezmiňují vůbec (D4).

Třídy soukromí: **public** veřejné, **own** vlastní neveřejné, **3p** třetí strany (jen počty).

## Přehled

| # | Zdroj (`source`) | Role v knize | Export | Soukromí | Priorita | Stav |
|---|---|---|---|---|---|---|
| 1 | `discord` — server Ol1n.dev | Provozní deník: deploye, vydání, changelogy | Kanály bota: API tokenem bota z jeho nasazení (bez čekání na balíček). Osobní zprávy: balíček dat účtu | kanály bota own; ostatní 3p | P1 | Balíček zpracován 2026-12-12 (`ingest -source discord`). Kanály bota: chybí token |
| 2 | `telegram` — PromoClown, vlastní kanály | Deník průšvihů: co selhalo, kdy se zasahovalo ručně | Telegram Desktop → Nastavení → Pokročilé → Exportovat data z Telegramu, formát JSON; jen vlastní kanály a chaty s boty | own; cizí chaty ven | P1 | **Udělat (Ol1n)** |
| 3 | `youtube` — @OlíVořechovský | Delší dema | Google Takeout (jen YouTube) + `yt-dlp --flat-playlist --dump-json` na veřejný kanál | public | P2 | Takeout vyžádán 2026-12-11, odkaz přijde e-mailem |
| 4 | `tiktok` — @lioilsocial | Jak to vypadalo navenek; snímky + QR | Aplikace → Nastavení → Účet → Stáhnout data, JSON; originály videí z PromoHubu | public | P2 | Vyžádáno 2026-12-11, hotovo na kartě „Stáhnout data“ |
| 5 | `appstore` — App Store Connect | Vydání, zamítnutí, recenze, čísla | Data, která už sbírá StoreMetrics; doplnit Sales and Trends report (CSV). Zamítnutí z e-mailů (#12) | own; čísla podle D5 | P3 | Ověřit při adaptéru, co StoreMetrics má |
| 6 | `play` — Google Play Console | Totéž pro Android | StoreMetrics + měsíční reporty z Cloud Storage bucketu konzole (CSV) | own; čísla podle D5 | P3 | Ověřit při adaptéru |
| 7 | `steam` — Kirian (hra) | Vydaná hra: stránka, vydání, recenze | Veřejná data obchodu + Steamworks → reporty prodejů a wishlistů (CSV) | public / own (D5) | P3 | **Udělat (Ol1n)**: stáhnout CSV ze Steamworks |
| 8 | `steam` — Ol1n hráč | Co hrál, když co stavěl | Steam Web API `GetOwnedGames` (klíč z prostředí) | own | P4 | Čeká na adaptér |
| 9 | `cloudflare` | Mapa domény v čase | API token jen pro čtení: zóny, DNS (`created_on`), tunely, Pages/Workers nasazení; audit log ověřit, jak daleko sahá | own; IP, ID tunelů a účtu nikdy do `book/` | P4 | **Udělat (Ol1n)**: read-only token do `.env` (`CF_API_TOKEN`) |
| 10 | `nintendo` | Rodokmen inspirace | Historie nákupů z webu účtu; hodiny z profilu konzole. Export neexistuje → ručně `data/inbox/nintendo/games.csv` (hra, datum koupě, hodiny) | own | P5 | **Udělat (Ol1n)**, smí počkat |
| 11 | `claude-code` — transkripty | Jak se mluví s agentem | Lokální `~/.claude/projects/**/*.jsonl`; jen zprávy uživatele | own | P2 | Na MacBooku 504 souborů, nejstarší 2026-10. Starší chybí, viz níže |
| 12 | `mail` — štítek obchody/účtenky | Data byrokracie a nákladů | Ruční export jednoho štítku (Takeout → Gmail jen se štítkem, nebo .eml) | own | P4 | **Udělat (Ol1n)** |
| 13 | `claude-chat` — aplikace Claude | Zrod nápadů: první prompt o projektu | claude.ai → Settings → Privacy → Export data (zip s `conversations.json`); bereme jen Ol1novy zprávy | own | P2 | Zpracováno 2026-12-12 (252 konverzací); odkazy exportu jsou jednorázové, stahuje Ol1n. Pozor: export paměti (#14) není export konverzací |
| 14 | `claude-memory` | Rejstřík projektů, aliasy | Hotovo: `data/inbox/claude-memory/` (export + `aliases.yaml`) | own; soubory o lidech a kariéře ne | P1 | ✅ uloženo 2026-12-11 |
| 15 | `grafana` — telemetrie Sparku | Pohled stroje: GPU, pády, migrace | Prometheus `query_range` → CSV, nebo CSV z panelu | own | P4 | Čeká na adaptér; zjistit retenci |
| 16 | `photo` — fotky z mobilu | Fyzický svět | Ruční výběr ~50 fotek do `data/inbox/photo/` | own; lidé se souhlasem | P5 | **Udělat (Ol1n)**, před F4 |
| 17 | Další (X, Roblox, e-shop, generované obrázky) | Doplní data | Podle nálezů | — | — | Nic dalšího nehlášeno |

## Co má Ol1n udělat teď (žádosti o exporty)

Balíčky chodí hodiny až dny, proto hned:

1. **Claude (aplikace)**: claude.ai → Settings → Privacy → Export data. Zip do `data/inbox/claude-chat/`.
2. **Telegram**: Telegram Desktop → Export, JSON, jen vlastní kanály a boti. Do `data/inbox/telegram/`.
3. **Steamworks**: CSV prodejů a wishlistů Kirianu do `data/inbox/steam/`.
4. **Cloudflare**: API token jen pro čtení (Zone:Read, DNS:Read, Cloudflare Tunnel:Read, Account Settings:Read, Pages/Workers:Read) do `.env` jako `CF_API_TOKEN`.
5. **E-mail**: export štítku s obchody a účtenkami do `data/inbox/mail/`.
6. Až dorazí: Takeout (YouTube), TikTok, Discord → do `data/inbox/<zdroj>/`.

Nintendo a fotky smí počkat do F4.

## Transkripty Claude Code

Na tomhle Macu zbyly jen sessions od 2026-10 (504 souborů). Starší Claude Code smazal podle `cleanupPeriodDays`. Na MacBooku je od 2026-12-11 `cleanupPeriodDays: 3650`, takže se tu už nemaže. Na M2 a SPARKu stejné nastavení zatím chybí. Zbylé sessions je třeba hledat na ostatních strojích (M2, SPARK) a sesbírat je dřív, než se smažou.
