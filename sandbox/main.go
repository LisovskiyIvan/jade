// Command sandbox runs a first-person physics playground.
package main

import (
	"log"

	"github.com/go-gl/mathgl/mgl32"
	"github.com/gogpu/g3d"
	"jade/engine"
)

func main() {
	e := engine.New(engine.Config{
		Title:  "Jade Sandbox",
		Width:  1280,
		Height: 720,
	})

	e.AddGround(mgl32.Vec3{10, 0.5, 10}, mgl32.Vec3{0, -1, 0})
	e.AddBox(engine.BoxDesc{
		Position: mgl32.Vec3{0, 3, 0},
		Size:     mgl32.Vec3{1.2, 1.2, 1.2},
		Color:    g3d.RGB(0.25, 0.5, 0.95),
		Dynamic:  true,
		Density:  1,
	})
	e.AddBox(engine.BoxDesc{
		Position: mgl32.Vec3{2.2, 4.5, -1.5},
		Size:     mgl32.Vec3{1, 1, 1},
		Color:    g3d.RGB(1, 0.55, 0.15),
		Dynamic:  true,
		Density:  1,
	})
	e.AddBox(engine.BoxDesc{
		Position: mgl32.Vec3{-3, 0.5, -3},
		Size:     mgl32.Vec3{3, 1, 3},
		Color:    g3d.RGB(0.4, 0.45, 0.5),
		Dynamic:  false,
	})

	if err := e.Run(); err != nil {
		log.Fatal(err)
	}
}
