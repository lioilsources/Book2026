# Moment 2: první verze domácí AI platformy (ai-stack)

**Co se stalo.** Commit „Initial implementation of ai-stack" založil tři moduly nad projektem llm-stack a Go gateway před nimi. <!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->

**Z čeho se skládá.**
- **LLM modul:** dva vLLM servery (`lab` a `dev`) a LiteLLM jako gateway kompatibilní s OpenAI. <!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->
- **Modely LLM:** `llm-lab` = `openai/gpt-oss-120b`, `llm-dev` = `Gemma-4-31B-IT-NVFP4`. <!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->
- **Obrázky:** FLUX.1-dev pro text→obraz a Qwen-Image-Edit-2511 pro úpravu obrazu, obě přes FastAPI. Poznámka v compose uvádí ~78 GB GPU paměti pro oba. <!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->
- **OCR:** Qwen2.5-VL-7B-Instruct přes FastAPI, endpoint `/v1/ocr`, čte text včetně rukopisu. <!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->
- **Gateway:** Go bez externích knihoven; směruje požadavky, řeší CORS, identifikátory požadavků a logy, a SSE proudění zapíná okamžitým vyprázdněním bufferu. <!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->

**Proč brána před tím vším.** Gateway je jedna adresa a podle cesty posílá požadavky buď do LLM, nebo do obrazového API, nebo do OCR. Směrování je vidět v kódu:

```go
// path: gateway/cmd/gateway/main.go
	// Image generation (text2img) and editing (img2img)
	mux.Handle("/v1/images/", imageProxy)

	// OCR
	mux.Handle("/v1/ocr", ocrProxy)
	mux.Handle("/v1/ocr/", ocrProxy)

	// LLM — OpenAI-compatible: /v1/chat/completions, /v1/completions, /v1/models, …
	mux.Handle("/v1/", llmProxy)
	mux.Handle("/", llmProxy)
```
<!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->

**Co commit neukazuje.** Proč je LiteLLM mezi gateway a vLLM, a ne přímo vLLM; commit to nezdůvodňuje. V commitu není žádná autentizace v gateway ani žádný test a měření latence. <!-- fact: AiStack@1fb4bb3aa9 2026-05-19 -->

**Jednou větou pro devítiletého.** Brána je jako recepční v hotelu: každý dotaz ukáže na správné oddělení, jedno pro psaní textu, jedno pro obrázky, jedno pro čtení textu z fotek.
