# Book2026 build. Quarto comes from .tools/ (local tarball) or PATH.
QUARTO ?= $(shell test -x .tools/quarto/bin/quarto && echo .tools/quarto/bin/quarto || echo quarto)
BH := run/bookharvest

.PHONY: harvest test assets html pdf epub book clean check tier0 scrub lang langs fonts

harvest:
	cd harvest && CGO_ENABLED=0 go build -o ../$(BH) ./cmd/bookharvest

test:
	cd harvest && go vet ./... && go test ./...

# F1a: GitHub Tier 0 (needs REPOS_ROOT in .env). Main session reads only data/raw/_summary.md.
tier0: harvest
	$(BH) tier0

scrub: harvest
	$(BH) scrub

assets: harvest
	$(BH) qr
	$(BH) diary
	$(BH) atlas
	$(BH) stats

html: assets
	cd book && ../$(QUARTO) render --to html

pdf: assets
	cd book && ../$(QUARTO) render --to typst

epub: assets
	cd book && ../$(QUARTO) render --to epub

book: assets scrub
	cd book && ../$(QUARTO) render

clean:
	rm -rf book/_book book/.quarto

EPUBCHECK ?= $(shell ls .tools/epubcheck-*/epubcheck.jar 2>/dev/null | head -1)

# F0 gate: all three formats build and the EPUB validates.
check: test book
	java -jar $(EPUBCHECK) "book/_book/Rok-ohnivého-koně.epub"

# Translated editions (Prompts/10-LOKALIZACE_PLAN.md): make lang L=en, all: make langs.
# Generated parts appear once their inputs exist: the locale catalog for stats,
# editorial/i18n/<L>/atlas.csv for the Atlas. Output: book/_book-<L>/ (the Czech render cleans book/_book/).
LANGS := en de pt-BR ja es fr pl uk vi

lang: assets fonts
	@test -n "$(L)" || { echo "usage: make lang L=en"; exit 1; }
	mkdir -p book/chapters-$(L)
	@if [ -f harvest/internal/locale/catalogs/$(L).json ]; then $(BH) stats -lang $(L); else echo "stats: no $(L) catalog, skipped"; rm -f book/chapters-$(L)/89-rok-v-cislech.qmd; fi
	@if [ -f editorial/i18n/$(L)/atlas.csv ]; then $(BH) atlas -lang $(L); else echo "atlas: no editorial/i18n/$(L)/atlas.csv, skipped"; rm -f book/chapters-$(L)/90-atlas.qmd; fi
	$(BH) i18n check -lang $(L)
	$(BH) i18n profile -lang $(L)
	$(BH) scrub
	cd book && ../$(QUARTO) render --profile $(L)
	java -jar $(EPUBCHECK) book/_book-$(L)/*.epub

langs:
	@for l in $(LANGS); do $(MAKE) lang L=$$l || exit 1; done

# Print fonts the Japanese edition needs (Noto Serif JP, SIL OFL) into .tools/fonts.
NOTO_JP := https://github.com/notofonts/noto-cjk/raw/main/Serif/SubsetOTF/JP
fonts:
	mkdir -p .tools/fonts
	for w in Regular Bold; do test -f .tools/fonts/NotoSerifJP-$$w.otf || curl -fsSL -o .tools/fonts/NotoSerifJP-$$w.otf $(NOTO_JP)/NotoSerifJP-$$w.otf; done
	test -f .tools/fonts/LICENSE-OFL.txt || curl -fsSL -o .tools/fonts/LICENSE-OFL.txt https://raw.githubusercontent.com/notofonts/noto-cjk/main/Serif/LICENSE
