package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestNetherWartPlantGrowBoneMealAndSupport(t *testing.T) {
	for _, dimension := range []int{0, 1, 2} {
		t.Run(map[int]string{0: "overworld", 1: "nether", 2: "end"}[dimension], func(t *testing.T) {
			engine := NewEngine()
			chunkPos := world.ChunkPos{}
			chunk := world.NewChunk(chunkPos)
			engine.DimensionWorlds[dimension][chunkPos] = chunk
			if dimension != 0 {
				engine.SwitchDimension(dimension)
			}
			player := engine.AddPlayer("wart farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
			soil := world.BlockPos{X: 8, Y: 63, Z: 8}
			crop := world.BlockPos{X: 8, Y: 64, Z: 8}
			chunk.SetBlock(soil.X, soil.Y, soil.Z, inventory.ItemSoulSand)
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemNetherWart, Count: 2}
			if !engine.PlantCrop(player.ID, soil, inventory.CropNetherWart) {
				t.Fatal("nether wart did not plant on soul sand")
			}
			if got := player.Inventory.Slots[0].Count; got != 1 {
				t.Fatalf("wart count after planting = %d, want 1", got)
			}
			engine.mu.Lock()
			for i := 0; i < 2000; i++ {
				state := engine.getBlockLocked(crop.X, crop.Y, crop.Z)
				engine.randomTickCropLocked(crop, state)
			}
			state := engine.getBlockLocked(crop.X, crop.Y, crop.Z)
			kind, age, ok := inventory.CropStateProperties(state)
			engine.mu.Unlock()
			if !ok || kind != inventory.CropNetherWart || age != inventory.CropMaxAge(kind) {
				t.Fatalf("wart growth state = kind %d age %d valid %v", kind, age, ok)
			}
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 1}
			if _, used := engine.UseBoneMealOnCrop(player.ID, crop); used {
				t.Fatal("bone meal unexpectedly grew nether wart")
			}
			if got := player.Inventory.Slots[0].Count; got != 1 {
				t.Fatalf("bone meal count after rejected use = %d, want 1", got)
			}
			chunk.SetBlock(soil.X, soil.Y, soil.Z, inventory.ItemDirt)
			engine.removeUnsupportedCropAbove(player.ID, soil, false)
			if engine.GetBlock(crop.X, crop.Y, crop.Z) != 0 {
				t.Fatal("nether wart survived removal of its soul sand support")
			}
		})
	}
}

func TestNetherWartDropsAndChunkRoundTrip(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for age := 0; age <= inventory.CropMaxAge(inventory.CropNetherWart); age++ {
		state := inventory.CropBlockState(inventory.CropNetherWart, age)
		name, props, ok := inventory.BlockStateNBT(state)
		if !ok || name != "minecraft:nether_wart" {
			t.Fatalf("wart state NBT = %q %v (ok=%v)", name, props, ok)
		}
		restored, ok := inventory.BlockStateFromNBT(name, props)
		if !ok || restored != state {
			t.Fatalf("wart age %d NBT round trip = %d (ok=%v), want %d", age, restored, ok, state)
		}
		engine.SetBlock(pos.X, pos.Y, pos.Z, state)
		chunk, err := world.ChunkFromNBT(engine.World[chunkPos].ToNBT())
		if err != nil || chunk.GetBlock(pos.X, pos.Y, pos.Z) != state {
			t.Fatalf("wart age %d chunk round trip failed: err=%v", age, err)
		}
	}
	for fortune := 0; fortune <= 3; fortune++ {
		engine.mu.Lock()
		engine.randomTickState = 1
		engine.mu.Unlock()
		drops := engine.rollCropDrops(inventory.CropNetherWart, 3, fortune)
		if len(drops) != 1 || drops[0].ItemID != inventory.ItemNetherWart || drops[0].Count < 2 || drops[0].Count > min(4+fortune, 7) {
			t.Fatalf("fortune %d mature wart drops = %#v", fortune, drops)
		}
	}
	if drops := engine.rollCropDrops(inventory.CropNetherWart, 2, 3); len(drops) != 1 || drops[0].Count != 1 {
		t.Fatalf("immature wart drops = %#v, want one wart", drops)
	}
}
