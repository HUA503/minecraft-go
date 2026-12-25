package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func crafterRecipeGrid(count int) inventory.CrafterBlockEntity {
	ids := [...]int32{
		inventory.ItemIronIngot, inventory.ItemIronIngot, inventory.ItemIronIngot,
		inventory.ItemIronIngot, inventory.ItemCraftingTable, inventory.ItemIronIngot,
		inventory.ItemRedstoneDust, inventory.ItemDropper, inventory.ItemRedstoneDust,
	}
	var crafter inventory.CrafterBlockEntity
	for slot, id := range ids {
		crafter.Slots[slot] = inventory.ItemStack{ItemID: id, Count: count}
	}
	return crafter
}

func TestCrafterCraftsOncePerRedstoneRisingEdge(t *testing.T) {
	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CrafterBlockState(inventory.PistonFacingEast, false)) {
		t.Fatal("failed to place crafter")
	}
	if !engine.UpdateCrafter(pos, func(inventory.CrafterBlockEntity) inventory.CrafterBlockEntity {
		return crafterRecipeGrid(2)
	}) {
		t.Fatal("failed to set crafter input grid")
	}
	engine.SetBlock(pos.X, pos.Y, pos.Z-1, 76)
	engine.Tick()
	if _, triggered, ok := inventory.CrafterStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || !triggered {
		t.Fatalf("crafter state did not latch triggered on rising edge: triggered=%t ok=%t", triggered, ok)
	}
	if got := engine.CrafterSnapshot(pos); got.Slots[0].Count != 1 {
		t.Fatalf("first pulse input count=%d, want 1", got.Slots[0].Count)
	}
	if len(engine.ItemDrops) != 1 {
		t.Fatalf("first pulse produced %d item entities, want one", len(engine.ItemDrops))
	}
	for _, drop := range engine.ItemDrops {
		if drop.ItemID != inventory.ItemCrafter || drop.Count != 1 || drop.Position.X <= float64(pos.X+1) {
			t.Fatalf("crafter output drop=%+v, expected one crafter ejected through east face", drop)
		}
	}
	engine.Tick()
	if len(engine.ItemDrops) != 1 || engine.CrafterSnapshot(pos).Slots[0].Count != 1 {
		t.Fatal("continuous redstone power crafted more than once")
	}
	engine.SetBlock(pos.X, pos.Y, pos.Z-1, inventory.ItemAir)
	engine.Tick()
	if _, triggered, ok := inventory.CrafterStateProperties(engine.GetBlock(pos.X, pos.Y, pos.Z)); !ok || triggered {
		t.Fatalf("crafter did not clear triggered bit after power fell: triggered=%t ok=%t", triggered, ok)
	}
	engine.SetBlock(pos.X, pos.Y, pos.Z-1, 76)
	engine.Tick()
	craftedOutputs := 0
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemCrafter {
			craftedOutputs += drop.Count
		}
	}
	if craftedOutputs != 2 || engine.CrafterSnapshot(pos).Slots[0].Count != 0 {
		t.Fatal("second redstone rising edge did not craft once from remaining ingredients")
	}
}

func TestCrafterSlotsDisabledMaskAndItemsPersistAcrossChunkReload(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	engine := NewEngine()
	defer engine.CloseStorage()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	pos := world.BlockPos{X: -2, Y: 64, Z: 7}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CrafterBlockState(inventory.PistonFacingNorth, false)) {
		t.Fatal("failed to set crafter block")
	}
	if !engine.UpdateCrafter(pos, func(crafter inventory.CrafterBlockEntity) inventory.CrafterBlockEntity {
		crafter.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 13}
		crafter.Slots[4] = inventory.ItemStack{ItemID: inventory.ItemCraftingTable, Count: 1}
		crafter.Slots[7] = inventory.ItemStack{ItemID: inventory.ItemDropper, Count: 1}
		if !crafter.SetSlotDisabled(2, true) || !crafter.SetSlotDisabled(8, true) {
			return inventory.CrafterBlockEntity{}
		}
		return crafter
	}) {
		t.Fatal("failed to set crafter contents")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save crafter chunk: %v", err)
	}
	saved, err := storage.LoadChunk(pos.ToChunkPos())
	if err != nil {
		t.Fatalf("load saved chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].GetString("id") != "minecraft:crafter" {
		t.Fatalf("saved crafter block entities=%#v err=%v", entities, err)
	}
	if mask, ok := entities[0].Get("disabled_slots").(*nbt.IntTag); !ok || mask.Value != ((1<<2)|(1<<8)) {
		t.Fatalf("saved disabled_slots=%#v, want bits 2 and 8", entities[0].Get("disabled_slots"))
	}
	reloaded := NewEngine()
	defer reloaded.CloseStorage()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("set reloaded storage: %v", err)
	}
	if _, err := reloaded.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatalf("load crafter chunk into engine: %v", err)
	}
	got := reloaded.CrafterSnapshot(pos)
	if got.DisabledSlots != ((1<<2)|(1<<8)) || got.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 13}) ||
		got.Slots[4] != (inventory.ItemStack{ItemID: inventory.ItemCraftingTable, Count: 1}) || got.Slots[7] != (inventory.ItemStack{ItemID: inventory.ItemDropper, Count: 1}) {
		t.Fatalf("reloaded crafter=%+v", got)
	}
}

func TestBreakingCrafterDropsItsInventory(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.CrafterBlockState(inventory.PistonFacingNorth, false))
	engine.UpdateCrafter(pos, func(crafter inventory.CrafterBlockEntity) inventory.CrafterBlockEntity {
		crafter.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 7}
		return crafter
	})
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ItemAir)
	if got := engine.CrafterSnapshot(pos); got != (inventory.CrafterBlockEntity{}) {
		t.Fatalf("removed crafter still has inventory: %+v", got)
	}
	found := false
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemIronIngot && drop.Count == 7 {
			found = true
		}
	}
	if !found {
		t.Fatalf("breaking crafter did not drop its seven iron ingots: %+v", engine.ItemDrops)
	}
}
