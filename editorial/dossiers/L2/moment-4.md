# Moment 4: pozadí, které jde rozbít (L2)

**Co se stalo.** Commit doodlebugs-revival@db67eb474c nahradil `PolygonCollider2D` u popředí mřížkou dlaždic. Každý sprite se rozsekal na čtverce `tilePixelSize = 100` px; každá dlaždice má vlastní `SpriteRenderer`, `BoxCollider2D` a skript `ForegroundTile`. Hodnota je serializované pole, takže jde měnit v editoru. <!-- fact: doodlebugs-revival@db67eb474c 2026-03-13 -->

**Co se stane při zásahu.** Pokud trigger zachytí objekt s tagem `Bullet`, zničí se jen ta jedna dlaždice. <!-- fact: doodlebugs-revival@db67eb474c 2026-03-13 -->

```csharp
// Assets/Doodlebugs/Scripts/ForegroundTile.cs
public class ForegroundTile : MonoBehaviour
{
    void OnTriggerEnter2D(Collider2D other)
    {
        if (other.gameObject.CompareTag("Bullet"))
            Destroy(gameObject);
    }
}
```
<!-- fact: doodlebugs-revival@db67eb474c 2026-03-13 -->

**Obnova.** Při posunu popředí (wrap) se dlaždice zničí a postaví znovu, takže díra zmizí. Plán odhaduje asi 170 objektů a obnovu zhruba každých 20 s; jde o odhad, ne měření. <!-- fact: doodlebugs-revival@db67eb474c 2026-03-13 -->

**Stejná díra u všech hráčů.** Commit síť nepoužívá. Plán počítá s tím, že se `OnTriggerEnter2D` spustí lokálně na každém klientovi, a připouští, že se pozice střely mírně liší, takže různí klienti mohou zničit sousední dlaždici. Plán to označuje za přijatelné. Shodu tedy commit nezaručuje. <!-- fact: doodlebugs-revival@db67eb474c 2026-03-13 -->

**Pro devítiletého.** Pozadí je složené z malých čtverečků a když do jednoho střelíš, zmizí jen ten jeden.

**Co commit neukazuje.**
- Žádný test ani měření v editoru; ověření je v plánu jen jako nesplněné kroky.
- Skutečný počet objektů a dopad obnovy na hru.
- Zda se nesoulad mezi klienty v praxi objevil.
- Obsah změn v `.meta` souborech (diff ukazuje jen počet řádků; plán popisuje `isReadable` 0→1). <!-- fact: doodlebugs-revival@db67eb474c 2026-03-13 -->
