# Moment 3: první generátor karet (DuolingoCards)

## Co se stalo
Commit „ai backend for translations and images works“ propojil backend generátoru karet s AI službami pro obrázky a audio. Generátor pro každou kartu volá TTS klienta nad `card.FrontText` a image klienta s promptem z šablony. Výsledky ukládá přes `storage.Save` jako `audio.mp3` a `image.png` a nastaví `card.MediaStatus = "ready"`. <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->

Obrázky jdou přes Gemini API, model Imagen 3 (`imagen-3.0-generate-002`). Při chybě zkouší záložní Imagen 4 (`imagen-4.0-generate-001`, pak `imagen-4.0-fast-generate-001`). <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->

```go
// backend/internal/services/image/imagen.go (po commitu)
func (c *ImagenClient) GenerateImage(prompt string) ([]byte, error) {
	// Try Imagen 3 first, fall back to Imagen 4 if not available
	models := []string{
		"imagen-3.0-generate-002",
		"imagen-4.0-generate-001",
		"imagen-4.0-fast-generate-001",
	}

	var lastErr error
	for _, model := range models {
		data, err := c.tryGenerateWithModel(model, prompt)
		if err == nil {
			return data, nil
		}
		lastErr = err
	}

	return nil, lastErr
}
```
<!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->

## Co commit opravil nebo změnil
- Klíč API už není v URL, posílá se hlavičkou `x-goog-api-key`. <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->
- `main.go` načítá `.env` přes `godotenv`; při chybějícím souboru jen zaloguje poznámku. <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->
- Dříve se chyby TTS, obrázku a uložení tiše zahodily (vnořené `if err == nil`). Teď se logují a každý krok má vlastní větev. <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->
- Přibyly logy průběhu (počet karet, prompt, uložené URL). <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->

## Vstup a výstup
- Vstup: deck (`deck.ID`, `deck.Cards`, `deck.TTSVoiceID`); u karty hlavně `FrontText`, `ID` a text promptu z šablony. <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->
- Výstup: `backend/media/<deck>/<karta>/audio.mp3` a `image.png`; v `decks/japanese-basics.json` přibyly odkazy na média. Commit přidává 10 karet se souborem audio a obrázkem. <!-- fact: DuolingoCards@b6feb049a0 2026-01-25 -->

## Co commit neukazuje
- Překlady: v diffu není žádný překladový kód. Jak vznikaly anglické texty, není vidět.
- Poskytovatele TTS a jeho model: `ttsClient` je v diffu jen jako volání, implementace chybí.
- Obsah šablony promptu a obsah `japanese-basics.json` (diff ukazuje jen počet řádků).
- Implementaci `storage`.
- Test nebo ověření, že obrázky a audio se skutečně vygenerovaly. Commit to nedokládá, jen přidává výsledná média.
