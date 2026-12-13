# Moment 2: kdo je na řadě ve frontě spark-broker

**Co se stalo.** Commit přidal `spark-broker`, frontu úloh pro GPU stroj SPARK, a klient `sparkctl`. Broker běží v řídicí smyčce každých 15 s a po každé události. <!-- fact: AiStack@ceb83634de 2026-10-23 -->

**Pořadí.** Nejdřív rozhoduje priorita. Při shodě vyhrává úloha, která nepotřebuje přepnout profil (přepnutí trvá 2 až 10 min). Potom přichází deadline a nakonec čas zařazení. <!-- fact: AiStack@ceb83634de 2026-10-23 -->

**Okno na vyžádání.** Úloha se `on_behalf_of_user` dostane prioritu 100, není preemptible a nemá heartbeat. Musí nést `user_quote`, tedy doslovná slova uživatele. ComfyUI okno se po 30 min nečinnosti zavírá. <!-- fact: AiStack@ceb83634de 2026-10-23 -->

**Strop projektu.** Projekt si nad svůj strop (výchozí 20, jinak podle `projects` v konfiguraci) prioritu nedá. Úloha jede se stropem a broker se zeptá na Telegramu. Schválení `approve` smí přijít jen na výslovný pokyn uživatele. <!-- fact: AiStack@ceb83634de 2026-10-23 -->

```go
// services/spark-broker/internal/broker/broker.go
func (b *Broker) setPriority(j *Job, want int, now time.Time) {
	limit := b.cat.ProjectMax(j.Project)
	if j.OnBehalfOfUser {
		limit = 100
		if want == 0 {
			want = 100
		}
	}
	if want < 0 {
		want = 0
	}
	if want > 100 {
		want = 100
	}
	j.PendingPriority = 0
	if want > limit {
		j.Priority = limit
		j.PendingPriority = want
		b.note("❓ <b>%s</b> · %s chce prioritu %d, strop projektu je %d.\nSchválit: řekni Claudovi „schval prioritu úlohy %s“. Do té doby jede s %d.",
			esc(j.Project), esc(j.Title), want, limit, j.ID, limit)
		j.event(now, "chce prioritu %d nad strop %d — čeká na uživatele", want, limit)
		return
	}
	j.Priority = want
}
```
<!-- fact: AiStack@ceb83634de 2026-10-23 -->

**Přepnutí a odsun.** Vyšší úloha, která potřebuje jiný profil, odsune běžící úlohy jen tehdy, když všechny mají nižší prioritu a jsou preemptible. Lease dostane 5 min na úklid, run dostane SIGTERM. Neúspěšné přepnutí pozastaví broker, dokud uživatel nepustí `/v1/resume`. Teplota GPU od 87 °C nic nového nespustí. <!-- fact: AiStack@ceb83634de 2026-10-23 -->

**Režimy.** Výchozí `advise` nic nespouští a run úlohy čekají. Režim `control` odmítne start, dokud běží `rag-schedule.timer`, protože dva přepínače naráz byly příčinou incidentu 23. 10. <!-- fact: AiStack@ceb83634de 2026-10-23 -->

**Proč na tom záleží.** Stará pevná okna nahradilo pořadí podle priority a výslovné žádosti uživatele. Stav brokera je JSON a po restartu SPARKu se úlohy s resume vracejí do fronty. <!-- fact: AiStack@ceb83634de 2026-10-23 -->
