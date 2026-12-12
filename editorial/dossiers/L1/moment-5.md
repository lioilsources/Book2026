# Moment 5: oblaka na klientovi při přechodu přes okraj

## Co se stalo
Pět commitů v repu doodlebugs-revival během večera 2026-01-03 (časy jsou z commitů a mohou odrážet uložení práce, ne její délku). Dynamická oblaka se po dosažení pravého okraje přesouvala k levému. Commit 2b86b9f4be nese název „fix cloud visibility during teleport from right to left border on client“, takže závada se týkala viditelnosti oblaka na klientovi. <!-- fact: doodlebugs-revival@2b86b9f4be 2026-01-03 -->  Konkrétní příčina v commitech popsána není.

## Pokusy
1. **bd044c15df** (22:56): přesun přes `SetPosition`, přímé nastavení pozice na serveru. <!-- fact: doodlebugs-revival@bd044c15df 2026-01-03 -->
2. **2b86b9f4be** (22:59): `TeleportWithHide`. RPC schová oblako na klientech, přesun, zobrazení po 0,1 s. <!-- fact: doodlebugs-revival@2b86b9f4be 2026-01-03 -->
3. **137b90c26e** (23:02): „fix visibility sync race“. Čekání 0,15 s před přesunem i po něm. <!-- fact: doodlebugs-revival@137b90c26e 2026-01-03 -->
4. **737ecbe7aa** (23:06): „different approach“. Skrytí, přesun a zobrazení přesunuto do `TeleportClientRpc` na klientech, zobrazení po dvou snímcích. <!-- fact: doodlebugs-revival@737ecbe7aa 2026-01-03 -->
5. **38ea220440** (23:12): „use the same teleport patern as for plane“. RPC i korutiny se ruší a volá se `NetworkTransform.Teleport`. <!-- fact: doodlebugs-revival@38ea220440 2026-01-03 -->

## Proč je poslední jiný
Poslední commit nahrazuje ruční skrytí a přesun teleportem `NetworkTransform`. Komentář v kódu říká, že teleport přeskakuje interpolaci „same as PlayerController“. Commit message mluví o „plane“. Kód PlayerControlleru ani letadla v těchto commitech není, takže to, proč tento vzor funguje, z nich nevyplývá.

## Před a po (Cloud.cs)
Před (137b90c26e):
```csharp
    public void TeleportWithHide(Vector3 newPosition)
    {
        if (!IsServer) return;
        StartCoroutine(TeleportSequence(newPosition));
    }
    ...
        SetVisibilityClientRpc(false);
        yield return new WaitForSeconds(0.15f);
        transform.position = newPosition;
        yield return new WaitForSeconds(0.15f);
        SetVisibilityClientRpc(true);
```
Po (38ea220440):
```csharp
        if (!IsServer) return;

        // Use NetworkTransform.Teleport to skip interpolation (same as PlayerController)
        if (_networkTransform != null)
        {
            _networkTransform.Teleport(newPosition, transform.rotation, transform.localScale);
        }
```

## Co commity neukazují
- Zda byla závada opravena. Žádný z pěti commitů nemá test, záznam ze hry ani navazující commit; poslední je 38ea220440.
- Skutečnou příčinu. Název 137b90c26e („sync race“) je domněnka autora, nic ji nedokládá.
- Zda vzor z letadla na oblaka opravdu sedí.
