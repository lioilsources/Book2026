# Rok ohnivého koně

Kniha-deník o roce s Claude Code, od Vánoc 2025 do Vánoc 2026. V dubnu 2026 k němu přibyl NVIDIA DGX Spark. Je pro vývojáře i pro děti. Z jednoho zdroje vzniká tištěné PDF, EPUB pro čtečky a web na olin.now/kniha.

Plán je v [`Prompts/00-KNIHA_PLAN.md`](Prompts/00-KNIHA_PLAN.md) a stav v [`STATUS.md`](STATUS.md).

## Jak sestavit

Potřebuješ Go a Javu. Quarto a epubcheck se stáhnou do `.tools/`:

```
mkdir -p .tools && cd .tools
gh release download v1.11.9 -R quarto-dev/quarto-cli -p 'quarto-1.11.9-macos.tar.gz'
mkdir quarto && tar xzf quarto-1.11.9-macos.tar.gz -C quarto
gh release download v5.4.0 -R w3c/epubcheck -p 'epubcheck-5.4.0.zip' && unzip epubcheck-5.4.0.zip
cd .. && make check
```

Výstupy jsou v `book/_book/`: `index.html`, `Rok-ohnivého-koně.pdf` a `Rok-ohnivého-koně.epub`.
