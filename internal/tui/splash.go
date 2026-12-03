package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/lfeagan/claude-sitrep/internal/i18n"
)

// The splash is a radar scope drawn while the dashboard starts, after a modern ship's radar: an open disc with faint range rings and
// bearing ticks on its rim, a translucent sector that sweeps round with a bright leading edge, and echoes that light up as it passes and
// then fade. It shows at least splashMin and until the first refresh has come in, and any key ends it.
const (
	splashMin    = 1200 * time.Millisecond
	splashFrame  = 60 * time.Millisecond
	splashRadius = 12 // in pixels; a cell is two pixels tall, so the scope is round
	splashMargin = 1  // the pixels outside the rim that hold the ticks
	splashTurns  = 36 // frames to a turn of the sweep
	splashSector = 0.9
	splashGlow   = 4.5 // radians after the sweep in which an echo fades
)

// splashEchoes are the echoes, each a cluster of pixels around a share of the radius and an angle.
var splashEchoes = [][2]float64{{0.8, 0.5}, {0.42, 2.2}, {0.66, 3.5}, {0.88, 4.6}, {0.3, 5.4}, {0.55, 1.2}}

type splashMsg struct{}

func splashTick() tea.Cmd {
	return tea.Tick(splashFrame, func(time.Time) tea.Msg { return splashMsg{} })
}

// splashOn says whether the splash is on the screen now.
func (m model) splashOn() bool {
	return m.splash && (m.now().Before(m.splashUntil) || !m.haveSnap) && m.err == nil
}

// The kinds of pixel of the scope.
const (
	pxNone = iota
	pxRim
	pxRing
	pxSector
	pxEdge
	pxEcho
)

// splashPixel is what one pixel of the scope is, and for an echo how bright it is (1 just swept, 0 faded).
func splashPixel(x, y int, sweep float64) (kind int, glow float64) {
	c := float64(splashRadius + splashMargin)
	dx, dy := float64(x)-c, float64(y)-c
	d := math.Hypot(dx, dy)
	r := float64(splashRadius)
	angle := math.Atan2(dy, dx)
	behind := math.Mod(sweep-angle+4*math.Pi, 2*math.Pi)
	if d > r+0.5 { // a tick every 30 degrees, just outside the rim
		step := math.Pi / 6
		if d < r+float64(splashMargin)+0.5 && math.Abs(math.Remainder(angle, step))*d < 0.5 {
			return pxRim, 0
		}
		return pxNone, 0
	}
	for i, e := range splashEchoes {
		ex, ey := e[0]*r*math.Cos(e[1]), e[0]*r*math.Sin(e[1])
		if size := 1.0 + 0.35*float64(i%3); math.Hypot(dx-ex, (dy-ey)*1.3) < size {
			back := math.Mod(sweep-e[1]+4*math.Pi, 2*math.Pi)
			return pxEcho, math.Max(0, 1-back/splashGlow)
		}
	}
	switch {
	case d > r-0.5:
		return pxRim, 0
	case behind < 0.1 || d < 0.7:
		return pxEdge, 0
	case behind < splashSector:
		return pxSector, behind / splashSector
	}
	for _, ring := range []float64{r / 3, 2 * r / 3} {
		if math.Abs(d-ring) < 0.45 {
			return pxRing, 0
		}
	}
	return pxNone, 0
}

// splashColors are the colors the scope is drawn in, as hex.
type splashColors struct{ accent, ring, echo, bg string }

func hexOf(st lipgloss.Style, def string) string {
	if c := st.GetForeground(); c != nil {
		if r, g, b, a := c.RGBA(); a > 0 {
			return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8)
		}
	}
	return def
}

// color is the color of a pixel; "" for none. glow is how far into the sector a pixel is, or how bright an echo is.
func (c splashColors) color(kind int, glow float64) string {
	switch kind {
	case pxRim:
		return c.ring
	case pxRing:
		return blendHex(c.ring, c.bg, 0.6)
	case pxSector:
		return blendHex(c.accent, c.bg, 0.6+0.3*glow)
	case pxEdge:
		return c.accent
	case pxEcho:
		return blendHex(c.echo, c.bg, 0.85*(1-glow))
	}
	return ""
}

// splashScope draws the scope at frame f, two pixels a cell. Without color, the rim, the ticks, the edge of the sweep and the echoes it
// has just lit are drawn.
func splashScope(f int, th Theme, dark, color bool) []string {
	sweep := float64(f%splashTurns) / splashTurns * 2 * math.Pi
	pal := splashColors{accent: hexOf(th.Rule, "#7c5cff"), ring: hexOf(th.Dim, "#6b6b76"), echo: hexOf(th.Need, "#e0b000"), bg: "#ffffff"}
	if dark {
		pal.bg = "#1e1e1e"
	}
	pixel := func(x, y int) string {
		kind, glow := splashPixel(x, y, sweep)
		if !color {
			if kind == pxEdge || (kind == pxEcho && glow > 0.5) || kind == pxRim {
				return "on"
			}
			return ""
		}
		return pal.color(kind, glow)
	}
	size := 2*(splashRadius+splashMargin) + 1
	var lines []string
	for y := 0; y < size; y += 2 {
		var b strings.Builder
		for x := 0; x < size; x++ {
			top, bottom := pixel(x, y), ""
			if y+1 < size {
				bottom = pixel(x, y+1)
			}
			switch {
			case top == "" && bottom == "":
				b.WriteString(" ")
			case !color:
				b.WriteString(map[[2]bool]string{{true, false}: "▀", {false, true}: "▄", {true, true}: "█"}[[2]bool{top != "", bottom != ""}])
			case bottom == "":
				b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(top)).Render("▀"))
			case top == "":
				b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(bottom)).Render("▄"))
			default:
				b.WriteString(lipgloss.NewStyle().Foreground(lipgloss.Color(top)).Background(lipgloss.Color(bottom)).Render("▀"))
			}
		}
		lines = append(lines, b.String())
	}
	return lines
}

// splashScreen is the scope with the name and a line under it, in the middle of the screen; nil when the screen is too small for it.
func splashScreen(f, width, height int, th Theme, dark, color bool) []string {
	scope := splashScope(f, th, dark, color)
	if width < 2*(splashRadius+splashMargin)+3 || height < len(scope)+4 {
		return nil
	}
	name := "sitrep"
	if color {
		name = th.Head.Render(name)
	}
	block := append(scope, "", name, th.Dim.Render(i18n.T("splash.loading")))
	top := (height - len(block)) / 2
	out := make([]string, 0, height)
	for range top {
		out = append(out, "")
	}
	for _, l := range block {
		out = append(out, strings.Repeat(" ", max((width-ansi.StringWidth(l))/2, 0))+l)
	}
	return out
}
