package main

import (
	"image"
	"image/color"
	"testing"
	"time"
)

func TestNeonAttentionOverlay(t *testing.T) {
	sh := NewShell()
	sh.logOn = false
	sh.Init(33, 800, 480)
	var ctxs []int
	var sizes []image.Point
	var touches [][3]int
	app := &App{
		ID:   "phone",
		Name: "Phone",
		draw: func(dst *image.RGBA, ctx int) {
			ctxs = append(ctxs, ctx)
			if dst == nil {
				return
			}
			sizes = append(sizes, dst.Bounds().Size())
			if ctx == drawOverlay {
				for i := range dst.Pix {
					dst.Pix[i] = 0
				}
				dst.Set(4, 6, color.NRGBA{R: 9, A: 255})
				return
			}
			fill(dst, color.NRGBA{R: 20, G: 40, B: 80, A: 255})
		},
		touch:  func(x, y, action int) { touches = append(touches, [3]int{x, y, action}) },
		resume: func() {},
		pause:  func() {},
	}
	sh.Add(app)
	sh.Attention("missing", 0)
	if sh.fg != nil {
		t.Fatal("unknown app opened")
	}
	sh.Attention("phone", 0)
	if sh.screen != viewPlugin || sh.fg == nil || sh.fg.ID != "phone" {
		t.Fatal("fullscreen attention")
	}
	dst := image.NewRGBA(image.Rect(0, 0, 800, 480))
	now := time.Unix(0, 0)
	sh.Draw(dst, now)
	if len(ctxs) == 0 || ctxs[len(ctxs)-1] != drawFullscreen {
		t.Fatalf("fullscreen context %v", ctxs)
	}

	sh.Attention("phone", 1)
	if !sh.overlayVisible("phone") {
		t.Fatal("overlay not up")
	}
	if sh.fg == nil || sh.fg.ID != "phone" {
		t.Fatal("overlay closed the open dialer")
	}
	ctxs = nil
	sizes = nil
	sh.Draw(dst, now)
	if len(ctxs) != 2 || ctxs[0] != drawFullscreen || ctxs[1] != drawOverlay {
		t.Fatalf("two sizes %v", ctxs)
	}
	if sizes[1] != (image.Point{X: 800, Y: 480}) {
		t.Fatalf("overlay buffer %v", sizes[1])
	}
	sh.Touch(4, 6, 1)
	if len(touches) != 1 || touches[0] != [3]int{4, 6, 1} {
		t.Fatalf("inside touch %v", touches)
	}
	sh.Touch(0, 0, 1)
	if sh.overlayVisible("phone") {
		t.Fatal("clear touch did not dismiss")
	}
	if len(touches) != 1 {
		t.Fatal("clear touch reached the app")
	}
	ctxs = nil
	sh.Draw(dst, now.Add(time.Second))
	for _, c := range ctxs {
		if c == drawOverlay {
			t.Fatal("dismissed overlay still drew")
		}
	}

	sh.Attention("phone", 1)
	if !sh.overlayVisible("phone") {
		t.Fatal("attention shows the overlay again")
	}
	sh.Attention("phone", -1)
	if sh.overlayVisible("phone") || sh.attnForced {
		t.Fatal("release")
	}

	sh.openApp("phone")
	if sh.screen != viewPlugin || sh.overlayVisible("phone") {
		t.Fatal("grid open is fullscreen without overlay attention")
	}
	ctxs = nil
	sh.Draw(dst, now.Add(2*time.Second))
	if len(ctxs) == 0 || ctxs[len(ctxs)-1] != drawFullscreen {
		t.Fatalf("grid context %v", ctxs)
	}
}

