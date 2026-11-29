package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestShovelFlattensSoilAndWearsOnlyOnSuccess(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("path maker", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemStoneShovel, Count: 1}
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.ItemDirt)
	if !engine.UseShovelOnDirtPath(player.ID, soil) {
		t.Fatal("stone shovel did not flatten dirt")
	}
	if got := engine.GetBlock(soil.X, soil.Y, soil.Z); got != inventory.ItemDirtPath {
		t.Fatalf("flattened soil = %d, want dirt path", got)
	}
	if got := player.Inventory.Slots[0].Damage; got != 1 {
		t.Fatalf("shovel damage = %d, want 1", got)
	}

	blocked := world.BlockPos{X: 9, Y: 63, Z: 8}
	engine.SetBlock(blocked.X, blocked.Y, blocked.Z, inventory.ItemGrass)
	engine.SetBlock(blocked.X, blocked.Y+1, blocked.Z, inventory.ItemStone)
	damageBefore := player.Inventory.Slots[0].Damage
	if engine.UseShovelOnDirtPath(player.ID, blocked) {
		t.Fatal("shovel flattened soil with a solid block immediately above it")
	}
	if engine.GetBlock(blocked.X, blocked.Y, blocked.Z) != inventory.ItemGrass || player.Inventory.Slots[0].Damage != damageBefore {
		t.Fatal("rejected flattening changed the soil or shovel")
	}
}

func TestDirtPathTurnsToDirtWhenSupportIsMinedAndDropsDirt(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("miner", [16]byte{}, Vec3{X: 8.5, Y: 65, Z: 8.5})
	support := world.BlockPos{X: 8, Y: 63, Z: 8}
	path := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(support.X, support.Y, support.Z, inventory.ItemStone)
	engine.SetBlock(path.X, path.Y, path.Z, inventory.ItemDirtPath)
	engine.BreakBlock(player.ID, support)
	if got := engine.GetBlock(path.X, path.Y, path.Z); got != inventory.ItemDirt {
		t.Fatalf("unsupported dirt path became %d, want dirt", got)
	}

	engine.SetBlock(path.X, path.Y, path.Z, inventory.ItemDirtPath)
	if drop := engine.BreakBlock(player.ID, path); drop != inventory.ItemDirt {
		t.Fatalf("breaking dirt path dropped %d, want dirt", drop)
	}
}

func TestCreativeShovelFlattensWithoutDurabilityLoss(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("creative", [16]byte{}, Vec3{X: 8.5, Y: 64, Z: 8.5})
	player.GameMode = 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWoodenShovel, Count: 1}
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.ItemGrass)
	if !engine.UseShovelOnDirtPath(player.ID, soil) {
		t.Fatal("creative shovel did not flatten grass")
	}
	if player.Inventory.Slots[0].Damage != 0 {
		t.Fatalf("creative shovel took durability damage: %d", player.Inventory.Slots[0].Damage)
	}
}
