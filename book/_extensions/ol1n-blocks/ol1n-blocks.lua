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

-- UI labels per book language (meta `lang`, set by the Quarto profile). Keys missing in a
-- language fall back to Czech, the source edition. Prompts/10-LOKALIZACE_PLAN.md.
local UI = {
  cs = { hood = "Pod kapotou", mission = "Mise pro tebe", unlock = "Odemčeno", play = "Zahraj si", video = "Podívej se", diary = "Deník",
    skill = "Dovednost:", tool = "Nástroj:", try = "Vyzkoušej:", play_link = "Zahraj si:", video_link = "Video:",
    open_page = "Otevřít stránku hry", run = "▶ Spustit v prohlížeči", shot = "Snímek hry", frame = "Snímek z videa",
    strip = "Proužek aktivity", commits = "commitů", done = "splněno" },
  en = { hood = "Under the hood", mission = "Your mission", unlock = "Unlocked", play = "Play it", video = "Watch", diary = "Diary",
    skill = "Skill:", tool = "Tool:", try = "Try it:", play_link = "Play:", video_link = "Video:",
    open_page = "Open the game page", run = "▶ Run in the browser", shot = "Screenshot of", frame = "Video frame",
    strip = "Activity strip", commits = "commits", done = "done" },
  de = { hood = "Unter der Haube", mission = "Deine Mission", unlock = "Freigeschaltet", play = "Spiel es", video = "Schau mal", diary = "Tagebuch",
    skill = "Fähigkeit:", tool = "Werkzeug:", try = "Ausprobieren:", play_link = "Spielen:", video_link = "Video:",
    open_page = "Spielseite öffnen", run = "▶ Im Browser starten", shot = "Screenshot von", frame = "Standbild aus dem Video",
    strip = "Aktivitätsstreifen", commits = "Commits", done = "erledigt" },
  ["pt-BR"] = { hood = "Por dentro", mission = "Sua missão", unlock = "Desbloqueado", play = "Jogue", video = "Assista", diary = "Diário",
    skill = "Habilidade:", tool = "Ferramenta:", try = "Experimente:", play_link = "Jogue:", video_link = "Vídeo:",
    open_page = "Abrir a página do jogo", run = "▶ Rodar no navegador", shot = "Captura de", frame = "Quadro do vídeo",
    strip = "Faixa de atividade", commits = "commits", done = "feito" },
  ja = { hood = "ボンネットの中", mission = "きみのミッション", unlock = "アンロック", play = "あそんでみよう", video = "見てみよう", diary = "日記",
    skill = "スキル：", tool = "ツール：", try = "ためしてみよう：", play_link = "あそぶ：", video_link = "動画：",
    open_page = "ゲームのページを開く", run = "▶ ブラウザで起動", shot = "スクリーンショット：", frame = "動画のひとコマ",
    strip = "活動のしま模様", commits = "コミット", done = "できた" },
  es = { hood = "Bajo el capó", mission = "Tu misión", unlock = "Desbloqueado", play = "Juega", video = "Mira", diary = "Diario",
    skill = "Habilidad:", tool = "Herramienta:", try = "Pruébalo:", play_link = "Juega:", video_link = "Vídeo:",
    open_page = "Abrir la página del juego", run = "▶ Ejecutar en el navegador", shot = "Captura de", frame = "Fotograma del vídeo",
    strip = "Franja de actividad", commits = "commits", done = "hecho" },
  fr = { hood = "Sous le capot", mission = "Ta mission", unlock = "Débloqué", play = "Joue", video = "Regarde", diary = "Journal",
    skill = "Compétence :", tool = "Outil :", try = "Essaie :", play_link = "Joue :", video_link = "Vidéo :",
    open_page = "Ouvrir la page du jeu", run = "▶ Lancer dans le navigateur", shot = "Capture de", frame = "Image de la vidéo",
    strip = "Bande d'activité", commits = "commits", done = "fait" },
  pl = { hood = "Pod maską", mission = "Twoja misja", unlock = "Odblokowane", play = "Zagraj", video = "Zobacz", diary = "Dziennik",
    skill = "Umiejętność:", tool = "Narzędzie:", try = "Wypróbuj:", play_link = "Zagraj:", video_link = "Wideo:",
    open_page = "Otwórz stronę gry", run = "▶ Uruchom w przeglądarce", shot = "Zrzut ekranu", frame = "Kadr z wideo",
    strip = "Pasek aktywności", commits = "commitów", done = "zrobione" },
  uk = { hood = "Під капотом", mission = "Твоя місія", unlock = "Відкрито", play = "Зіграй", video = "Подивись", diary = "Щоденник",
    skill = "Навичка:", tool = "Інструмент:", try = "Спробуй:", play_link = "Зіграй:", video_link = "Відео:",
    open_page = "Відкрити сторінку гри", run = "▶ Запустити в браузері", shot = "Знімок гри", frame = "Кадр із відео",
    strip = "Смужка активності", commits = "комітів", done = "виконано" },
  vi = { hood = "Bên trong", mission = "Nhiệm vụ của bạn", unlock = "Đã mở khóa", play = "Chơi thử", video = "Xem", diary = "Nhật ký",
    skill = "Kỹ năng:", tool = "Công cụ:", try = "Thử ngay:", play_link = "Chơi:", video_link = "Video:",
    open_page = "Mở trang trò chơi", run = "▶ Chạy trong trình duyệt", shot = "Ảnh chụp", frame = "Khung hình từ video",
    strip = "Dải hoạt động", commits = "commit", done = "xong" },
}
local book_lang = "cs"

