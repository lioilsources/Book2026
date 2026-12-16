-- ol1n-blocks: custom book blocks (KNIHA_PLAN §4.3, §5.2) rendered per format.
--   ::: {.play slug="…" mode="page"} web: link to the game page, for games without a web build
--   ::: {.play slug="…"}            web: button that loads the game; print: screenshot + QR; e-ink: screenshot + link
--   ::: {.video id="…" frames="a,b"} web: embedded player; print: frame strip + QR; e-ink: frame strip + link
--   ::: {.hood}                     developer lane ("Pod kapotou"), snake icon, solid frame
--   ::: {.unlock skill="…" tool="…"} badge
--   ::: {.mission stars="2"}        kids lane, Ananas icon, dashed frame
--   ::: {.diary data="name" from="…" to="…"} heatmap strip from assets/diary/<name>.svg
-- Lanes differ by icon and frame style, never by colour alone (e-ink is grey).
-- Every printed link goes through olin.now/k/<id> from play/links.csv (§5.6).

local SHORT = "https://olin.now/k/"
local links -- ref -> row, loaded lazily

local function fmt()
  if FORMAT:match("epub") then return "epub" end
  if FORMAT:match("typst") then return "print" end
  if FORMAT:match("html") then return "web" end
  return "other"
end

local function project_dir()
  if quarto.project and quarto.project.directory then return quarto.project.directory end
  return "."
end

-- Image paths are relative to the chapter file; chapters live one level below the book root.
local function asset(rel)
  local input = quarto.doc.input_file or ""
  local dir = input:match("^(.*)/[^/]*$") or "."
  if dir == project_dir() then return "assets/" .. rel end
  return "../assets/" .. rel
end

local function read_file(path)
  local f = io.open(path, "r")
  if not f then return nil end
  local s = f:read("a")
  f:close()
  return s
end

