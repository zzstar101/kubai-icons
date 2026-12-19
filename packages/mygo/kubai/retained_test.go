package kubai

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestDeferredPaintKeepsOwnViewBitmap(t *testing.T) {
	NoBudget(t)
	accent := ui.NewSignal(style.Hex("#C13746"))
	folder := Folder()
	icon := &Icon{templates: folder.templates, tracks: folder.tracks}
	tt := ui.NewTesterWith(func() {
		ui.Row().Children(func() {
			icon.View(Options{ColorFunc: accent.Get, Still: true})
			icon.View(Options{Color: style.Hex("#279AFF"), Still: true})
		})
	}, 48, 24, ui.TesterOptions{})
	before := tt.Image()
	// Force a cache miss while both views of the same icon are mounted.
	limit := budgetPerFrame
	budgetPerFrame = 0
	accent.Set(style.Hex("#13AB77"))
	tt.Frame()
	if !bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Fatal("deferred view borrowed another view's bitmap")
	}
	budgetPerFrame = limit
	tt.Advance(budgetWindow)
	if bytes.Equal(before.Pix, tt.Image().Pix) {
		t.Fatal("deferred colour never reached the view")
	}
}

func TestBitmapBudgetUsesFrameTime(t *testing.T) {
	FreshBudget()
	t.Cleanup(FreshBudget)
	now := time.Unix(1, 0)
	if overBudget(now) {
		t.Fatal("first frame started over budget")
	}
	spend(budgetPerFrame)
	if !overBudget(now) {
		t.Fatal("a second draw in the same frame got a fresh budget")
	}
	if overBudget(now.Add(16 * time.Millisecond)) {
		t.Fatal("a new frame inherited the previous frame's work")
	}
}
