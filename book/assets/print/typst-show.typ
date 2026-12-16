#import "@preview/orange-book:0.7.1": book, part, chapter, appendices

// Book2026: D8 trim size 170 x 240 mm (copied from Quarto orange-book partial; only this block added).
#show: book.with(
  width: 170mm,
  height: 240mm,
  margin: (inside: 20mm, outside: 16mm, top: 20mm, bottom: 18mm),
$if(title)$
  title: [$title$],
$endif$
$if(subtitle)$
  subtitle: [$subtitle$],
$endif$
$if(by-author)$
  author: "$for(by-author)$$it.name.literal$$sep$, $endfor$",
$endif$
$if(date)$
  date: "$date$",
$endif$
$if(lang)$
  lang: "$lang$",
$endif$
  main-color: brand-color.at("primary", default: blue),
  logo: {
    let logo-info = brand-logo.at("medium", default: none)
    if logo-info != none { image(logo-info.path, alt: logo-info.at("alt", default: none)) }
  },
$if(toc-depth)$
  outline-depth: $toc-depth$,
$endif$
$if(lof)$
$if(crossref.lof-title)$
  list-of-figure-title: "$crossref.lof-title$",
$else$
$if(quarto.language.crossref-lof-title)$
  list-of-figure-title: "$quarto.language.crossref-lof-title$",
$endif$
$endif$
$endif$
$if(lot)$
$if(crossref.lot-title)$
  list-of-table-title: "$crossref.lot-title$",
$else$
$if(quarto.language.crossref-lot-title)$
  list-of-table-title: "$quarto.language.crossref-lot-title$",
$endif$
$endif$
$endif$
$if(quarto.language.crossref-ch-prefix)$
  supplement-chapter: "$quarto.language.crossref-ch-prefix$",
$endif$
$if(margin-geometry)$
  padded-heading-number: false,
$endif$
)

$if(margin-geometry)$
// Configure marginalia page geometry for book context
// Geometry computed by Quarto's meta.lua filter (typstGeometryFromPaperWidth)
// IMPORTANT: This must come AFTER book.with() to override the book format's margin settings
#import "@preview/marginalia:0.3.1" as marginalia

#show: marginalia.setup.with(
  inner: (
    far: $margin-geometry.inner.far$,
    width: $margin-geometry.inner.width$,
    sep: $margin-geometry.inner.separation$,
  ),
  outer: (
    far: $margin-geometry.outer.far$,
    width: $margin-geometry.outer.width$,
    sep: $margin-geometry.outer.separation$,
  ),
  top: $if(margin.top)$$margin.top$$else$1.25in$endif$,
  bottom: $if(margin.bottom)$$margin.bottom$$else$1.25in$endif$,
  // CRITICAL: Enable book mode for recto/verso awareness
  book: true,
  clearance: $margin-geometry.clearance$,
)
$endif$

// Book2026: running header override. orange-book prints the last numbered
// chapter ("Kapitola 8.") on unnumbered chapters such as the Atlas and the
// appendices; same layout, but unnumbered headings show only their title.
#set page(header: context {
  set text(size: 11pt)
  let page-number = counter(page).at(here()).first()
  let h1s = query(heading.where(level: 1))
  if h1s.any(it => it.location().page() == page-number) or state("part-change", false).at(here()) {
    return
  }
  let before1 = query(selector(heading.where(level: 1)).before(here()))
  if before1 == () { return }
  let ch = before1.last()
  let nums = counter(heading).at(here())
  if calc.odd(page-number) {
    let before2 = query(selector(heading.where(level: 2)).before(here()))
    if before2 == () { return }
    let sec = before2.last()
    if sec.location().page() < ch.location().page() { return }
    let label = if ch.numbering == none or sec.numbering == none { sec.body } else if nums.len() > 1 {
      numbering("1.1", ..nums.slice(0, 2)) + " " + sec.body
    } else { sec.body }
    box(width: 100%, inset: (bottom: 5pt), stroke: (bottom: 0.5pt))[#label #h(1fr) #page-number]
  } else {
    if ch.numbering != none and nums.first() == 0 { return }
    let label = if ch.numbering == none { ch.body } else {
      ch.supplement + " " + str(nums.first()) + ". " + ch.body
    }
    box(width: 100%, inset: (bottom: 5pt), stroke: (bottom: 0.5pt))[
      #set par(justify: false)
      #grid(columns: (auto, 1fr), align: (left + horizon, right + horizon), column-gutter: 0.3em,
        [#page-number], text(weight: "bold")[#label])
    ]
  }
})
