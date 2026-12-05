package pages

import (
	"fmt"
	"math"
	"strconv"
)

// The /design-language page documents the brand for this site and for the
// projects that borrow it (typsting documents, the CRM). The colour tokens
// below must match :root in public/styles.css; a test keeps them in step.

type colorToken struct {
	Name, Hex, Role, Use string
}

var designColors = []colorToken{
	{"carbon", "#1c1c16", "Ink", "Text, every border, dark surfaces (blog, footer, code, terminal mock-ups), primary buttons."},
	{"stock", "#f0ede4", "Page", "The default page background and alternate sections. Also the fill behind grid-paper stages."},
	{"paper", "#faf7ee", "Raised surface", "Cards, windows, the hero, the article reading area. Anything that sits on the page."},
	{"blue", "#3d56e7", "Accent · Erik acts", "Eyebrow squares, offset shadows, links in articles, progress, “automatski” tags, anything I do."},
	{"gold", "#d9c952", "Highlight · client acts", "The highlighter behind key words, tags for what the client does, accents on dark surfaces."},
	{"muted", "#55554e", "Secondary text", "Supporting copy under headings, captions, inactive options, form labels."},
	{"rule", "#bcb9af", "Hairline", "Dividers inside a bordered box, inactive progress bars, the grid-paper lines (at 35%)."},
}

// Values that appear in styles.css without a token, so they are not invented again.
type extraColor struct {
	Value, Use string
}

var designExtraColors = []extraColor{
	{"#ffffff", "Text and ticks on blue."},
	{"#7b8efb", "The slash in the logo. Logo only."},
	{"#ceccc1", "Muted text on carbon (also #cbc9bd in the blog intro)."},
	{"#76766e", "Borders on carbon."},
	{"#4a4a42", "Divider inside the terminal mock-up."},
	{"rgb(188 185 175 / 35%)", "Grid-paper lines, 20 × 20 px."},
	{"rgb(240 237 228 / 97%)", "Sticky header background."},
	{"rgb(255 255 255 / 12%)", "Grid-paper lines on blue."},
}

type contrastPair struct {
	FG, BG, Note string
}

var designContrast = []contrastPair{
	{"carbon", "stock", "Body text"},
	{"carbon", "paper", "Body text on cards"},
	{"muted", "stock", "Secondary text"},
	{"muted", "paper", "Secondary text on cards"},
	{"blue", "paper", "Links, mono labels"},
	{"#ffffff", "blue", "Tags and buttons on blue"},
	{"carbon", "gold", "Tags on gold, highlighted words"},
	{"paper", "carbon", "Text on dark surfaces"},
	{"gold", "carbon", "Accents on dark surfaces"},
	{"rule", "paper", "Decoration only, never text"},
}

func (p contrastPair) Ratio() float64 {
	return contrastRatio(designHex(p.FG), designHex(p.BG))
}

func (p contrastPair) RatioText() string {
	return strconv.FormatFloat(math.Floor(p.Ratio()*10)/10, 'f', 1, 64) + " : 1"
}

// Verdict follows WCAG 2.2: 4.5 for body text, 3 for large text and UI parts.
func (p contrastPair) Verdict() string {
	switch r := p.Ratio(); {
	case r >= 7:
		return "AAA"
	case r >= 4.5:
		return "AA"
	case r >= 3:
		return "Large text / UI"
	default:
		return "Not for text"
	}
}

// Swatch is the class that paints a token's colour (see design-language.css).
func (p contrastPair) Swatch(token string) string {
	if token == "#ffffff" {
		return "dl-bg-white"
	}
	return "dl-bg-" + token
}

func designHex(token string) string {
	if token[0] == '#' {
		return token
	}
	for _, c := range designColors {
		if c.Name == token {
			return c.Hex
		}
	}
	panic("unknown colour token " + token)
}

func hexRGB(hex string) (r, g, b int) {
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		panic(err)
	}
	return int(v >> 16 & 0xff), int(v >> 8 & 0xff), int(v & 0xff)
}

func rgbText(hex string) string {
	r, g, b := hexRGB(hex)
	return fmt.Sprintf("%d %d %d", r, g, b)
}

