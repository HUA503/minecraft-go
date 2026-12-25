package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestFrostbiteZombieModelRenders(t *testing.T) {
	fb := render.NewFramebuffer(320, 240)
	client := &Client{
		framebuf: fb,
		camera:   render.NewCamera(8.0, 66.0, 8.0),
		engine:   sim.NewEngine(),
	}
	mob := client.engine.SpawnMob(sim.MobFrostbite, sim.Vec3{X: 8.5, Y: 65, Z: 10.5})
	if mob == nil {
		t.Fatal("failed to create frostbite render fixture")
	}
	mob.IceBallAmmo = 1
	fb.Clear(0xFF87CEEB)
	client.drawMob(mob)

	pixels := 0
	for _, color := range fb.Color {
		if color != 0xFF87CEEB {
			pixels++
		}
	}
	if pixels < 50 {
		t.Fatalf("rendered frostbite pixels=%d, want visible zombie model", pixels)
	}
}
