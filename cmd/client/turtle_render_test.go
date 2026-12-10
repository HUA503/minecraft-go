package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestBabyTurtleHasOfficialTextureAndRendersHeadlessly(t *testing.T) {
	texture, ok := render.GetOfficialImage("entity/turtle/turtle.png")
	if !ok || texture == nil || texture.Width != 128 || texture.Height != 64 {
		t.Fatalf("turtle texture = (%v, %v), want decoded 128x64 official asset", texture, ok)
	}
	frame := render.NewFramebuffer(320, 240)
	frame.Clear(0xFF87CEEB)
	client := &Client{
		framebuf: frame,
		camera:   render.NewCamera(0, 65.5, 0),
		engine:   sim.NewEngine(),
	}
	before := append([]uint32(nil), frame.Color...)
	turtle := client.engine.SpawnMob(sim.MobTurtle, sim.Vec3{X: 0, Y: 64, Z: 4})
	if turtle == nil {
		t.Fatal("failed to create turtle for renderer check")
	}
	turtle.IsBaby = true
	client.drawMob(turtle)
	for index, pixel := range frame.Color {
		if pixel != before[index] {
			return
		}
	}
	t.Fatal("drawing the baby turtle did not change any framebuffer pixels")
}
