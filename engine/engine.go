// Package engine wires gogpu, g3d, box3d and gg into a small first-person
// sandbox. No ECS: plain structs and slices.
package engine

import (
	"log"
	"os"
	"strconv"
	"time"

	box3d "github.com/gataengine/box3d-go"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/gogpu/g3d"
	"github.com/gogpu/gogpu"
	"github.com/gogpu/gogpu/input"
	"github.com/gogpu/gpucontext"
)

const fixedStep = 1.0 / 60.0

// Config controls the window, camera and player defaults.
type Config struct {
	Title            string
	Width, Height    int
	Continuous       bool // continuous rendering (recommended)
	Gravity          float32
	Spawn            mgl32.Vec3
	MouseSensitivity float32 // radians per logical pixel
	MoveSpeed        float32 // m/s
	JumpSpeed        float32 // m/s
	TargetFPS        float32 // 0 = 60, negative = uncapped
}

// BoxDesc describes a renderable, collidable box.
type BoxDesc struct {
	Position mgl32.Vec3
	Size     mgl32.Vec3 // full extents
	Color    g3d.Color
	Dynamic  bool
	Density  float32
}

// Body pairs a physics body with its scene node.
type Body struct {
	ID      box3d.BodyID
	Node    *g3d.Node
	Mesh    *g3d.Mesh
	Dynamic bool
}

// Engine owns the app, scene, camera, physics world and HUD.
type Engine struct {
	cfg      Config
	app      *gogpu.App
	scene    *g3d.Scene
	cam      *g3d.PerspectiveCamera
	camNode  *g3d.Node
	renderer *g3d.Renderer
	world    box3d.WorldID
	player   box3d.BodyID
	bodies   []*Body
	contacts []box3d.ContactData

	hud   *hud
	input *mouseInput

	acc           float64
	lastRelock    time.Time
	nextFrame     time.Time
	frameInterval time.Duration
	grounded      bool
	jumpQueued    bool
}

// New builds an engine with defaults applied. Call AddGround/AddBox before Run.
func New(cfg Config) *Engine {
	if cfg.Title == "" {
		cfg.Title = "Jade"
	}
	if cfg.Width <= 0 {
		cfg.Width = 1280
	}
	if cfg.Height <= 0 {
		cfg.Height = 720
	}
	if cfg.MouseSensitivity == 0 {
		cfg.MouseSensitivity = 0.0025
	}
	if cfg.MoveSpeed == 0 {
		cfg.MoveSpeed = 5
	}
	if cfg.JumpSpeed == 0 {
		cfg.JumpSpeed = 5.5
	}
	if cfg.Spawn == (mgl32.Vec3{}) {
		cfg.Spawn = mgl32.Vec3{0, 0.9, 5}
	}
	if cfg.Gravity == 0 {
		cfg.Gravity = -10
	}
	if v := os.Getenv("JADE_TARGET_FPS"); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil {
			cfg.TargetFPS = float32(f)
		}
	}
	if cfg.TargetFPS == 0 {
		cfg.TargetFPS = 60
	}
	cfg.Continuous = true

	interval := time.Duration(0)
	if cfg.TargetFPS > 0 {
		interval = time.Second / time.Duration(cfg.TargetFPS)
	}
	e := &Engine{cfg: cfg, frameInterval: interval}
	e.app = gogpu.NewApp(gogpu.DefaultConfig().
		WithTitle(cfg.Title).
		WithSize(cfg.Width, cfg.Height).
		WithContinuousRender(cfg.Continuous))

	e.scene = g3d.NewScene()
	e.scene.SetBackground(g3d.RGB(0.07, 0.08, 0.11))
	e.setupLights()

	e.cam, e.camNode = newCamera(float32(cfg.Width) / float32(cfg.Height))
	e.world, e.player = createWorld(cfg.Gravity, cfg.Spawn)
	e.contacts = make([]box3d.ContactData, 8)

	controls := "WASD move · mouse look · Space jump · Esc quit · click to lock"
	e.hud = newHUD(cfg.Title, controls)
	e.input = newMouseInput(e.app)
	return e
}

func (e *Engine) setupLights() {
	ambient := g3d.NewAmbientLight(
		g3d.WithLightColor(g3d.White),
		g3d.WithLightIntensity(0.35),
	)
	n := g3d.NewNode()
	n.SetUserData(ambient)
	e.scene.Add(n)

	sun := g3d.NewDirectionalLight(
		g3d.WithLightColor(g3d.White),
		g3d.WithLightIntensity(1.0),
	)
	sun.LightNode().SetRotation(g3d.Euler{
		X: g3d.Radians(-45),
		Y: g3d.Radians(30),
	})
	e.scene.Add(sun.LightNode())
}

// AddGround creates a static box with half extents and a gray mesh.
func (e *Engine) AddGround(half, center mgl32.Vec3) *Body {
	return e.addBox(center, half, g3d.RGB(0.5, 0.53, 0.58), false, 1)
}

