package live

import (
	"testing"
	"time"
)

func TestParseBtime(t *testing.T) {
	if got, ok := parseBtime("cpu  1 2 3\nbtime 1765000000\nprocesses 9\n"); !ok || got.Unix() != 1765000000 {
		t.Errorf("%v %v", got, ok)
	}
	for _, bad := range []string{"", "btime\n", "btime x\n", "btime -5\n", "xbtime 5\n"} {
		if _, ok := parseBtime(bad); ok {
			t.Errorf("%q read", bad)
		}
	}
}

func TestBootTimeIsInThePast(t *testing.T) {
	boot, ok := BootTime()
	if !ok {
		t.Skip("no boot time here")
	}
	if !boot.Before(time.Now()) || boot.Before(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("boot %v", boot)
	}
}

func TestCrashed(t *testing.T) {
	boot := time.Unix(1000, 0)
	live := Set{OK: true, Entries: []Entry{{ID: "live0001", PID: 5}}}
	empty := Set{}
	for _, c := range []struct {
		name    string
		set     Set
		id      string
		word    string
		changed int64
		boot    time.Time
		want    bool
	}{
		{"waiting, registry judged", live, "gone0001", "waiting", 2000, boot, true},
		{"working, registry judged", live, "gone0001", "working", 2000, boot, true},
		{"ended on purpose", live, "gone0001", "ended", 2000, boot, false},
		{"no word", live, "gone0001", "-", 2000, boot, false},
		{"live", live, "live0001", "working", 2000, boot, false},
		{"empty registry, before the boot", empty, "gone0001", "waiting", 900, boot, true},
		{"empty registry, after the boot", empty, "gone0001", "waiting", 1100, boot, false},
		{"empty registry, no boot time", empty, "gone0001", "waiting", 900, time.Time{}, false},
		{"registry judged, within the grace", live, "gone0001", "waiting", 5000 - Grace + 1, boot, false},
	} {
		if got := Crashed(c.set, c.id, c.word, c.changed, 5000, c.boot); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}
