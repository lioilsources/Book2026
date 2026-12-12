# Moment 4: dva hostitelé v jedné síti

**Co se stalo.** Dvě instance hry DoodlebugsRevival, spuštěné ve stejnou chvíli na jednom WiFi, po pevném timeoutu hledání obě přešly do role hostitele. Hráči tak skončili ve dvou oddělených lobby. Commit `doodlebugs-revival@3b1b72365b` to opravil; změněné 4 soubory, 126 řádků přidáno, 12 odebráno. <!-- fact: doodlebugs-revival@3b1b72365b 2026-07-06 -->

**Oprava, část 1: rozptýlení timeoutu.** Každá instance dostala 0 až 2 s náhodný posun timeoutu, odvozený z jejího `InstanceId`, aby se nevzdaly současně. <!-- fact: doodlebugs-revival@3b1b72365b 2026-07-06 -->

**Oprava, část 2: hostitel poslouchá.** Hostitel s prázdnou lobby dál poslouchá broadcast. Když uslyší konkurenčního hostitele, instance s větším `instanceId` ustoupí: vypne svůj server a připojí se jako klient k tomu druhému. Změna je v `ConnectionManager.cs`, konkrétně v `HandleHostConflict`. <!-- fact: doodlebugs-revival@3b1b72365b 2026-07-06 -->

Úryvek: `Assets/Doodlebugs/Scripts/Network/ConnectionManager.cs`, metoda `HandleHostConflict` (nová)

```
        private void HandleHostConflict(DiscoveryData data)
        {
            if (_yieldingHost) return;
            if (_discovery == null || string.IsNullOrEmpty(data.instanceId)) return;

            // Someone already joined us - we keep the lobby, the other host yields.
            if (NetworkManager.Singleton.ConnectedClientsIds.Count > 1) return;

            if (string.CompareOrdinal(_discovery.LocalInstanceId, data.instanceId) <= 0)
            {
                return; // We win the tie-break; the competing host will yield.
            }

            Debug.Log($"[ConnectionManager] Competing host detected at {data.hostAddress} - yielding (our lobby is empty)");
```
<!-- fact: doodlebugs-revival@3b1b72365b 2026-07-06 -->

**Oprava, část 3: nativní P2P.** `DeferredBecomeClient` už nespustí druhého klienta, pokud mezi tím došlo k jiné volbě role, a `Stop()` zruší čekající předání. <!-- fact: doodlebugs-revival@3b1b72365b 2026-07-06 -->

**Proč na tom záleží.** Hra v síti musí mít jednoho hostitele. Druhá lobby na stejném WiFi znamenala, že hráči se navzájem neviděli.

**Pro devítiletého.** Dvě hry si řekly, že nikoho nenašly, a tak se obě staly šéfem; teď ten s větším číslem poslechne a jde za tím druhým.

**Co commit neukazuje.** Jestli se problém reprodukoval na reálných zařízeních a jestli oprava na nich drží. Zda je `GetHashCode()` stabilní mezi spuštěními (commit píše „deterministic“, ale to nedokládá). Proč se 0,7 s čekání v `FinishHostYield` hodí právě takto dlouho. Commit také nenese obsah logů, z nichž byl problém zjištěn.
