# Moment 4: Agenti sami píšou shadery

**Co se stalo.** Commit d0458bbe56 přidal pipeline v LangGraph. StyleArchitect převede popis efektu na JSON specifikaci, RAGRetriever najde podobné úryvky z existujících shaderů, GLSLCoder napíše GLSL, Validator kód zkontroluje a Ranker ho ohodnotí čtyřmi kritérii od 1 do 10. <!-- fact: MirrorBooth@d0458bbe56 2026-04-28 -->

**Modely.** Všichni agenti volají jeden OpenAI-kompatibilní endpoint na serveru SPARK (vLLM), výchozí jméno modelu v `config.py` je `llama3`. Embeddingy dělá `sentence-transformers/all-MiniLM-L6-v2`, databázi tvoří ChromaDB. <!-- fact: MirrorBooth@d0458bbe56 2026-04-28 -->

**Jak se chyba chytí a opraví.** Validator hlídá Flutter kontrakt: vyžaduje `FlutterFragCoord()` a `fragColor`, zakazuje `gl_FragCoord` a `#version`, a pokud je nainstalovaný `glslangValidator`, kontroluje i syntaxi. Při chybě graf vrátí kód do GLSLCoderu spolu s výčtem chyb. Limit `max_retries = 3` znamená nejvýš tři pokusy. <!-- fact: MirrorBooth@d0458bbe56 2026-04-28 -->

```python
# pipeline/graph.py
def _should_retry(state: ShaderGenState) -> str:
    if state["validation_errors"] and state["retry_count"] < settings.max_retries:
        return "retry"
    return "done"
```
<!-- fact: MirrorBooth@d0458bbe56 2026-04-28 -->

**Proč na tom záleží.** Počítač sám zkontroluje, jestli obrázek funguje, a když ne, řekne autorovi, co má opravit, a zkusí to znovu.

**Co commit neukazuje.** Po třech neúspěšných pokusech se shader uloží i s chybami; `run.py` jen vypíše varování. <!-- fact: MirrorBooth@d0458bbe56 2026-04-28 -->
Ranker výsledek do smyčky nevrací, jen ho zapíše do `rank_report.json`. Bez `glslangValidator` se syntaxe nekontroluje a kód projde tiše. Commit neobsahuje žádný běh ani výstup; číslo 62 chunků je jen ve zprávě commitu. Skutečný model a `.env` v něm nejsou, jen `.env.example`. <!-- fact: MirrorBooth@d0458bbe56 2026-04-28 -->
