package main

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/render"
	"github.com/HUA503/minecraft-go/pkg/sim"
)

func TestClientMobAndHUDRender(t *testing.T) {
	width := 320
	height := 240
	fb := render.NewFramebuffer(width, height)
	cam := render.NewCamera(8.0, 66.62, 8.0)
	cam.Yaw = 35.0
	cam.Pitch = 10.0

	client := &Client{
		framebuf: fb,
		camera:   cam,
		isLocal:  true,
		engine:   sim.NewEngine(),
	}

	pigPos := sim.Vec3{X: 11.0, Y: 65.0, Z: 12.0}
	pig := client.engine.SpawnMob(sim.MobPig, pigPos)
	pig.Yaw = 135.0
	pig.Pitch = 0

	fb.Clear(0xFF87CEEB)
	client.drawMob(pig)

	// Verify mob rendered pixels
	var mobPixels int
	for _, c := range fb.Color {
		if c != 0xFF87CEEB {
			mobPixels++
		}
	}
	if mobPixels < 100 {
		t.Errorf("expected textured pig to render at least 100 pixels, got %d", mobPixels)
	}

	rabbit := client.engine.SpawnMob(sim.MobRabbit, sim.Vec3{X: 11.0, Y: 65.0, Z: 12.0})
	if rabbit == nil {
		t.Fatal("failed to create rabbit render fixture")
	}
	fb.Clear(0xFF87CEEB)
	client.drawMob(rabbit)
	var rabbitPixels int
	for _, color := range fb.Color {
		if color != 0xFF87CEEB {
			rabbitPixels++
		}
	}
	if rabbitPixels < 30 {
		t.Errorf("expected the textured rabbit model to render at least 30 pixels, got %d", rabbitPixels)
	}

	bat := client.engine.SpawnMob(sim.MobBat, sim.Vec3{X: 11.0, Y: 65.0, Z: 12.0})
	if bat == nil {
		t.Fatal("failed to create bat render fixture")
	}
	fb.Clear(0xFF87CEEB)
	client.drawMob(bat)
	var batPixels int
	for _, color := range fb.Color {
		if color != 0xFF87CEEB {
			batPixels++
		}
	}
	if batPixels < 30 {
		t.Errorf("expected the textured bat model to render at least 30 pixels, got %d", batPixels)
	}

	caveSpider := client.engine.SpawnMob(sim.MobCaveSpider, sim.Vec3{X: 11.0, Y: 65.0, Z: 12.0})
	if caveSpider == nil {
		t.Fatal("failed to create cave spider render fixture")
	}
	fb.Clear(0xFF87CEEB)
	client.drawMob(caveSpider)
	var caveSpiderPixels int
	for _, color := range fb.Color {
		if color != 0xFF87CEEB {
			caveSpiderPixels++
		}
	}
	if caveSpiderPixels < 20 {
		t.Errorf("expected cave spider model to render at least 20 pixels, got %d", caveSpiderPixels)
	}

	zombieVillager := client.engine.SpawnMob(sim.MobZombieVillager, sim.Vec3{X: 11.0, Y: 65.0, Z: 12.0})
	if zombieVillager == nil {
		t.Fatal("failed to create zombie villager render fixture")
	}
	fb.Clear(0xFF87CEEB)
	client.drawMob(zombieVillager)
	var zombieVillagerPixels int
	for _, color := range fb.Color {
		if color != 0xFF87CEEB {
			zombieVillagerPixels++
		}
	}
	if zombieVillagerPixels < 50 {
		t.Errorf("expected textured zombie villager model to render at least 50 pixels, got %d", zombieVillagerPixels)
	}

	// Verify HUD rendering
	var slots [9]inventory.ItemStack
	slots[0] = inventory.ItemStack{ItemID: 270, Count: 1} // Wooden pickaxe
	slots[1] = inventory.ItemStack{ItemID: 1, Count: 64}  // Stone
	client.framebuf.DrawFullHUD(0, 14.0, 16, 0.5, 5, 0, slots)

	var hudPixels int
	for _, c := range fb.Color {
		if c != 0xFF87CEEB {
			hudPixels++
		}
	}
	if hudPixels <= mobPixels+200 {
		t.Errorf("expected HUD to add at least 200 pixels, total=%d mob=%d", hudPixels, mobPixels)
	}
}

func TestSlimeCubeRendersInFallbackColors(t *testing.T) {
	fb := render.NewFramebuffer(320, 240)
	client := &Client{
		framebuf: fb,
		camera:   render.NewCamera(8.0, 66.0, 8.0),
		engine:   sim.NewEngine(),
	}
	slime := client.engine.SpawnMob(sim.MobSlime, sim.Vec3{X: 8.5, Y: 65, Z: 10.5})
	if slime == nil {
		t.Fatal("failed to create slime render fixture")
	}
	fb.Clear(0xFF87CEEB)
	client.drawMob(slime)
	pixels := 0
	for _, color := range fb.Color {
		if color != 0xFF87CEEB {
			pixels++
		}
	}
	if pixels < 20 {
		t.Fatalf("rendered slime pixels=%d, want visible slime cube", pixels)
	}
}

func TestBeeTextureAndModelRender(t *testing.T) {
	image, ok := render.GetOfficialImage("entity/bee/bee.png")
	if !ok || image == nil || image.Width != 64 || image.Height != 64 {
		t.Fatalf("bee texture=%v exists=%v, want bundled 64x64 texture", image, ok)
	}
	fb := render.NewFramebuffer(320, 240)
	client := &Client{framebuf: fb, camera: render.NewCamera(8.0, 66.0, 8.0), engine: sim.NewEngine()}
	bee := client.engine.SpawnMob(sim.MobBee, sim.Vec3{X: 8.5, Y: 65, Z: 10.5})
	if bee == nil {
		t.Fatal("failed to create bee render fixture")
	}
	fb.Clear(0xFF87CEEB)
	client.drawMob(bee)
	pixels := 0
	for _, color := range fb.Color {
		if color != 0xFF87CEEB {
			pixels++
		}
	}
	if pixels < 20 {
		t.Fatalf("rendered bee pixels=%d, want visible bee model", pixels)
	}
}
