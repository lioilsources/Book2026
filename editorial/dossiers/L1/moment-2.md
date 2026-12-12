# Moment 2: rychlost letadla a hudba motoru

## Co se stalo
Commit přidal skript `EngineAudio`, který mění výšku tónu (pitch) smyčky motoru podle rychlosti letadla. <!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 --> Hlasitost se nemění, mění se jen pitch. Tempo (BPM) v kódu není; je to záměr z plánu. <!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 -->

## Pro devítiletého
Motor hraje krátkou písničku pořád dokola. Čím rychleji letadlo letí, tím rychleji písnička hraje, jako když přetočíš gramofon na vyšší rychlost. Při rychlosti 2 je výška 0,83, při rychlosti 20 je 1,33. Když motor vypadne, písnička se zpomalí na 0,5. Změna trvá 0,3 sekundy, takže přechod je plynulý. <!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 -->

## Pro vývojáře
- Výpočet: `speedPercent = (speed - 2) / 18`, pak `Mathf.Lerp(0.83, 1.33, t)`, cíl se vyhlazuje `Mathf.SmoothDamp` s `pitchSmoothTime = 0.3`. <!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 -->
- `speed` a `engineOff` jsou jen nové read-only accessory v `PlayerController` (+4 řádky). <!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 -->
- Plán počítá s klipy na 120 BPM a tabulkou ~100/120/160 BPM. Kód žádnou tabulku nemá: je to lineární interpolace bez pásma s pitch 1,0. Při rychlosti 5,6 dá kód 0,93, ne 1,0. <!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 -->

Výňatek z `Assets/Doodlebugs/Scripts/EngineAudio.cs` (řádky 74–88 diffu):

```csharp
        // Determine target pitch
        if (engineOff)
        {
            _targetPitch = engineOffPitch;
        }
        else
        {
            float speedPercent = (speed - 2f) / 18f;
            _targetPitch = Mathf.Lerp(minPitch, maxPitch, speedPercent);
        }

        // Smooth transition
        _currentPitch = Mathf.SmoothDamp(_currentPitch, _targetPitch,
            ref _pitchVelocity, pitchSmoothTime);
        _audioSource.pitch = _currentPitch;
```
<!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 -->

## Co commit neukazuje
- Jak se počítá `speed` a `engineOff` v `PlayerController`; jsou tam jen accessory.
- Tempo a obsah WAV souborů `engine_host.wav` a `engine_client.wav`. Jsou binární, mají shodně 707 186 B; délka ani BPM v diffu nejsou. Tvrzení 120 BPM je jen v plánu. <!-- fact: doodlebugs-revival@2c8ea9df8e 2026-01-01 -->
- Hlasitost a to, zda rychlost v praxi dosahuje jen 2–20. Mimo tento rozsah pitch zůstane na krajní hodnotě, `Mathf.Lerp` omezuje `t` na 0–1.
- Obsah `PlaneHolder.prefab` (117 řádků, v dumpu nevidět) a zda jsou komponenty správně zapojené.
- Jakýkoli poslech nebo test výsledku.