// AddBox creates a dynamic or static box with full-size extents.
func (e *Engine) AddBox(d BoxDesc) *Body {
	density := d.Density
	if density <= 0 {
		density = 1
	}
	return e.addBox(d.Position, d.Size.Mul(0.5), d.Color, d.Dynamic, density)
}

func (e *Engine) addBox(center, half mgl32.Vec3, color g3d.Color, dynamic bool, density float32) *Body {
	mesh := g3d.NewMesh(
		g3d.NewBoxGeometry(half.X()*2, half.Y()*2, half.Z()*2),
		g3d.NewStandardMaterial(
			g3d.WithColor(color),
			g3d.WithMetallic(0.2),
			g3d.WithRoughness(0.6),
		),
	)
	node := mesh.MeshNode()
	node.SetPosition(toG3D(center))
	e.scene.Add(node)

	b := &Body{ID: createBoxBody(e.world, center, half, dynamic, density), Node: node, Mesh: mesh, Dynamic: dynamic}
	e.bodies = append(e.bodies, b)
	return b
}

func toG3D(v mgl32.Vec3) g3d.Vec3 {
	return g3d.Vec3{X: v.X(), Y: v.Y(), Z: v.Z()}
}

// Run registers callbacks and enters the app loop. Resources are freed on close.
func (e *Engine) Run() error {
	e.app.OnUpdate(e.onUpdate)
	e.app.OnDraw(e.onDraw)
	e.app.OnResize(func(w, h int) {
		if h > 0 {
			e.cam.SetAspect(float32(w) / float32(h))
		}
	})
	e.app.OnClose(e.release)
	return e.app.Run()
}

// relock retries the grab. gogpu caches the requested mode before the platform
// actually grabs the pointer, so asking for Locked twice is a no-op. Normal
// clears that cached mode and lets the next call reach Wayland pointer
// constraints again. Debounced: repeated requests destroy a pending
// constraint before the compositor can confirm it, which causes visible
// lock/unlock flicker.
func (e *Engine) relock() {
	if time.Since(e.lastRelock) < 250*time.Millisecond {
		return
	}
	e.lastRelock = time.Now()
	e.app.SetCursorMode(gpucontext.CursorModeNormal)
	e.app.SetCursorMode(gpucontext.CursorModeLocked)
}

func (e *Engine) onUpdate(dt float64) {
	kb := e.app.Input().Keyboard()
	if kb.JustPressed(input.KeyEscape) {
		e.app.Quit()
		return
	}

	if e.input.consumeLockRequest() {
		e.relock()
	}

	dx, dy := e.input.consumeDelta()
	e.input.applyLook(dx, dy, e.cfg.MouseSensitivity)

	if kb.JustPressed(input.KeySpace) {
		e.jumpQueued = true
	}

	e.stepPhysics(dt)
	e.updateCamera()
}

func (e *Engine) onDraw(ctx *gogpu.Context) {
	// gogpu has no frame-rate cap: in continuous mode OnDraw fires as fast as
	// the loop spins (~180 Hz here). Skip draws so presents stay paced and the
	// GPU queue does not build up. No draw call => gogpu skips surface acquire.
	if e.frameInterval > 0 {
		now := time.Now()
		if !e.nextFrame.IsZero() && now.Before(e.nextFrame) {
			return
		}
		if !e.nextFrame.IsZero() && now.Sub(e.nextFrame) > 100*time.Millisecond {
			e.nextFrame = now // hitch: drop backlog instead of bursting
		}
		e.nextFrame = now.Add(e.frameInterval)
	}

	w, h := ctx.Width(), ctx.Height()
	fbW, fbH := ctx.FramebufferSize()
	if h > 0 {
		e.cam.SetAspect(float32(w) / float32(h))
	}
	provider := e.app.GPUContextProvider()
	if provider == nil {
		return
	}
	if e.renderer == nil {
		r, err := g3d.NewRenderer(provider)
		if err != nil {
			log.Printf("engine: create renderer: %v", err)
			return
		}
		e.renderer = r
	}
	if fbW > 0 && fbH > 0 {
		e.renderer.SetSize(uint32(fbW), uint32(fbH))
	}

	view, encoder := ctx.SurfaceView(), ctx.CommandEncoder()
	if view != nil && encoder != nil {
		if err := e.renderer.RenderTo(encoder, e.scene, e.cam, view); err != nil {
			log.Printf("engine: render: %v", err)
		}
	}
	ctx.MarkPreserveContent()

	now := time.Now()
	e.hud.tick(now)
	if err := e.hud.ensure(provider, w, h); err != nil {
		log.Printf("engine: hud setup: %v", err)
	} else if err := e.hud.draw(ctx.RenderTarget()); err != nil {
		log.Printf("engine: hud draw: %v", err)
	}
}

func (e *Engine) release() {
	if e.hud != nil {
		_ = e.hud.close()
	}
	if e.renderer != nil {
		e.renderer.Release()
		e.renderer = nil
	}
	e.world.Destroy()
}
