# Moment 1: Teleport jen na straně ownera (doodlebugs-revival)

## Co se stalo
Commit `4b3728092d` (2025-12-26) je squash větve `claude/phase-1` do `main`. Hra „Doodlebugs Revival“ (Unity, Netcode) měla po přechodu na lokální hru pro dva hráče chybu: po přeletu přes okraj se letoun ve vizuálu „přeletěl“ přes celou obrazovku, protože NetworkTransform interpoloval skok. <!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->

Oprava: `NetworkTransform.Teleport()` a jeho volání jen na vlastníkovi objektu, protože klientská autorita to vyžaduje. Commit také odstraňuje ptáky (Bird.cs, prefab) a přidává engine on/off ve vesmíru (`inSpace`). <!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->

## Zadání a plány
- `Prompts/Claude/01-CLAUDE-plan.md`: analýza, sedm bodů (bullet de-sync, Debug.Log ve FixedUpdate, SendMessage, hardcoded názvy kolizí). Soubor obsahuje jen výstup analýzy, ne odpověď uživatele. <!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->
- `Prompts/Claude/03-CLAUDE-local-desktop-game.md`, sekce „Fixed Network Teleport Interpolation“: „Only owner can call Teleport() with ClientNetworkTransform (client authority).“ <!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->
- `README.md`, záznam 26/12/2025: „network: teleportovat pouze na straně ownera!“ <!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->

## Kód (PlayerController.cs, po změně)
```csharp
    [ClientRpc]
    private void WrapToPositionClientRpc(float targetX)
    {
        // Only owner can teleport (ClientNetworkTransform = client authority)
        if (!IsOwner) return;

        Vector3 newPos = new Vector3(targetX, transform.position.y, 0f);
        networkTransform.Teleport(newPos, transform.rotation, transform.localScale);
    }
```
<!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->

## Co člověk udělal sám (podle commitu)
Zpráva commitu (autor `lioilsources`) obsahuje seznam kroků: „add network Teleporting to avoid interpolation move“, „fix: Exception: Teleporting on non-authoritative side is not allowed!“, „sync local state by NetworkVariable“. <!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->
Záznamy v README (15/12, 22/12, 26/12/2025) jsou psané česky, autor v commitu není uveden. <!-- fact: doodlebugs-revival@4b3728092d 2025-12-26 -->

## Co commit neukazuje
- Kdo a jak zadal prompt, ani jeho znění. Soubory v `Prompts/` jsou výstupy a shrnutí, ne zadání.
- Proč byla zvolena konkrétní priorita (odpověď na výběr bodů v plánu v commitu chybí).
- Jak vypadal test na dvou instancích; commit žádný test neobsahuje.