func TestNeonTwoOverlays(t *testing.T) {
	sh := NewShell()
	sh.logOn = false
	sh.Init(33, 800, 480)
	var order []string
	var sizes []image.Point
	var satsTouch, areaTouch int
	sh.Add(&App{
		ID:   "sats",
		Name: "Sats",
		draw: func(dst *image.RGBA, ctx int) {
			order = append(order, "sats")
			if dst == nil || ctx != drawOverlay {
				return
			}
			sizes = append(sizes, dst.Bounds().Size())
			for i := range dst.Pix {
				dst.Pix[i] = 0
			}
			dst.Set(10, 10, color.NRGBA{R: 1, A: 255})
		},
		touch:  func(int, int, int) { satsTouch++ },
		resume: func() {},
		pause:  func() {},
	})
	sh.Add(&App{
		ID:   "area",
		Name: "Area",
		draw: func(dst *image.RGBA, ctx int) {
			order = append(order, "area")
			if dst == nil || ctx != drawOverlay {
				return
			}
			sizes = append(sizes, dst.Bounds().Size())
			for i := range dst.Pix {
				dst.Pix[i] = 0
			}
			dst.Set(30, 30, color.NRGBA{R: 2, A: 255})
		},
		touch:  func(int, int, int) { areaTouch++ },
		resume: func() {},
		pause:  func() {},
	})
	sh.Attention("sats", 1)
	sh.Attention("area", 1)
	dst := image.NewRGBA(image.Rect(0, 0, 800, 480))
	sh.Draw(dst, time.Unix(0, 0))
	if len(order) < 2 || order[len(order)-2] != "sats" || order[len(order)-1] != "area" {
		t.Fatalf("paint order %v", order)
	}
	for _, sz := range sizes {
		if sz != (image.Point{X: 800, Y: 480}) {
			t.Fatalf("buffer %v", sz)
		}
	}
	if dst.RGBAAt(10, 10).R != 1 || dst.RGBAAt(30, 30).R != 2 {
		t.Fatal("both cards missing")
	}
	sh.Attention("area", -1)
	order = nil
	sh.Draw(dst, time.Unix(1, 0))
	if !sh.overlayVisible("sats") || sh.overlayVisible("area") {
		t.Fatal("release removed both")
	}
	if dst.RGBAAt(10, 10).R != 1 {
		t.Fatal("sats card dropped with area")
	}

	sh.Attention("area", 1)
	sh.Draw(dst, time.Unix(2, 0))
	sh.Touch(30, 30, 1)
	if areaTouch != 1 || satsTouch != 0 {
		t.Fatalf("top touch sats=%d area=%d", satsTouch, areaTouch)
	}
	sh.Touch(10, 10, 1)
	if satsTouch != 1 {
		t.Fatal("lower card missed")
	}
	sh.Touch(1, 1, 1)
	if sh.overlayVisible("sats") || sh.overlayVisible("area") {
		t.Fatal("clear touch dismissed one card")
	}
	if areaTouch != 1 || satsTouch != 1 {
		t.Fatal("clear touch reached an app")
	}
	sh.Attention("sats", 1)
	if !sh.overlayVisible("sats") || sh.overlayVisible("area") {
		t.Fatal("one app came back without the other")
	}
}

func TestPermanentOverlaySurvivesAClearTap(t *testing.T) {
	sh := NewShell()
	sh.logOn = false
	sh.Init(33, 800, 480)
	dot := func(x, y int) func(*image.RGBA, int) {
		return func(dst *image.RGBA, ctx int) {
			if dst == nil || ctx != drawOverlay {
				return
			}
			for i := range dst.Pix {
				dst.Pix[i] = 0
			}
			dst.Set(x, y, color.NRGBA{A: 255})
		}
	}
	sh.Add(&App{ID: "music", draw: dot(10, 10), resume: func() {}, pause: func() {}})
	sh.Add(&App{ID: "sats", draw: dot(30, 30), resume: func() {}, pause: func() {}})
	sh.Attention("music", attnPermanent)
	sh.Attention("sats", 1)
	sh.Draw(image.NewRGBA(image.Rect(0, 0, 800, 480)), time.Unix(0, 0))
	if !sh.touchOverlay(1, 1, 1) || sh.overlayVisible("sats") || !sh.overlayVisible("music") {
		t.Fatal("clear tap should drop only sats")
	}
	sh.touchOverlay(1, 1, 0)
	sh.Attention("sats", -1)
	if sh.touchOverlay(1, 1, 1) || !sh.overlayVisible("music") {
		t.Fatal("permanent tap was consumed")
	}
}

func (s *Shell) overlayVisible(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, o := range s.overlays {
		if o.id == id && !o.dismissed {
			return true
		}
	}
	return false
}
