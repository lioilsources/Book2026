# Moment 1: první vlastní chatovací appka pro llm-lab

**Co se stalo.** Commit „Initial Flutter chat app for llm-lab" přidal první verzi klienta ve Flutteru, rozhraní ve stylu ChatGPT. <!-- fact: Ol1nLLM@e02c2daea3 2026-04-07 -->

**Co umí.** Streamované odpovědi po kouskách, více konverzací v postranním panelu, ukládání do Hive v zařízení, tmavý motiv, tlačítko pro zastavení generování. <!-- fact: Ol1nLLM@e02c2daea3 2026-04-07 -->

**S kým mluví a jak.** Klient posílá POST na jeden pevně zadaný endpoint kompatibilní s Ollamou (`/api/chat`), model je natvrdo `llm-lab`, s `stream: true`. Autentizaci dělají dvě hlavičky Cloudflare Access; jejich hodnoty se berou z `--dart-define` při buildu, nejsou v kódu. <!-- fact: Ol1nLLM@e02c2daea3 2026-04-07 -->

```dart
// path: lib/services/ollama_service.dart
    final request = http.Request('POST', Uri.parse(_baseUrl));
    request.headers.addAll({
      'Content-Type': 'application/json',
      'CF-Access-Client-Id': _cfId,
      'CF-Access-Client-Secret': _cfSecret,
    });
    request.body = jsonEncode({
      'model': _model,
      'messages': messages.map((m) => m.toOllamaJson()).toList(),
      'stream': true,
    });
```

**Proč to je důležité.** Appka je klient pro jeden vlastní model na jednom endpointu: uživatel si model nevybírá a odpověď jde přímo ze serveru do telefonu v proudu. <!-- fact: Ol1nLLM@e02c2daea3 2026-04-07 -->

**Co chybí.** Výběr modelu (je pevný); chyby se jen logují přes `debugPrint` a uživatel je v UI nevidí; test je jen placeholder (`expect(true, isTrue)`); README je šablona Flutteru. <!-- fact: Ol1nLLM@e02c2daea3 2026-04-07 -->

**Co commit neukazuje.** Jaký model stojí za aliasem `llm-lab`, jak server zpracovává hlavičky Cloudflare Access a jestli appka někdy běžela na reálném zařízení. Commit obsahuje jen kód a konfiguraci.

**Jednou větou pro devítiletého.** Je to vlastní okénko do chatu: napíšeš zprávu a odpověď se objevuje po slovíčkách, jako když někdo píše na druhé straně.
