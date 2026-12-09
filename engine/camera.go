package engine

import (
	"math"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/gogpu/g3d"
)

const eyeOffset = 0.55

func newCamera(aspect float32) (*g3d.PerspectiveCamera, *g3d.Node) {
	cam := g3d.NewPerspectiveCamera(75, aspect, 0.1, 100)
	return cam, cam.CameraNode()
}

func sin(v float32) float32 { return float32(math.Sin(float64(v))) }
func cos(v float32) float32 { return float32(math.Cos(float64(v))) }

// updateCamera places the eye above the player and aims it along yaw/pitch.
func (e *Engine) updateCamera() {
	p := e.player.GetPosition()
	eye := mgl32.Vec3{p.X, p.Y + eyeOffset, p.Z}
	e.camNode.SetPosition(toG3D(eye))

	yaw, pitch := e.input.yaw, e.input.pitch
	cp := cos(pitch)
	forward := mgl32.Vec3{-sin(yaw) * cp, sin(pitch), -cos(yaw) * cp}
	e.camNode.LookAt(toG3D(eye.Add(forward)))
}
