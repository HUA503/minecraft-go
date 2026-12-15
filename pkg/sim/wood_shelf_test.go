package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestWoodShelfSwapsSelectedStackAndCreativeReplacesSlot(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 12, Y: 66, Z: 12}
	cp := pos.ToChunkPos()
	e.LoadGeneratedChunk(cp, world.NewChunk(cp))
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.FirstWoodShelfItem) {
		t.Fatal("place wood shelf")
	}
	player := e.AddPlayer("wood-shelf", [16]byte{}, Vec3{X: 12, Y: 66, Z: 12})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 7}
	if !e.UpdateChest(pos, func(shelf inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		shelf.Slots[1] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}
		return shelf
	}) {
		t.Fatal("seed shelf slot")
	}
	if !e.UseWoodShelfSlot(player.ID, pos, 1) {
		t.Fatal("survival shelf interaction failed")
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 3}) {
		t.Fatalf("survival selected stack=%+v, want shelf stack", got)
	}
	if got := e.ChestSnapshot(pos).Slots[1]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 7}) {
		t.Fatalf("survival shelf slot=%+v, want selected stack", got)
	}

	player.GameMode = 1
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemEmerald, Count: 5}
	if !e.UseWoodShelfSlot(player.ID, pos, 1) {
		t.Fatal("creative shelf interaction failed")
	}
	if got := player.Inventory.Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemEmerald, Count: 5}) {
		t.Fatalf("creative selected stack=%+v, want unchanged", got)
	}
	if got := e.ChestSnapshot(pos).Slots[1]; got != (inventory.ItemStack{ItemID: inventory.ItemEmerald, Count: 5}) {
		t.Fatalf("creative shelf slot=%+v, want selected stack", got)
	}
}

func TestPoweredWoodShelfSwapsThreeSlotsAndTracksRedstone(t *testing.T) {
	e := NewEngine()
	shelfPos := world.BlockPos{X: 14, Y: 66, Z: 14}
	leverPos := world.BlockPos{X: shelfPos.X + 1, Y: shelfPos.Y, Z: shelfPos.Z}
	cp := shelfPos.ToChunkPos()
	e.LoadGeneratedChunk(cp, world.NewChunk(cp))
	e.SetBlock(shelfPos.X, shelfPos.Y, shelfPos.Z, inventory.WoodShelfBlockState(inventory.FirstWoodShelfItem, inventory.WoodShelfFacingNorth, false))
	player := e.AddPlayer("powered-wood-shelf", [16]byte{}, Vec3{X: 14, Y: 66, Z: 14})
	for i := 0; i < 3; i++ {
		player.Inventory.Slots[6+i] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: i + 1}
	}
	if !e.UpdateChest(shelfPos, func(shelf inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		for i := 0; i < 3; i++ {
			shelf.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: i + 4}
		}
		return shelf
	}) {
		t.Fatal("seed powered shelf")
	}
	e.SetBlock(leverPos.X, leverPos.Y, leverPos.Z, inventory.LeverBlockState(inventory.LeverFaceFloor, inventory.WoodShelfFacingNorth, true))
	state := e.GetBlock(shelfPos.X, shelfPos.Y, shelfPos.Z)
	if _, _, powered, ok := inventory.WoodShelfStateProperties(state); !ok || !powered {
		t.Fatalf("shelf did not power from adjacent lever: state=%d properties=(%v,%v)", state, powered, ok)
	}
	if !e.UseWoodShelfSlot(player.ID, shelfPos, 0) {
		t.Fatal("powered bulk interaction failed")
	}
	for i := 0; i < 3; i++ {
		if got, want := player.Inventory.Slots[6+i], (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: i + 4}); got != want {
			t.Errorf("hotbar slot %d=%+v, want %+v", 6+i, got, want)
		}
		if got, want := e.ChestSnapshot(shelfPos).Slots[i], (inventory.ItemStack{ItemID: inventory.ItemApple, Count: i + 1}); got != want {
			t.Errorf("shelf slot %d=%+v, want %+v", i, got, want)
		}
	}
	e.SetBlock(leverPos.X, leverPos.Y, leverPos.Z, inventory.LeverBlockState(inventory.LeverFaceFloor, inventory.WoodShelfFacingNorth, false))
	state = e.GetBlock(shelfPos.X, shelfPos.Y, shelfPos.Z)
	if _, _, powered, ok := inventory.WoodShelfStateProperties(state); !ok || powered {
		t.Fatalf("shelf did not unpower after lever off: state=%d properties=(%v,%v)", state, powered, ok)
	}
}

