package tui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// splashModel is a dashboard that has just started with the splash on, before its first refresh.
func splashModel(t *testing.T) (model, *time.Time) {
	t.Helper()
	m := newModel("x", time.Second, tabCards)
	clock := time.Unix(1000, 0)
	m.now = func() time.Time { return clock }
	m.width, m.height = 80, 30
	m.splash, m.splashUntil = true, clock.Add(splashMin)
	return m, &clock
}

func splashStep(m model, msg tea.Msg) (model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(model), cmd
}

func TestTheSplashShowsUntilTheTimeAndTheFirstRefresh(t *testing.T) {
	m, clock := splashModel(t)
	if out := m.View().Content; !strings.Contains(out, "sitrep") || !strings.Contains(out, "reading your sessions") || strings.Contains(out, "splash.") {
		t.Fatalf("the splash is not drawn: %q", ansi.Strip(out))
	}
	if _, cmd := splashStep(m, splashMsg{}); cmd == nil {
		t.Error("the splash goes on to its next frame")
	}
	m, _ = splashStep(m, snapMsg{snap: loadFixture(t)})
	if !m.splashOn() {
		t.Error("a quick refresh does not cut the splash short")
	}
	*clock = clock.Add(splashMin)
	if m.splashOn() {
		t.Fatal("the splash ends once its time is up and the sessions are read")
	}
	if _, cmd := splashStep(m, splashMsg{}); cmd != nil {
		t.Error("an ended splash asks for no more frames")
	}
	if out := ansi.Strip(m.View().Content); strings.Contains(out, "reading your sessions") {
		t.Errorf("the dashboard is drawn after the splash: %q", out)
	}
}

func TestTheSplashWaitsForASlowRefresh(t *testing.T) {
	m, clock := splashModel(t)
	*clock = clock.Add(10 * splashMin)
	if !m.splashOn() {
		t.Error("the splash stays while the sessions have not been read")
	}
	m, _ = splashStep(m, snapMsg{err: errors.New("refresh failed")})
	if m.splashOn() {
		t.Error("a failed refresh ends the splash, so that its error shows")
	}
}

func TestAnyKeySkipsTheSplash(t *testing.T) {
	m, _ := splashModel(t)
	m, _ = splashStep(m, snapMsg{snap: loadFixture(t)})
	sel := m.selID
	m, cmd := splashStep(m, tea.KeyPressMsg{Code: 'j', Text: "j"})
	if m.splashOn() || m.selID != sel || cmd != nil {
		t.Errorf("a key ends the splash and does nothing else: on %v sel %q", m.splashOn(), m.selID)
	}
	m, _ = splashModel(t)
	if _, cmd := splashStep(m, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}); cmd == nil {
		t.Error("ctrl+c quits during the splash")
	}
}

func TestNoSplashWhenItIsOffOrTheScreenIsSmall(t *testing.T) {
	m, _ := splashModel(t)
	m.splash = false
	if strings.Contains(m.View().Content, "reading your sessions") {
		t.Error("SITREP_TUI_SPLASH=off draws no splash")
	}
	if splashScreen(0, 20, 10, plainTheme(), true, false) != nil {
		t.Error("a screen smaller than the radar gets no splash")
	}
}

func TestTheScopeIsRoundAndTurns(t *testing.T) {
	a, b := splashScope(0, plainTheme(), true, false), splashScope(splashTurns/4, plainTheme(), true, false)
	size := 2*(splashRadius+splashMargin) + 1
	if len(a) != (size+1)/2 || ansi.StringWidth(a[0]) != size {
		t.Fatalf("the scope is %d rows of %d columns", len(a), ansi.StringWidth(a[0]))
	}
	if strings.Join(a, "\n") == strings.Join(b, "\n") {
		t.Error("the sweep does not move between frames")
	}
	for _, l := range splashScope(3, newTheme(true, "48;5;238"), true, true) {
		if strings.ContainsAny(ansi.Strip(l), "abcdefghijklmnopqrstuvwxyz") {
			t.Errorf("a line of the scope holds text: %q", ansi.Strip(l))
		}
	}
}
