package engine

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gogpu/gg"
	_ "github.com/gogpu/gg/gpu" // register the GPU text rasterizer
	"github.com/gogpu/gg/integration/ggcanvas"
	"github.com/gogpu/gg/text"
	"github.com/gogpu/gpucontext"
)

var fontPaths = []string{
	"/usr/share/fonts/Adwaita/AdwaitaSans-Regular.ttf",
	"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	"C:/Windows/Fonts/arial.ttf",
	"/System/Library/Fonts/Supplemental/Arial.ttf",
	"/Library/Fonts/Arial.ttf",
}

type hud struct {
	canvas   *ggcanvas.Canvas
	face     text.Face
	w, h     int
	title    string
	controls string
	frames   int
	last     time.Time
	fps      float64
}

func newHUD(title, controls string) *hud {
	return &hud{title: title, controls: controls, last: time.Now()}
}

func (h *hud) ensure(provider gpucontext.DeviceProvider, w, height int) error {
	if w <= 0 || height <= 0 {
		return fmt.Errorf("hud: invalid size %dx%d", w, height)
	}
	if h.canvas == nil {
		c, err := ggcanvas.New(provider, w, height)
		if err != nil {
			return err
		}
		h.canvas = c
		h.w, h.h = w, height
		h.face = loadFace()
		return nil
	}
	if w != h.w || height != h.h {
		if err := h.canvas.Resize(w, height); err != nil {
			return err
		}
		h.w, h.h = w, height
	}
	return nil
}

func loadFace() text.Face {
	for _, path := range fontPaths {
		src, err := text.NewFontSourceFromFile(path)
		if err == nil {
			return src.Face(16)
		}
	}
	return nil // no font: still draw the crosshair
}

func (h *hud) tick(now time.Time) {
	h.frames++
	d := now.Sub(h.last)
	if d >= time.Second {
		h.fps = float64(h.frames) / d.Seconds()
		if os.Getenv("JADE_FPS_LOG") != "" {
			log.Printf("fps=%.1f", h.fps)
		}
		h.frames = 0
		h.last = now
	}
}

func (h *hud) draw(target ggcanvas.RenderTarget) error {
	if h.canvas == nil {
		return nil
	}
	err := h.canvas.Draw(func(cc *gg.Context) {
		if h.face != nil {
			cc.SetFont(h.face)
			cc.SetRGBA(0.92, 0.93, 0.96, 1)
			cc.DrawString(h.title, 16, 28)
			cc.SetRGBA(0.68, 0.73, 0.8, 1)
			cc.DrawString(h.controls, 16, 50)

			fpsText := fmt.Sprintf("FPS %.0f", h.fps)
			tw, _ := cc.MeasureString(fpsText)
			cc.SetRGBA(0.3, 1, 0.45, 1)
			cc.DrawString(fpsText, float64(h.w)-tw-16, 28)
		}

		cc.SetRGBA(1, 1, 1, 0.9)
		cc.SetLineWidth(2)
		cx, cy := float64(h.w)/2, float64(h.h)/2
		cc.MoveTo(cx-12, cy)
		cc.LineTo(cx-4, cy)
		cc.MoveTo(cx+4, cy)
		cc.LineTo(cx+12, cy)
		cc.MoveTo(cx, cy-12)
		cc.LineTo(cx, cy-4)
		cc.MoveTo(cx, cy+4)
		cc.LineTo(cx, cy+12)
		cc.Stroke()
	})
	if err != nil {
		return err
	}
	return h.canvas.Render(target)
}

func (h *hud) close() error {
	if h.canvas == nil {
		return nil
	}
	err := h.canvas.Close()
	h.canvas = nil
	return err
}