func TestWoodShelfContentsPersistAsVanillaShelfBlockEntity(t *testing.T) {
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
	pos := world.BlockPos{X: -17, Y: 65, Z: 49}
	cp := pos.ToChunkPos()
	e.LoadGeneratedChunk(cp, world.NewChunk(cp))
	if !e.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.FirstWoodShelfItem+3) {
		t.Fatal("place birch shelf")
	}
	components := nbt.NewCompound()
	components.Put("custom_name", &nbt.StringTag{Value: "收藏"})
	if !e.UpdateChest(pos, func(shelf inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		shelf.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 12, Components: components}
		shelf.Slots[2] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 4}
		return shelf
	}) {
		t.Fatal("store shelf contents")
	}
	if err := e.SaveAll(); err != nil {
		t.Fatalf("save shelf: %v", err)
	}
	saved, err := storage.LoadChunk(cp)
	if err != nil {
		t.Fatalf("load saved chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].GetString("id") != "minecraft:shelf" {
		t.Fatalf("shelf block entities=%#v err=%v", entities, err)
	}

	reloaded := NewEngine()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("attach reloaded engine: %v", err)
	}
	defer reloaded.CloseStorage()
	if _, err := reloaded.GetChunkInDimensionWithError(0, cp); err != nil {
		t.Fatalf("load shelf chunk: %v", err)
	}
	got := reloaded.ChestSnapshot(pos)
	if got.Slots[0].ItemID != inventory.ItemDiamond || got.Slots[0].Count != 12 || got.Slots[0].Components == nil ||
		got.Slots[0].Components.GetString("custom_name") != "收藏" || got.Slots[2] != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 4}) {
		t.Fatalf("restored shelf contents=%+v", got.Slots[:3])
	}
}

func TestWoodShelfRejectsSlotsOutsideThreeVisiblePositions(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 1, Y: 64, Z: 1}
	e.SetBlock(pos.X, pos.Y, pos.Z, inventory.FirstWoodShelfItem)
	if e.UpdateChest(pos, func(shelf inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		shelf.Slots[inventory.WoodShelfSlotCount] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 1}
		return shelf
	}) {
		t.Fatal("accepted an item in an invalid shelf slot")
	}
}

func TestWoodShelfDisplaySnapshotsIncludeStoredItemsOnlyAndAreDetached(t *testing.T) {
	e := NewEngine()
	first := world.BlockPos{X: 1, Y: 64, Z: 2}
	second := world.BlockPos{X: 3, Y: 64, Z: 2}
	chestPos := world.BlockPos{X: 5, Y: 64, Z: 2}
	e.SetBlock(first.X, first.Y, first.Z, inventory.WoodShelfPlacementState(inventory.FirstWoodShelfItem, 0))
	e.SetBlock(second.X, second.Y, second.Z, inventory.WoodShelfPlacementState(inventory.FirstWoodShelfItem+1, 90))
	e.SetBlock(chestPos.X, chestPos.Y, chestPos.Z, inventory.ItemChest)
	if !e.UpdateChest(second, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[2] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 4}
		return chest
	}) {
		t.Fatal("seed second shelf")
	}
	if !e.UpdateChest(chestPos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 1}
		return chest
	}) {
		t.Fatal("seed chest")
	}
	displays := e.GetWoodShelfDisplays()
	if len(displays) != 1 || displays[0].Position != second || displays[0].Items[2] != inventory.ItemDiamond {
		t.Fatalf("shelf display snapshots=%+v", displays)
	}
	displays[0].Items[2] = inventory.ItemAir
	if got := e.ChestSnapshot(second).Slots[2].ItemID; got != inventory.ItemDiamond {
		t.Fatalf("mutating display snapshot changed stored item ID to %d", got)
	}
}