local function t(key)
  local l = UI[book_lang] or UI.cs
  return l[key] or UI.cs[key]
end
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
  hood = { icon = "icons/snake.svg", stroke = "1.4pt + rgb(\"#333\")", css = "ol1n-hood" },
  mission = { icon = "icons/ananas.svg", stroke = "(paint: rgb(\"#333\"), thickness: 1.4pt, dash: \"dashed\")", css = "ol1n-mission" },
  unlock = { icon = "icons/badge.svg", stroke = "(paint: rgb(\"#333\"), thickness: 1pt, dash: \"dotted\")", css = "ol1n-unlock" },
  play = { icon = "icons/play.svg", stroke = "0.6pt + rgb(\"#888\")", css = "ol1n-play" },
  video = { icon = "icons/video.svg", stroke = "0.6pt + rgb(\"#888\")", css = "ol1n-video" },
  diary = { icon = "icons/diary.svg", stroke = "none", css = "ol1n-diary" },
}

local function header(kind, extra)
  local s = STYLE[kind]
  local inl = { img(asset(s.icon), { { "height", "5mm" } }, ""), pandoc.Space(), pandoc.Strong(t(kind)) }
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
    if row then blocks:insert(pandoc.Para({ pandoc.Link(t("open_page"), row.target) })) end
    blocks:insert(pandoc.Para({ img(asset(shot), { { "width", "60%" } }, t("shot") .. " " .. slug) }))
  elseif f == "web" then
    local target = row and row.target or "#"
    blocks:insert(pandoc.RawBlock("html",
      '<div class="ol1n-play-stage" data-src="' .. target .. '">' ..
      '<button class="ol1n-play-btn" type="button" onclick="ol1nPlay(this)">' .. t("run") .. '</button></div>'))
    blocks:insert(pandoc.Para({ img(asset(shot), { { "width", "60%" } }, t("shot") .. " " .. slug) }))
  else
    blocks:insert(pandoc.Para({ img(asset(shot), { { "width", "60%" } }, t("shot") .. " " .. slug) }))
    if row then blocks:insert(f == "print" and qr_para(row) or short_link_para(t("play_link"), row)) end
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
      strip:insert(img(asset(fr), { { "width", "30%" } }, t("frame")))
      strip:insert(pandoc.Space())
    end
    blocks:insert(pandoc.Para(strip))
    if row then blocks:insert(f == "print" and qr_para(row) or short_link_para(t("video_link"), row)) end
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
      '" alt="" class="ol1n-icon"> <strong>' .. t("hood") .. '</strong></summary>') })
    out:extend(div.content)
    out:insert(pandoc.RawBlock("html", "</details>"))
    return out
  end
  return frame("hood", div.content)
end

function handlers.unlock(div)
  local skill, tool = div.attributes.skill, div.attributes.tool
  local inl = pandoc.List({})
  if skill then inl:extend({ pandoc.Str(t("skill")), pandoc.Space(), pandoc.Strong(skill) }) end
  if skill and tool then inl:extend({ pandoc.Str(" · ") }) end
  if tool then inl:extend({ pandoc.Str(t("tool")), pandoc.Space(), pandoc.Code(tool) }) end
  local blocks = pandoc.List({ pandoc.Para(inl) })
  blocks:extend(div.content)
  return frame("unlock", blocks)
end

function handlers.mission(div)
  local s = stars(div.attributes.stars)
  local blocks = pandoc.List({})
  if fmt() == "web" then
    blocks:insert(pandoc.RawBlock("html",
      '<label class="ol1n-done"><input type="checkbox" onchange="ol1nMission(this)"> ' .. t("done") .. '</label>'))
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
    if row then blocks:insert(short_link_para(t("try"), row)) end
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
    meta:extend({ pandoc.Str(" · "), pandoc.Str(div.attributes.commits .. " " .. t("commits")) })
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
    blocks:insert(pandoc.Para({ img(asset(svg_rel), { size }, t("strip")) }))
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
  { Meta = function(m)
      if m.lang then book_lang = pandoc.utils.stringify(m.lang) end
    end },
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
