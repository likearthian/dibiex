package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestQueryTabOverflow(t *testing.T) {
	a := &App{hideExplorer: true, hideResults: true}
	a.addQuery("SELECT 1")
	view := ui.NewTester(a.view, 800, 600)
	const left = "Scroll query tabs left"
	const right = "Scroll query tabs right"
	if _, ok := view.Find(right); ok {
		t.Fatal("a fitting tab showed overflow controls")
	}
	for range 5 {
		a.addQuery("SELECT 2")
	}
	view.Frame()
	w := a.ensureWorkspace()
	if _, ok := view.Find(left); !ok {
		t.Fatal("overflow did not show the left arrow")
	}
	if _, ok := view.Find(right); !ok {
		t.Fatal("overflow did not show the right arrow")
	}
	if w.tabScroll.X != w.tabScroll.MaxX {
		t.Fatal("the newly selected last tab was not fully revealed")
	}
	w.tabScroll.X = 0
	view.Frame()
	viewport, ok := view.Find("Query tabs")
	if !ok {
		t.Fatal("query tab viewport is missing")
	}
	view.Wheel(viewport.X+viewport.W/2, viewport.Y+viewport.H/2, 0, 90)
	view.Wheel(viewport.X+viewport.W/2, viewport.Y+viewport.H/2, 0, 30)
	view.Advance(80 * time.Millisecond)
	if w.tabScroll.X <= 0 || w.tabScroll.X >= 120 {
		t.Fatal("wheel scrolling did not glide through an intermediate offset")
	}
	view.Advance(time.Second)
	afterWheel := w.tabScroll.X
	if afterWheel != 120 {
		t.Fatal("successive wheel notches did not accumulate")
	}
	if err := view.Click(right); err != nil {
		t.Fatal(err)
	}
	view.Advance(time.Second)
	afterRight := w.tabScroll.X
	if afterRight <= afterWheel {
		t.Fatal("right arrow did not advance the tab strip")
	}
	if err := view.Click(left); err != nil {
		t.Fatal(err)
	}
	view.Advance(time.Second)
	if w.tabScroll.X >= afterRight {
		t.Fatal("left arrow did not go back")
	}
	beforePrecise := w.tabScroll.X
	view.Scroll(viewport.X+viewport.W/2, viewport.Y+viewport.H/2, 0, 15)
	if w.tabScroll.X != beforePrecise+15 {
		t.Fatal("precise scrolling should follow the trackpad immediately")
	}
	view.SetSize(1600, 600)
	if _, ok := view.Find(right); ok || w.tabScroll.X != 0 {
		t.Fatal("widening the viewport did not clear overflow")
	}
	view.SetSize(800, 600)
	if _, ok := view.Find(right); !ok {
		t.Fatal("narrowing the viewport did not restore overflow")
	}
}
