package engine

import (
	"sync"

	"github.com/gogpu/gogpu"
	"github.com/gogpu/gpucontext"
)

// mouseInput collects relative pointer deltas on the UI thread. OnUpdate
// consumes them under a mutex since the callback and the loop are different
// goroutines.
type mouseInput struct {
	mu            sync.Mutex
	dx, dy        float64
	lockRequested bool
	enterSeen     bool
	yaw, pitch    float32
}

func newMouseInput(app *gogpu.App) *mouseInput {
	in := &mouseInput{}
	if src, ok := app.EventSource().(gpucontext.PointerEventSource); ok {
		src.OnPointer(func(ev gpucontext.PointerEvent) {
			switch ev.Type {
			case gpucontext.PointerEnter:
				// A lock requested before pointer focus is silently ignored by
				// Wayland compositors; retry when the pointer actually enters.
				in.mu.Lock()
				in.enterSeen = true
				in.mu.Unlock()
			case gpucontext.PointerMove:
				in.mu.Lock()
				in.dx += ev.DeltaX
				in.dy += ev.DeltaY
				in.mu.Unlock()
			case gpucontext.PointerDown:
				if ev.Button == gpucontext.ButtonLeft {
					in.mu.Lock()
					in.lockRequested = true
					in.mu.Unlock()
				}
			}
		})
	}
	return in
}

func (in *mouseInput) consumeDelta() (float64, float64) {
	in.mu.Lock()
	defer in.mu.Unlock()
	dx, dy := in.dx, in.dy
	in.dx, in.dy = 0, 0
	return dx, dy
}

func (in *mouseInput) consumeLockRequest() bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	req := in.lockRequested || in.enterSeen
	in.lockRequested = false
	in.enterSeen = false
	return req
}

func (in *mouseInput) applyLook(dx, dy float64, sensitivity float32) {
	in.yaw -= float32(dx) * sensitivity
	in.pitch -= float32(dy) * sensitivity
	if in.pitch > 1.5 {
		in.pitch = 1.5
	} else if in.pitch < -1.5 {
		in.pitch = -1.5
	}
}