local function load_links()
  if links then return links end
  links = {}
  local text = read_file(project_dir() .. "/../play/links.csv")
  if not text then
    quarto.log.warning("ol1n-blocks: play/links.csv not found")
    return links
  end
  local header
  for line in text:gmatch("[^\r\n]+") do
    if not line:match("^%s*#") then
      local cols = {}
      for c in (line .. ","):gmatch("([^,]*),") do cols[#cols + 1] = c end
      if not header then
        header = {}
        for i, h in ipairs(cols) do header[h] = i end
      else
        local row = { id = cols[header.id], kind = cols[header.kind], ref = cols[header.ref], target = cols[header.target] }
        links[row.kind .. ":" .. row.ref] = row
      end
    end
  end
  return links
end

local function link_for(kind, ref)
  local row = load_links()[kind .. ":" .. ref]
  if not row then
    quarto.log.warning("ol1n-blocks: no links.csv row for " .. kind .. ":" .. ref)
    return nil
  end
  return row
end

local function img(path, attrs, alt)
  return pandoc.Image(alt or "", path, "", pandoc.Attr("", {}, attrs or {}))
end

-- QR (>= 20 mm, §5.3) next to its short address.
local function qr_para(row)
  local short = SHORT .. row.id
  return pandoc.Para({
    img(asset("qr/" .. row.id .. ".svg"), { { "width", "22mm" } }, "QR " .. short),
    pandoc.Space(),
    pandoc.Code((short:gsub("^https://", ""))),
  })
end

local function short_link_para(label, row)
  local short = SHORT .. row.id
  return pandoc.Para({ pandoc.Str(label), pandoc.Space(), pandoc.Link((short:gsub("^https://", "")), short) })
end

local STYLE = {
  hood = { title = "Pod kapotou", icon = "icons/snake.svg", stroke = "1.4pt + rgb(\"#333\")", css = "ol1n-hood" },
  mission = { title = "Mise pro tebe", icon = "icons/ananas.svg", stroke = "(paint: rgb(\"#333\"), thickness: 1.4pt, dash: \"dashed\")", css = "ol1n-mission" },
  unlock = { title = "Odemčeno", icon = "icons/badge.svg", stroke = "(paint: rgb(\"#333\"), thickness: 1pt, dash: \"dotted\")", css = "ol1n-unlock" },
  play = { title = "Zahraj si", icon = "icons/play.svg", stroke = "0.6pt + rgb(\"#888\")", css = "ol1n-play" },
  video = { title = "Podívej se", icon = "icons/video.svg", stroke = "0.6pt + rgb(\"#888\")", css = "ol1n-video" },
  diary = { title = "Deník", icon = "icons/diary.svg", stroke = "none", css = "ol1n-diary" },
}

local function header(kind, extra)
  local s = STYLE[kind]
  local inl = { img(asset(s.icon), { { "height", "5mm" } }, ""), pandoc.Space(), pandoc.Strong(s.title) }
  if extra then
    inl[#inl + 1] = pandoc.Space()
    inl[#inl + 1] = pandoc.Str(extra)
  end
  return pandoc.Para(inl)
end

-- Wrap blocks in a framed box for the current format.
local function frame(kind, blocks, extra)
  local s = STYLE[kind]
  -- Only the developer box may span pages; small boxes must not orphan their header.
  local breakable = kind == "hood" and "true" or "false"
  local f = fmt()
  local body = pandoc.List({ header(kind, extra) })
  body:extend(blocks)
  if f == "print" then
    local out = pandoc.List({ pandoc.RawBlock("typst",
      "#block(width: 100%, breakable: " .. breakable .. ", inset: 8pt, radius: 3pt, stroke: " .. s.stroke .. ")[") })
    out:extend(body)
    out:insert(pandoc.RawBlock("typst", "]"))
    return out
  end
  return pandoc.List({ pandoc.Div(body, pandoc.Attr("", { "ol1n-box", s.css })) })
end

local function stars(n)
  n = tonumber(n) or 1
  return string.rep("★", n) .. string.rep("☆", 3 - n)
end

local handlers = {}

function handlers.play(div)
  local slug = div.attributes.slug or ""
  local row = link_for("play", slug)
  local shot = div.attributes.shot or ("play/" .. slug .. ".svg")
  local f = fmt()
  local blocks = pandoc.List({})
  if f == "web" and div.attributes.mode == "page" then
    -- No web build yet: link to the game's page instead of pretending it runs here.
    if row then blocks:insert(pandoc.Para({ pandoc.Link("Otevřít stránku hry", row.target) })) end
    blocks:insert(pandoc.Para({ img(asset(shot), { { "width", "60%" } }, "Snímek hry " .. slug) }))
  elseif f == "web" then
    local target = row and row.target or "#"
    blocks:insert(pandoc.RawBlock("html",
      '<div class="ol1n-play-stage" data-src="' .. target .. '">' ..
      '<button class="ol1n-play-btn" type="button" onclick="ol1nPlay(this)">▶ Spustit v prohlížeči</button></div>'))
    blocks:insert(pandoc.Para({ img(asset(shot), { { "width", "60%" } }, "Snímek hry " .. slug) }))
  else
    blocks:insert(pandoc.Para({ img(asset(shot), { { "width", "60%" } }, "Snímek hry " .. slug) }))
    if row then blocks:insert(f == "print" and qr_para(row) or short_link_para("Zahraj si:", row)) end
  end
  blocks:extend(div.content)
  return frame("play", blocks)
end

function handlers.video(div)
  -- `id="…"` is parsed by Pandoc as the element identifier, not as an attribute.
  local id = div.attributes.id or div.identifier or ""
  div.identifier = ""
  local row = link_for("video", id)
  local f = fmt()
  local blocks = pandoc.List({})
  if f == "web" then
    blocks:insert(pandoc.RawBlock("html",
      '<div class="ol1n-video-embed"><iframe src="https://www.youtube-nocookie.com/embed/' .. id ..
      '" title="Video" loading="lazy" allowfullscreen></iframe></div>'))
  else
    local strip = pandoc.List({})
    for fr in (div.attributes.frames or ""):gmatch("[^,%s]+") do
      strip:insert(img(asset(fr), { { "width", "30%" } }, "Snímek z videa"))
      strip:insert(pandoc.Space())
    end
    blocks:insert(pandoc.Para(strip))
    if row then blocks:insert(f == "print" and qr_para(row) or short_link_para("Video:", row)) end
  end
  blocks:extend(div.content)
  return frame("video", blocks)
end

function handlers.hood(div)
  local f = fmt()
  if f == "epub" or f == "print" then
    div:walk({ CodeBlock = function(cb)
      for line in cb.text:gmatch("[^\n]+") do
        if utf8.len(line) and utf8.len(line) > 60 then
          quarto.log.warning("ol1n-blocks: code line > 60 chars in .hood (e-ink): " .. line:sub(1, 40) .. "…")
        end
      end
    end })
  end
  if f == "web" then
    local out = pandoc.List({ pandoc.RawBlock("html",
      '<details class="ol1n-box ol1n-hood"><summary><img src="' .. asset(STYLE.hood.icon) ..
      '" alt="" class="ol1n-icon"> <strong>Pod kapotou</strong></summary>') })
    out:extend(div.content)
    out:insert(pandoc.RawBlock("html", "</details>"))
    return out
  end
  return frame("hood", div.content)
end

function handlers.unlock(div)
  local skill, tool = div.attributes.skill, div.attributes.tool
  local inl = pandoc.List({})
  if skill then inl:extend({ pandoc.Str("Dovednost:"), pandoc.Space(), pandoc.Strong(skill) }) end
  if skill and tool then inl:extend({ pandoc.Str(" · ") }) end
  if tool then inl:extend({ pandoc.Str("Nástroj:"), pandoc.Space(), pandoc.Code(tool) }) end
  local blocks = pandoc.List({ pandoc.Para(inl) })
  blocks:extend(div.content)
  return frame("unlock", blocks)
end

function handlers.mission(div)
  local s = stars(div.attributes.stars)
  local blocks = pandoc.List({})
  if fmt() == "web" then
    blocks:insert(pandoc.RawBlock("html",
      '<label class="ol1n-done"><input type="checkbox" onchange="ol1nMission(this)"> splněno</label>'))
  end
  blocks:extend(div.content)
  return frame("mission", blocks, s)
end

-- Atlas card (generated by bookharvest atlas). Print: text left, QR (>= 20 mm, §5.3) right,
-- kept on one page. Web and e-ink: text and a short link.
function handlers.atlas(div)
  local blocks = pandoc.List(div.content)
  local ref = div.attributes.ref
  local row = ref and link_for("play", ref) or nil
  if fmt() ~= "print" then
    if row then blocks:insert(short_link_para("Vyzkoušej:", row)) end
    return pandoc.Div(blocks, pandoc.Attr("", { "ol1n-atlas" }))
  end
  if not row then
    local out = pandoc.List({ pandoc.RawBlock("typst", "#block(width: 100%, breakable: false, below: 1.1em)[") })
    out:extend(blocks)
    out:insert(pandoc.RawBlock("typst", "]"))
    return out
  end
  local short = SHORT .. row.id
  blocks:insert(pandoc.Para({ pandoc.Code((short:gsub("^https://", ""))) }))
  local out = pandoc.List({ pandoc.RawBlock("typst",
    "#block(width: 100%, breakable: false, below: 1.1em)[#grid(columns: (1fr, 20mm), column-gutter: 4mm, align: (left + top, right + top), [") })
  out:extend(blocks)
  out:insert(pandoc.RawBlock("typst", "], ["))
  out:insert(pandoc.Para({ img(asset("qr/" .. row.id .. ".svg"), { { "width", "20mm" } }, "QR " .. short) }))
  out:insert(pandoc.RawBlock("typst", "])]"))
  return out
end

function handlers.diary(div)
  local name = div.attributes.data or ""
  local svg_rel = "diary/" .. name .. ".svg"
  local blocks = pandoc.List({})
  local meta = pandoc.List({})
  if div.attributes.from then meta:insert(pandoc.Str(div.attributes.from .. " → " .. (div.attributes.to or ""))) end
  if div.attributes.commits then
    meta:extend({ pandoc.Str(" · "), pandoc.Str(div.attributes.commits .. " commitů") })
  end
  if #meta > 0 then blocks:insert(pandoc.Para(meta)) end
  if fmt() == "web" then
    -- Inline SVG keeps <title> tooltips working (hover = interactive heatmap).
    local svg = read_file(project_dir() .. "/assets/" .. svg_rel)
    if svg then
      blocks:insert(pandoc.RawBlock("html", '<div class="ol1n-diary-strip">' .. svg .. "</div>"))
    else
      quarto.log.warning("ol1n-blocks: missing " .. svg_rel .. " (run bookharvest diary)")
    end
  else
    -- full="true": a whole-year strip is wider than the text block at 18 mm height.
    local size = div.attributes.full and { "width", "100%" } or { "height", "18mm" }
    blocks:insert(pandoc.Para({ img(asset(svg_rel), { size }, "Proužek aktivity") }))
  end
  blocks:extend(div.content)
  return frame("diary", blocks)
end

-- Pandoc's Typst writer turns the Czech closing quote “ into ", which Typst then sets as
-- an opening „. Write it as an explicit escape instead.
local function czech_quotes(el)
  if fmt() ~= "print" or not el.text:find("“", 1, true) then return nil end
  local out, pos = pandoc.List({}), 1
  while true do
    local a, b = el.text:find("“", pos, true)
    if not a then break end
    if a > pos then out:insert(pandoc.Str(el.text:sub(pos, a - 1))) end
    out:insert(pandoc.RawInline("typst", "\\u{201C}"))
    pos = b + 1
  end
  if pos <= #el.text then out:insert(pandoc.Str(el.text:sub(pos))) end
  return out
end

return {
  {
    Div = function(div)
      for _, cls in ipairs(div.classes) do
        local h = handlers[cls]
        if h then return h(div) end
      end
    end,
  },
  { Str = czech_quotes },
}
