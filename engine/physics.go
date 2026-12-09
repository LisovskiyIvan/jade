package engine

import (
	box3d "github.com/gataengine/box3d-go"
	"github.com/go-gl/mathgl/mgl32"
	"github.com/gogpu/g3d"
	"github.com/gogpu/gogpu/input"
)

// createWorld builds the physics world and the player capsule.
func createWorld(gravity float32, spawn mgl32.Vec3) (box3d.WorldID, box3d.BodyID) {
	wd := box3d.DefaultWorldDef()
	wd.Gravity = box3d.Vec3{Y: gravity}
	wd.WorkerCount = 2
	world := box3d.CreateWorld(&wd)

	bd := box3d.DefaultBodyDef()
	bd.Type = box3d.DynamicBody
	bd.Position = box3d.Pos{X: spawn.X(), Y: spawn.Y(), Z: spawn.Z()}
	bd.MotionLocks = box3d.MotionLocks{AngularX: true, AngularY: true, AngularZ: true}
	bd.LinearDamping = 0
	bd.EnableSleep = false
	player := world.CreateBody(&bd)

	sd := box3d.DefaultShapeDef()
	sd.Density = 1
	cap := box3d.Capsule{
		Center1: box3d.Vec3{Y: -0.45},
		Center2: box3d.Vec3{Y: 0.45},
		Radius:  0.4,
	}
	player.CreateCapsuleShape(&sd, &cap)
	return world, player
}

func createBoxBody(world box3d.WorldID, center, half mgl32.Vec3, dynamic bool, density float32) box3d.BodyID {
	bd := box3d.DefaultBodyDef()
	if dynamic {
		bd.Type = box3d.DynamicBody
	} else {
		bd.Type = box3d.StaticBody
	}
	bd.Position = box3d.Pos{X: center.X(), Y: center.Y(), Z: center.Z()}
	id := world.CreateBody(&bd)

	hull := box3d.MakeBoxHull(half.X(), half.Y(), half.Z())
	sd := box3d.DefaultShapeDef()
	sd.Density = density
	id.CreateHullShape(&sd, &hull.Base)
	return id
}

// stepPhysics runs a fixed-step simulation, at most five steps per frame.
func (e *Engine) stepPhysics(dt float64) {
	e.acc += dt
	steps := 0
	for e.acc >= fixedStep && steps < 5 {
		wish := e.wishVelocity()
		v := e.player.GetLinearVelocity()
		e.player.SetLinearVelocity(box3d.Vec3{X: wish.X(), Y: v.Y, Z: wish.Z()})

		if e.jumpQueued && e.grounded {
			v = e.player.GetLinearVelocity()
			v.Y = e.cfg.JumpSpeed
			e.player.SetLinearVelocity(v)
			e.jumpQueued = false
		}

		e.world.Step(1.0/60.0, 4)
		e.syncBodies()
		e.grounded = e.checkGrounded()
		e.acc -= fixedStep
		steps++
	}
	if steps == 5 {
		e.acc = 0
	}
	if steps > 0 {
		e.jumpQueued = false
	}
}

// wishVelocity projects WASD onto the camera's horizontal axes.
func (e *Engine) wishVelocity() mgl32.Vec3 {
	kb := e.app.Input().Keyboard()
	sy, cy := sin(e.input.yaw), cos(e.input.yaw)
	forward := mgl32.Vec3{-sy, 0, -cy}
	right := mgl32.Vec3{cy, 0, -sy}

	var wish mgl32.Vec3
	if kb.Pressed(input.KeyW) {
		wish = wish.Add(forward)
	}
	if kb.Pressed(input.KeyS) {
		wish = wish.Sub(forward)
	}
	if kb.Pressed(input.KeyD) {
		wish = wish.Add(right)
	}
	if kb.Pressed(input.KeyA) {
		wish = wish.Sub(right)
	}
	if wish.Len() > 0 {
		wish = wish.Normalize().Mul(e.cfg.MoveSpeed)
	}
	return wish
}

func (e *Engine) syncBodies() {
	for _, b := range e.bodies {
		if !b.Dynamic {
			continue
		}
		p := b.ID.GetPosition()
		b.Node.SetPosition(g3d.Vec3{X: p.X, Y: p.Y, Z: p.Z})
		q := b.ID.GetRotation()
		b.Node.SetRotation(g3d.Quat{X: q.V.X, Y: q.V.Y, Z: q.V.Z, W: q.S}.ToEuler())
	}
}

func (e *Engine) checkGrounded() bool {
	n := e.player.GetContactCapacity()
	if n > len(e.contacts) {
		e.contacts = make([]box3d.ContactData, n)
	}
	count := e.player.GetContactData(e.contacts)
	for i := 0; i < count; i++ {
		cd := e.contacts[i]
		for j := int32(0); j < cd.ManifoldCount; j++ {
			m := cd.Manifolds[j]
			if m.Normal.Y <= 0.5 {
				continue
			}
			for k := int32(0); k < m.PointCount; k++ {
				if m.Points[k].TotalNormalImpulse > 0 {
					return true
				}
			}
		}
	}
	return false
}
