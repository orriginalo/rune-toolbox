package notice

import (
	"encoding/binary"
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T) (*Center, *time.Time) {
	t.Helper()
	c, e := Open(filepath.Join(t.TempDir(), "notifications.json"))
	if e != nil {
		t.Fatal(e)
	}
	now := time.Unix(1000, 0)
	c.now = func() time.Time { return now }
	return c, &now
}
func TestProgressUpsertAndExpiry(t *testing.T) {
	c, now := fixture(t)
	p := 12.0
	play, _ := c.Push(Item{ID: "backup:job", Level: "info", Progress: &p})
	if play {
		t.Fatal("progress beep")
	}
	p = 64
	c.Push(Item{ID: "backup:job", Progress: &p})
	s := c.Snapshot()
	if len(s.Items) != 1 || *s.Items[0].Progress != 64 {
		t.Fatal(s)
	}
	*now = now.Add(time.Hour)
	if c.Expire() {
		t.Fatal("active progress expired")
	}
	play, _ = c.Push(Item{ID: "backup:job", Level: "info", Title: "Done"})
	s = c.Snapshot()
	if !play || len(s.Items) != 1 || s.Items[0].Level != "success" || s.Items[0].Progress != nil {
		t.Fatal(s, play)
	}
	play, _ = c.Push(Item{ID: "backup:job", Level: "success", Title: "Done again"})
	if play {
		t.Fatal("duplicate completion beep")
	}
	*now = now.Add(4 * time.Second)
	if !c.Expire() || len(c.Snapshot().Items) != 0 {
		t.Fatal("completion did not expire")
	}
}
func TestLimitMuteSilentDNDAndPersistence(t *testing.T) {
	c, now := fixture(t)
	for i := 0; i < 8; i++ {
		c.Push(Item{ID: fmt.Sprint(i), Silent: true})
		*now = now.Add(time.Second)
	}
	if s := c.Snapshot(); len(s.Items) != 4 || s.Items[0].ID != "4" {
		t.Fatal(s)
	}
	play, _ := c.Push(Item{ID: "silent", Silent: true})
	if play {
		t.Fatal("silent beep")
	}
	if err := c.SaveSettings(Settings{Volume: .6, Muted: true}); err != nil {
		t.Fatal(err)
	}
	play, _ = c.Push(Item{ID: "muted"})
	if play {
		t.Fatal("muted beep")
	}
	if err := c.SaveSettings(Settings{Volume: .6, DND: true}); err != nil {
		t.Fatal(err)
	}
	c.Push(Item{ID: "suppressed", Level: "error"})
	if len(c.Snapshot().Items) != 0 {
		t.Fatal("DND showed cards")
	}
	loaded, err := Open(c.path)
	if err != nil || !loaded.Snapshot().Settings.DND || loaded.Snapshot().Settings.Volume != .6 {
		t.Fatal(loaded, err)
	}
	if err = c.SaveSettings(Settings{Volume: 2}); err == nil {
		t.Fatal("invalid volume persisted")
	}
}
func TestDurationsSnapshotsAndWave(t *testing.T) {
	for level, duration := range map[string]time.Duration{"info": 4 * time.Second, "success": 4 * time.Second, "warn": 6 * time.Second, "error": 9 * time.Second} {
		c, now := fixture(t)
		c.Push(Item{ID: level, Level: level, Silent: true})
		if got := c.Snapshot().Items[0].ExpiresAt - now.UnixMilli(); got != duration.Milliseconds() {
			t.Fatal(level, got)
		}
	}
	c, _ := fixture(t)
	p := 50.0
	c.Push(Item{ID: "x", Progress: &p})
	s := c.Snapshot()
	*s.Items[0].Progress = 1
	if *c.Snapshot().Items[0].Progress != 50 {
		t.Fatal("mutable snapshot")
	}
	for _, kind := range []string{"info", "success", "warn", "error", "timer"} {
		data := Wave(kind, .35)
		if string(data[:4]) != "RIFF" || string(data[8:12]) != "WAVE" || int(binary.LittleEndian.Uint32(data[40:])) != len(data)-44 {
			t.Fatal("invalid PCM", kind)
		}
		silent := Wave(kind, 0)
		for _, b := range silent[44:] {
			if b != 0 {
				t.Fatal("nonzero muted samples")
			}
		}
	}
}

func TestEvictedProgressDoesNotChurnStack(t *testing.T) {
	c, _ := fixture(t)
	p := 10.0
	c.Push(Item{ID: "old-job", Progress: &p})
	for i := 0; i < 4; i++ {
		c.Push(Item{ID: fmt.Sprint(i), Silent: true})
	}
	p = 64
	c.Push(Item{ID: "old-job", Progress: &p})
	if c.Snapshot().Items[0].ID != "0" {
		t.Fatal("evicted progress returned and evicted newer toast")
	}
	c.Push(Item{ID: "old-job", Level: "success", Silent: true})
	if c.Snapshot().Items[3].ID != "old-job" {
		t.Fatal("job completion was suppressed")
	}
}
