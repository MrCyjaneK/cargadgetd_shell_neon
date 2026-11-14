package main

import (
	"image"
	"image/draw"
)

type overlaySlot struct {
	id        string
	dismissed bool
	permanent bool
}

const attnPermanent = 2

func (s *Shell) Attention(id string, kind int) {
	if id == "" {
		return
	}
	s.mu.Lock()
	if kind >= 0 {
		if _, ok := s.byID[id]; !ok {
			s.mu.Unlock()
			return
		}
	}
	switch {
	case kind < 0:
		s.dropOverlayLocked(id)
		forced := s.attnForced && s.forcedID == id
		back := s.attnBack
		if forced {
			s.attnForced = false
			s.forcedID = ""
		}
		if s.overlayGrab == id {
			s.overlayGrab = ""
		}
		s.mu.Unlock()
		if forced {
			s.restore(back)
		}
	case kind == drawFullscreen:
		if !s.attnForced {
			s.attnBack = s.snapshotLocked()
		}
		s.forcedID = id
		s.attnForced = true
		s.overlayOut = false
		s.overlayGrab = ""
		s.mu.Unlock()
		s.openApp(id)
	default:
		s.raiseOverlayLocked(id, kind == attnPermanent)
		s.overlayOut = false
		s.overlayGrab = ""
		s.mu.Unlock()
	}
}

func (s *Shell) raiseOverlayLocked(id string, permanent bool) {
	s.dropOverlayLocked(id)
	s.overlays = append(s.overlays, overlaySlot{id: id, permanent: permanent})
}

func (s *Shell) dropOverlayLocked(id string) {
	for i, o := range s.overlays {
		if o.id != id {
			continue
		}
		s.overlays = append(s.overlays[:i], s.overlays[i+1:]...)
		return
	}
}

func (s *Shell) snapshotLocked() viewSnap {
	id := ""
	if s.fg != nil {
		id = s.fg.ID
	}
	return viewSnap{screen: s.screen, fg: id}
}

func (s *Shell) restore(back viewSnap) {
	if back.screen == viewPlugin && back.fg != "" {
		s.openApp(back.fg)
		return
	}
	s.mu.Lock()
	s.fg = nil
	s.mu.Unlock()
	s.setScreen(back.screen)
}

func (s *Shell) liveOverlays() []*App {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.liveOverlaysLocked()
}

func (s *Shell) liveOverlaysLocked() []*App {
	var out []*App
	for _, o := range s.overlays {
		if o.dismissed {
			continue
		}
		if a := s.byID[o.id]; a != nil {
			out = append(out, a)
		}
	}
	return out
}

func (s *Shell) paintAttention(dst *image.RGBA) {
	if dst == nil {
		return
	}
	b := dst.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 1 || h < 1 {
		return
	}
	for _, a := range s.liveOverlays() {
		s.ensureResumed(a)
		if fr := a.paint(w, h, drawOverlay); fr != nil {
			draw.Draw(dst, b, fr, fr.Bounds().Min, draw.Over)
		}
	}
}

func (s *Shell) touchOverlay(x, y, action int) bool {
	s.mu.Lock()
	out := s.overlayOut
	grab := s.overlayGrab
	var grabApp *App
	if grab != "" {
		grabApp = s.byID[grab]
	}
	live := s.liveOverlaysLocked()
	s.mu.Unlock()
	// liveOverlaysLocked walks bottom to top. Hit-testing wants the top first.
	for i, j := 0, len(live)-1; i < j; i, j = i+1, j-1 {
		live[i], live[j] = live[j], live[i]
	}
	if len(live) == 0 && !out && grabApp == nil {
		return false
	}
	if out {
		if action == 0 {
			s.mu.Lock()
			s.overlayOut = false
			s.mu.Unlock()
		}
		return true
	}
	if action != 1 && grabApp != nil {
		if grabApp.touch != nil {
			grabApp.touch(x, y, action)
		}
		if action == 0 {
			s.mu.Lock()
			s.overlayGrab = ""
			s.mu.Unlock()
		}
		return true
	}
	if action != 1 {
		return false
	}
	var hit *App
	for _, a := range live {
		if a.buf != nil && opaqueAt(a.buf, x, y, a.buf.Bounds().Dx(), a.buf.Bounds().Dy()) {
			hit = a
			break
		}
	}
	if hit == nil {
		s.mu.Lock()
		dropped := s.dismissTransientLocked()
		if dropped {
			s.overlayOut = true
			s.overlayGrab = ""
		}
		s.mu.Unlock()
		return dropped
	}
	s.mu.Lock()
	s.overlayOut = false
	s.overlayGrab = hit.ID
	s.mu.Unlock()
	if hit.touch != nil {
		hit.touch(x, y, action)
	}
	return true
}

func (s *Shell) dismissTransientLocked() bool {
	dropped := false
	for i := range s.overlays {
		if s.overlays[i].permanent || s.overlays[i].dismissed {
			continue
		}
		s.overlays[i].dismissed = true
		dropped = true
	}
	return dropped
}
