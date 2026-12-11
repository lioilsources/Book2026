# BUDGET.md — tokeny

Pravidlo 4 v KNIHA_PLAN §8: před pilotem a po něm odečíst `/usage` a zapsat sem. Fáze, která překročí dvojnásobek odhadu, se zastaví a ohlásí.

| Datum | Fáze | Odhad | `/usage` před | `/usage` po | Poznámka |
|---|---|---|---|---|---|
| 2026-12-11 | F0 | 1 krátká session | — | — | Bez měření; v F0 se surová data nečetla |
| 2026-12-11 | F1a | 1 kódovací session (~800 ř. Go) | — | — | ~1 900 ř. Go včetně testů; surová data se v hlavní session nečetla (jen `_summary.md`, `d4_review.md` a pár řádků při ladění scrubu) |
| 2026-12-11 | F2 | pilot + plný běh | — | — | Předplatné: Haiku pilot 115k/42k, týdny 50× Haiku. Lokálně (L40S, Qwen3.6): pilot 91k/20k, plný běh 720k/218k tokenů. Sonnet eskalace 0 |
