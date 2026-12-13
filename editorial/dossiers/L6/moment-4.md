# Moment 4: co smí promo robot zveřejnit sám

**Co se stalo.** Commit 3a8ea1b47e přidal repo PromoClown: agent na GPU stroji navrhuje promo posty, ale nic nejde ven, dokud člověk neschválí přesný text v Telegramu. <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->

**Co smí agent sám.** Číst stav, vytvářet drafty (`promo posts draft`) a hlásit zmínky a recenze. Schvalovat, upravovat, zamítat a označit příspěvek jako publikovaný smí jen admin token; agent token dostane 403. <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->

**Co musí schválit člověk.** Každý post, a to přes samostatného approval bota v Telegramu, který odpovídá jen allowlistu uživatelů v soukromém chatu. <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->

**Jak schvalování funguje.**
- Každá úprava zvýší `revision`. Tlačítko nese revizi, kterou člověk viděl; `ok 12` schválí jen tu revizi, jiná je odmítnuta. <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->
- Příkazy: `ok 12`, `ok 12 at <čas>`, `edit 12 <text>`, `no 12`, `retry 12`, `done 12 <url>` (Reddit odpověď odeslaná ručně). <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->
- Po schválení publisher založí naplánovaný post v Postizu, každých 5 minut a hned po „ok“. <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->

**Pravidla, která draft hlídá.** Limity platforem, zakázaná tvrzení, duplicita textu za 30 dní, max 1 post na platformu za den, max 1 post projektu na platformu za týden, okno 09:00–20:00. Agentův porušující draft dostane 422 s výčtem problémů; člověk při editaci dostane jen varování. <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->

**Odchylka od plánu.** Plán (`Prompts/00-OPENCLAW_PROMO_PLAN.md`) říká: agent nikdy nepublikuje bez schválení konkrétního textu. Plán počítal s jedním botem a skillem, který `approve` zakáže. Implementace to vynucuje tokeny, používá dva boty a publisher je uvnitř promo-api. <!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->

**Co dump neukazuje.** Diff `internal/api` a `internal/approvals` v dumpu chybí. Vynucení tedy doložuje jen popis v CLAUDE.md a README, ne přečtený kód.

**Kód:** role tokenů se kontroluje už při startu (`cmd/promo-api/main.go`):

```go
	// Two different, long tokens: the whole approval model rests on the agent
	// never holding the admin one.
	if len(c.agentToken) < 32 || len(c.adminToken) < 32 {
		bad("PROMO_AGENT_TOKEN and PROMO_ADMIN_TOKEN must both be set, at least 32 characters (openssl rand -hex 32)")
	} else if c.agentToken == c.adminToken {
		bad("PROMO_AGENT_TOKEN and PROMO_ADMIN_TOKEN must differ")
	}
```
<!-- fact: PromoClown@3a8ea1b47e 2026-09-11 -->
