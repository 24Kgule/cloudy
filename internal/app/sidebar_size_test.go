package app

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
)

func sidebarGrip(t *testing.T, tt *ui.Tester) ui.Rect {
	t.Helper()
	r, ok := tt.Find("调整侧边栏宽度")
	if !ok {
		t.Fatal("no edge to drag")
	}
	return r
}

// Dragging the sidebar's edge widens it, as far as leaves the page its
// room, and keeps the width.
func TestSidebarDrags(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tt := ui.NewTester(a.view, 1180, 780)
	tt.Frame()
	r := sidebarGrip(t, tt)
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	for i := 1; i <= 10; i++ {
		tt.Move(x+float32(i*10), y)
		tt.Frame()
	}
	tt.Release(x+100, y)
	tt.Frame()
	if w := a.sideWidth(1180); w < sidebarWidth+90 || w > sidebarWidth+110 {
		t.Errorf("dragged 100 DIPs, the sidebar is %v wide", w)
	}
	if w := a.sideWidth(880); w > 880-pageMin {
		t.Errorf("in the narrowest window it leaves the page %v", 880-w)
	}
	a.settings.SidebarWidth = 1000
	if w := a.sideWidth(1600); w != sidebarMax {
		t.Errorf("dragged far, %v wide", w)
	}
}

// At 125% zoom each step is 0.8 content DIPs. Rounding each one used
// to lose every step to the right and make every step to the left too big.
func TestSidebarTracksPointer(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.UIZoom = 1.25
	tt := ui.NewTester(a.view, 1400, 900)
	tt.Frame()
	r := sidebarGrip(t, tt)
	x, y := r.X+1, r.Y+r.H/2
	tt.Press(x, y)
	check := func(dx float32) {
		t.Helper()
		tt.Move(x+dx, y)
		if moved := sidebarGrip(t, tt).X - r.X; math.Abs(float64(moved-dx)) > 0.01 {
			t.Fatalf("pointer moved %g, edge moved %g", dx, moved)
		}
	}
	for i := 1; i <= 20; i++ {
		check(float32(i))
	}
	for i := 19; i >= 0; i-- {
		check(float32(i))
	}
	tt.Release(x+15, y)
	if a.settings.SidebarWidth != sidebarWidth+12 {
		t.Fatalf("released 12 content DIPs to the right, saved %d", a.settings.SidebarWidth)
	}
}

// The pointer can go past either limit and back without losing its
// original grip on the edge. The release can also be the last move.
func TestSidebarDragLimits(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tt := ui.NewTester(a.view, 880, 780)
	tt.Frame()
	r := sidebarGrip(t, tt)
	x, y := r.X+r.W-1, r.Y+r.H/2
	tt.Press(x, y)
	for _, dx := range []float32{100, 80, 30, -80, -60, -10, 0} {
		tt.Move(x+dx, y)
		want := min(880-pageMin, max(sidebarMin, sidebarWidth+dx))
		if got := a.sideWidth(880); got != want {
			t.Errorf("pointer moved %g, width %g, want %g", dx, got, want)
		}
	}
	tt.Release(x+25, y)
	if got := a.settings.SidebarWidth; got != sidebarWidth+25 {
		t.Fatalf("saved %d after release, want %d", got, sidebarWidth+25)
	}
	tt.Advance(time.Second)
	tt.ClickAt(x+25, y)
	tt.ClickAt(x+25, y)
	if a.settings.SidebarWidth != 0 {
		t.Error("double click did not reset the width")
	}
}

// A click with a little jitter in a narrow window must not overwrite
// the wider sidebar the listener chose when there was room.
func TestSidebarKeepsPreferredWidth(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.SidebarWidth = sidebarMax
	tt := ui.NewTester(a.view, 880, 780)
	tt.Frame()
	r := sidebarGrip(t, tt)
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(x, y)
	tt.Release(x-0.2, y)
	tt.SetSize(1180, 780)
	r = sidebarGrip(t, tt)
	if got := r.X + r.W; got != sidebarMax {
		t.Errorf("after widening the window, width %g, want %d", got, sidebarMax)
	}
}

// The sidebar at each size, and dragged wide: NM_FRAMES saves them.
func TestSidebarSizeFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip()
	}
	for _, c := range []struct {
		name, size string
		width      int
	}{{"standard", "", 0}, {"huge-wide", "huge", 330}} {
		a := newTestApp()
		a.settings = defaultSettings()
		a.settings.SidebarSize, a.settings.SidebarWidth = c.size, c.width
		a.profile = &music.Account{ID: "1", Name: "nya_owo"}
		a.mine = []music.Playlist{fixtureList(music.Playlist{ID: "1", Name: "nya_owo喜欢的音乐", Fixed: true}), fixtureList(music.Playlist{ID: "2", Name: "此生无悔入MC（建造专用BGM合集）"})}
		a.saved = []music.Playlist{fixtureList(music.Playlist{ID: "3", Name: "大叔追云彩视频BGM收藏"}), fixtureList(music.Playlist{ID: "4", Name: "网易云欧美热歌榜"})}
		tt := ui.NewTester(a.view, 1180, 780)
		tt.SetDark(true)
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
		f, err := os.Create(filepath.Join(dir, "sidebar-"+c.name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		png.Encode(f, tt.Image())
		f.Close()
	}
}