func luminance(hex string) float64 {
	r, g, b := hexRGB(hex)
	channel := func(c int) float64 {
		v := float64(c) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
}

func contrastRatio(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

type typeStyle struct {
	Name, Sample, Class, Spec, Use string
}

var designType = []typeStyle{
	{"Display", "Software i automatizacija", "dl-t-display", "Space Grotesk 700 · clamp(48px, 6vw, 82px) / 1.04 · −0.035em", "One per page: the homepage hero."},
	{"Heading 1", "Kako radim", "dl-t-h1", "700 · clamp(38px, 5vw, 66px) / 1.07 · −0.035em", "Section headings, page titles."},
	{"Heading 2", "Jednostavna rješenja", "dl-t-h2", "700 · 25–32px / 1.12 · −0.03em", "Card titles, answers, sub-sections."},
	{"Heading 3", "Fiksna cijena, dogovorena unaprijed", "dl-t-h3", "600–700 · 19–23px / 1.2 · −0.02em", "Small titles, FAQ questions, list items in bold."},
	{"Price", "2.000–8.000 €", "dl-t-price", "700 · clamp(32px, 3.2vw, 42px) / 1.05 · −0.035em", "Big numbers: prices, stats. Unit in <small> at 17px, muted."},
	{"Lead", "Pomažem Vam efikasnije raditi svoj posao izradom prilagođenih aplikacija.", "dl-t-lead", "400 · clamp(20px, 2.3vw, 27px) / 1.38", "The first paragraph under a hero or article title."},
	{"Body", "Rješenja koja radim u potpunosti su prilagođena Vama i Vašem poslovanju, stoga nije potrebno trošiti vrijeme na učenje još jednog alata.", "dl-t-body", "400 · 17px / 1.6 (articles 18px / 1.75)", "Running text. Keep the measure at 680–780px."},
	{"Small", "Za software koji izradim ja, ili ga Vi izradite uz AI.", "dl-t-small", "400 · 16px / 1.45–1.55, muted", "Notes under prices, card copy, captions (14px)."},
	{"Mono label", "Moj pristup · 01 · 24/10/2026", "dl-t-mono", "Azeret Mono 600 · 12px / 1.5 · +0.03em · UPPERCASE", "Eyebrows, nav, buttons, dates, step numbers, card kickers."},
	{"Mono small", "Napravljeno za · automatski", "dl-t-mono-sm", "Azeret Mono 600 · 10–11px / 1.4 · +0.04em · UPPERCASE", "Tags, chips, window title bars, table heads."},
}

const designTokensCSS = `:root {
  --carbon: #1c1c16;
  --stock: #f0ede4;
  --paper: #faf7ee;
  --blue: #3d56e7;
  --gold: #d9c952;
  --muted: #55554e;
  --rule: #bcb9af;
  --sans: "Space Grotesk", sans-serif;
  --mono: "Azeret Mono", monospace;
}`

const designTokensTypst = `#let carbon = rgb("#1c1c16")
#let stock  = rgb("#f0ede4")
#let paper  = rgb("#faf7ee")
#let blue   = rgb("#3d56e7")
#let gold   = rgb("#d9c952")
#let muted  = rgb("#55554e")
#let rule   = rgb("#bcb9af")

#let sans = ("Space Grotesk", "Helvetica Neue", "Arial")
#let mono = ("Azeret Mono", "Menlo", "Courier New")`

const designFontsLink = `<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Azeret+Mono:wght@500;600&family=Space+Grotesk:wght@400;500;600;700&display=swap" rel="stylesheet">`

const designMonoCSS = `font: 600 12px/1.5 var(--mono);
letter-spacing: 0.03em;
text-transform: uppercase;`

const designGridCSS = `background-color: var(--stock);
background-image:
  linear-gradient(rgb(188 185 175 / 35%) 1px, transparent 1px),
  linear-gradient(90deg, rgb(188 185 175 / 35%) 1px, transparent 1px);
background-size: 20px 20px;`

const designStampCSS = `@keyframes story-stamp {
  from { opacity: 0; transform: scale(1.5); }
}
.tag { animation: story-stamp 0.35s cubic-bezier(0.3, 1.6, 0.6, 1) both 0.35s; }`
