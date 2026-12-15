package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestTrappedChestViewerPowersAndUnpowersWire(t *testing.T) {
	e := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	chunk.SetBlock(8, 63, 8, inventory.ItemStone)
	chunk.SetBlock(9, 63, 8, inventory.ItemStone)
	e.LoadChunk(world.ChunkPos{}, chunk)
	chest := world.BlockPos{X: 8, Y: 64, Z: 8}
	wire := world.BlockPos{X: 9, Y: 64, Z: 8}
	if !e.SetBlockChecked(chest.X, chest.Y, chest.Z, inventory.ItemTrappedChest) || !e.PlaceBlock(0, wire, inventory.ItemRedstoneDust) {
		t.Fatal("failed to place trapped chest or wire")
	}
	if !e.SetTrappedChestViewer(chest, 1, true) {
		t.Fatal("failed to register first viewer")
	}
	if power, _, ok := inventory.RedstoneWireStateProperties(e.GetBlock(wire.X, wire.Y, wire.Z)); !ok || power != 1 {
		t.Fatalf("wire power with one viewer=(%d,%t), want 1", power, ok)
	}
	if !e.SetTrappedChestViewer(chest, 2, true) {
		t.Fatal("failed to register second viewer")
	}
	if power, _, ok := inventory.RedstoneWireStateProperties(e.GetBlock(wire.X, wire.Y, wire.Z)); !ok || power != 2 {
		t.Fatalf("wire power with two viewers=(%d,%t), want 2", power, ok)
	}
	e.SetTrappedChestViewer(chest, 1, false)
	if power, _, ok := inventory.RedstoneWireStateProperties(e.GetBlock(wire.X, wire.Y, wire.Z)); !ok || power != 1 {
		t.Fatalf("wire power after one viewer closes=(%d,%t), want 1", power, ok)
	}
	e.SetTrappedChestViewer(chest, 2, false)
	if power, _, ok := inventory.RedstoneWireStateProperties(e.GetBlock(wire.X, wire.Y, wire.Z)); !ok || power != 0 {
		t.Fatalf("wire power after all viewers close=(%d,%t), want 0", power, ok)
	}
}

func TestTrappedChestInventoryPersistsAndPairsOnlyWithSameType(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	e := NewEngine()
	if err := e.SetStorage(storage); err != nil {
		t.Fatalf("attach storage: %v", err)
	}
	defer e.CloseStorage()
	first := world.BlockPos{X: 15, Y: 64, Z: 0}
	second := world.BlockPos{X: 16, Y: 64, Z: 0}
	for _, pos := range []world.BlockPos{first, second} {
		cp := pos.ToChunkPos()
		if !e.IsChunkLoadedInDimension(0, cp) {
			e.LoadGeneratedChunk(cp, world.NewChunk(cp))
		}
		if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemTrappedChest) {
			t.Fatalf("place trapped chest at %v", pos)
		}
	}
	if partner, ok := e.ChestPartner(first); !ok || partner != second {
		t.Fatalf("trapped chest partner=(%v,%t), want %v", partner, ok, second)
	}
	if !e.UpdateChest(first, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[4] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 11}
		return chest
	}) {
		t.Fatal("write trapped chest inventory")
	}
	if err := e.SaveAll(); err != nil {
		t.Fatalf("save trapped chest: %v", err)
	}
	for _, pos := range []world.BlockPos{first, second} {
		chunk, err := storage.LoadChunk(pos.ToChunkPos())
		if err != nil {
			t.Fatalf("load saved chunk %v: %v", pos.ToChunkPos(), err)
		}
		entities, err := chunk.BlockEntities()
		if err != nil {
			t.Fatalf("read block entities: %v", err)
		}
		if len(entities) != 1 || entities[0].GetString("id") != "minecraft:trapped_chest" {
			t.Fatalf("saved trapped chest entities at %v = %#v", pos, entities)
		}
	}
	reloaded := NewEngine()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("attach reloaded engine: %v", err)
	}
	defer reloaded.CloseStorage()
	if _, err := reloaded.GetChunkInDimensionWithError(0, first.ToChunkPos()); err != nil {
		t.Fatalf("restore trapped chest chunk: %v", err)
	}
	if got := reloaded.ChestSnapshot(first).Slots[4]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 11}) {
		t.Fatalf("restored trapped chest slot=%+v", got)
	}
	if !reloaded.SetBlockChecked(second.X, second.Y, second.Z, inventory.ItemChest) {
		t.Fatal("replace second trapped chest")
	}
	if _, ok := reloaded.ChestPartner(first); ok {
		t.Fatal("paired normal and trapped chests")
	}
}

func TestTrappedChestPairsRespectVanillaHalfProperties(t *testing.T) {
	engine := NewEngine()
	left, ok := inventory.BlockStateFromNBT("minecraft:trapped_chest", map[string]string{"facing": "north", "type": "left", "waterlogged": "false"})
	if !ok {
		t.Fatal("decode trapped chest left half")
	}
	right, ok := inventory.BlockStateFromNBT("minecraft:trapped_chest", map[string]string{"facing": "north", "type": "right", "waterlogged": "false"})
	if !ok {
		t.Fatal("decode trapped chest right half")
	}
	a, b := world.BlockPos{X: 4, Y: 64, Z: 4}, world.BlockPos{X: 5, Y: 64, Z: 4}
	if !engine.SetBlockChecked(a.X, a.Y, a.Z, left) || !engine.SetBlockChecked(b.X, b.Y, b.Z, right) {
		t.Fatal("place trapped chest halves")
	}
	if partner, paired := engine.ChestPartner(a); !paired || partner != b {
		t.Fatalf("valid trapped chest halves did not pair: partner=%v paired=%t", partner, paired)
	}
	eastFacingRight := inventory.TrappedChestBlockState(1, inventory.TrappedChestTypeRight, false)
	if !engine.SetBlockChecked(b.X, b.Y, b.Z, eastFacingRight) {
		t.Fatal("change right half facing")
	}
	if _, paired := engine.ChestPartner(a); paired {
		t.Fatal("paired trapped chests with incompatible facing")
	}
}
