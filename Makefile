# Book2026 build. Quarto comes from .tools/ (local tarball) or PATH.
QUARTO ?= $(shell test -x .tools/quarto/bin/quarto && echo .tools/quarto/bin/quarto || echo quarto)
BH := run/bookharvest

.PHONY: harvest test assets html pdf epub book clean check

harvest:
	cd harvest && CGO_ENABLED=0 go build -o ../$(BH) ./cmd/bookharvest

test:
	cd harvest && go vet ./... && go test ./...

assets: harvest
	$(BH) qr
	$(BH) diary

html: assets
	cd book && ../$(QUARTO) render --to html

pdf: assets
	cd book && ../$(QUARTO) render --to typst

epub: assets
	cd book && ../$(QUARTO) render --to epub

book: assets
	cd book && ../$(QUARTO) render

clean:
	rm -rf book/_book book/.quarto

EPUBCHECK ?= $(shell ls .tools/epubcheck-*/epubcheck.jar 2>/dev/null | head -1)

# F0 gate: all three formats build and the EPUB validates.
check: test book
	java -jar $(EPUBCHECK) "book/_book/Rok-ohnivého-koně.epub"
