package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestShearMobInFrontDropsWoolAndWearsShears(t *testing.T) {
	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	player := engine.AddPlayer("shearer", [16]byte{}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemShears, Count: 1}
	sheep := engine.SpawnMob(MobSheep, Vec3{X: 0.5, Y: 64, Z: 2.5})
	if sheep == nil {
		t.Fatal("failed to spawn sheep")
	}
	_, targeted, sheared := engine.ShearMobInFront(player.ID, Vec3{X: 0.5, Y: 65, Z: 0.5}, Vec3{Z: 1}, 5)
	if !targeted || !sheared || !sheep.Sheared {
		t.Fatalf("shear result=(targeted:%v sheared:%v state:%v)", targeted, sheared, sheep.Sheared)
	}
	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ItemID != 35 || drops[0].Count < 1 || drops[0].Count > 3 {
		t.Fatalf("shearing drops=%+v, want 1-3 white wool", drops)
	}
	if got := player.Inventory.Slots[0].Damage; got != 1 {
		t.Fatalf("shears damage=%d, want 1", got)
	}
	_, targeted, sheared = engine.ShearMobInFront(player.ID, Vec3{X: 0.5, Y: 65, Z: 0.5}, Vec3{Z: 1}, 5)
	if !targeted || sheared || len(engine.GetItemDrops()) != 1 || player.Inventory.Slots[0].Damage != 1 {
		t.Fatalf("second shear targeted=%v sheared=%v drops=%+v shears=%+v", targeted, sheared, engine.GetItemDrops(), player.Inventory.Slots[0])
	}
}

func TestShearedSheepDeathAndGrassRegrowth(t *testing.T) {
	sheep := NewMobEntity(1, MobSheep, Vec3{X: 0.5, Y: 64, Z: 0.5})
	sheep.Sheared = true
	for _, drop := range sheep.DeathDrops() {
		if drop.ItemID == 35 {
			t.Fatal("sheared sheep death drops included wool")
		}
	}

	engine := NewEngine()
	defer engine.CloseStorage()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	engine.SetBlock(0, 63, 0, inventory.ItemGrass)
	sheep.Position = Vec3{X: 0.5, Y: 64, Z: 0.5}
	sheep.IsIdle = true
	sheep.Sheared = true
	engine.TickCount = int64(uint32(sheep.ID) % 100)
	sheep.tickPassiveAI(engine, engine.GetBlock)
	if sheep.Sheared {
		t.Fatal("sheep did not regrow wool while grazing grass")
	}
	if got := engine.GetBlock(0, 63, 0); got != inventory.ItemDirt {
		t.Fatalf("grazed block=%d, want dirt", got)
	}
}
