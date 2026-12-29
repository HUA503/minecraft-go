package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSilkTouchHarvestsBrittleIceAndSculkVein(t *testing.T) {
	for _, test := range []struct {
		name  string
		place func(*Engine, int32, world.BlockPos) bool
		want  int32
	}{
		{
			name: "brittle ice",
			place: func(engine *Engine, playerID int32, pos world.BlockPos) bool {
				return engine.PlaceBlock(playerID, pos, inventory.ItemBrittleIce)
			},
			want: inventory.ItemBrittleIce,
		},
		{
			name: "sculk vein",
			place: func(engine *Engine, playerID int32, pos world.BlockPos) bool {
				return engine.PlaceBlock(playerID, pos, inventory.SculkVeinBlockState(inventory.LichenFaceUp, false))
			},
			want: inventory.ItemSculkVein,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			chunk.SetBlock(8, 63, 8, inventory.ItemStone)
			engine.LoadChunk(world.ChunkPos{}, chunk)
			player := engine.AddPlayer("silk-touch", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 10.5})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			if !test.place(engine, player.ID, pos) {
				t.Fatal("failed to place target block")
			}
			tool := silkTouchPickaxe()
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = tool
			got, broken := engine.BreakBlockWithToolStack(player.ID, pos, tool)
			if !broken || got != test.want {
				t.Fatalf("silk-touch break=(%d,%v), want item %d and broken", got, broken, test.want)
			}
			if engine.GetBlock(pos.X, pos.Y, pos.Z) != inventory.ItemAir {
				t.Fatal("target block was not removed")
			}
			drops := engine.GetItemDrops()
			if len(drops) != 1 || drops[0].ItemID != test.want || drops[0].Count != 1 {
				t.Fatalf("world drops = %+v, want one item %d", drops, test.want)
			}
		})
	}
}

func TestSilkTouchRequiresPositiveEnchantmentLevel(t *testing.T) {
	for _, level := range []int32{0, -1} {
		tool := silkTouchPickaxe()
		levels := tool.Components.Get("minecraft:enchantments").(*nbt.CompoundTag).Get("levels").(*nbt.CompoundTag)
		levels.Put("minecraft:silk_touch", &nbt.IntTag{Value: level})
		if hasSilkTouch(tool) {
			t.Errorf("Silk Touch level %d was treated as active", level)
		}
	}
	if hasSilkTouch(inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1}) {
		t.Fatal("unenchanted pickaxe was treated as Silk Touch")
	}
}

func TestPlayerSelectedItemStackReturnsDetachedComponents(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("detached-tool", [16]byte{2}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = silkTouchPickaxe()
	selected := engine.PlayerSelectedItemStack(player.ID)
	levels := selected.Components.Get("minecraft:enchantments").(*nbt.CompoundTag).Get("levels").(*nbt.CompoundTag)
	levels.Put("minecraft:silk_touch", &nbt.IntTag{Value: 0})
	if !hasSilkTouch(engine.PlayerSelectedItemStack(player.ID)) {
		t.Fatal("mutating the returned selected-stack copy changed the authoritative enchantment")
	}
}

func silkTouchPickaxe() inventory.ItemStack {
	components := nbt.NewCompound()
	enchantments := nbt.NewCompound()
	levels := nbt.NewCompound()
	levels.Put("minecraft:silk_touch", &nbt.IntTag{Value: 1})
	enchantments.Put("levels", levels)
	components.Put("minecraft:enchantments", enchantments)
	return inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1, Components: components}
}
