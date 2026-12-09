# engine

First-person sandbox engine: gogpu window + continuous render, g3d scene,
box3d physics, gg HUD. Pure Go, CGO_ENABLED=0.

## Usage

```go
e := engine.New(engine.Config{Title: "Jade Sandbox", Width: 1280, Height: 720})
e.AddGround(mgl32.Vec3{10, 0.5, 10}, mgl32.Vec3{0, -1, 0})
e.AddBox(engine.BoxDesc{Position: mgl32.Vec3{0, 3, 0}, Size: mgl32.Vec3{1, 1, 1},
    Color: g3d.RGB(0.25, 0.5, 0.95), Dynamic: true, Density: 1})
if err := e.Run(); err != nil { log.Fatal(err) }
```

Controls: WASD move, mouse look (click to lock pointer), Space jump, Esc quit.
HUD shows FPS (top right), title/controls (top left) and a center crosshair.

`AddGround` takes half extents and center; `AddBox` takes full extents.
Physics runs at a fixed 1/60 s step with up to five substeps per frame.

Draws are capped at `TargetFPS` (default 60) because gogpu's continuous mode
otherwise calls `OnDraw` ~180 times/s and queues GPU work faster than it is
presented. `JADE_TARGET_FPS` overrides it; negative means uncapped.
