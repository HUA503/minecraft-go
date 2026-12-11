package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestHopperPlacementConsumesItemAndStoresDefaultState(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("hopper-place", [16]byte{49}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 10, Y: 64, Z: 10}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) {
		t.Fatal("failed to set hopper support")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemHopper, Count: 2}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemHopper) {
		t.Fatal("failed to place hopper")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.HopperBlockState(inventory.HopperFacingDown, true) {
		t.Fatalf("placed hopper state=%d", got)
	}
	if got := player.Inventory.GetSelectedItem(); got.ItemID != inventory.ItemHopper || got.Count != 1 {
		t.Fatalf("hopper placement inventory=%+v, want one hopper", got)
	}
}

func TestHopperInventoryPersistsInStandardChunkBlockEntities(t *testing.T) {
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
	pos := world.BlockPos{X: 7, Y: 64, Z: -2}
	state := inventory.HopperBlockState(inventory.HopperFacingWest, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("failed to set hopper block")
	}
	if !engine.UpdateHopper(pos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
		hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 23}
		hopper.Slots[4] = inventory.ItemStack{ItemID: inventory.ItemIronPickaxe, Count: 1, Damage: 12}
		nestedComponents := nbt.NewCompound()
		customName := nbt.NewCompound()
		customName.Put("text", &nbt.StringTag{Value: "Preserve me"})
		nestedComponents.Put("minecraft:custom_name", customName)
		bundleComponents := nbt.NewCompound()
		bundleData := nbt.NewCompound()
		bundleData.Put("test", &nbt.StringTag{Value: "hopper"})
		bundleComponents.Put("minecraft:custom_data", bundleData)
		hopper.Slots[2] = inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{
			{ItemID: inventory.ItemIronPickaxe, Count: 1, Damage: 42, Components: nestedComponents},
		}, BundleContentCount: 1, Components: bundleComponents}
		hopper.TransferCooldown = 5
		return hopper
	}) {
		t.Fatal("valid hopper contents were rejected")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save hopper chunk: %v", err)
	}
	saved, err := storage.LoadChunk(pos.ToChunkPos())
	if err != nil {
		t.Fatalf("read saved hopper chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].GetString("id") != "minecraft:hopper" {
		t.Fatalf("saved hopper block entities=%#v err=%v", entities, err)
	}
	items, ok := entities[0].Get("Items").(*nbt.ListTag)
	if !ok || len(items.Elements) != 3 {
		t.Fatalf("saved hopper Items=%#v", entities[0].Get("Items"))
	}
	var bundleFound bool
	for _, raw := range items.Elements {
		item := raw.(*nbt.CompoundTag)
		if item.GetString("id") != "minecraft:bundle" {
			continue
		}
		components, ok := item.Get("components").(*nbt.CompoundTag)
		if !ok {
			t.Fatal("saved bundle has no components")
		}
		contents, ok := components.Get("minecraft:bundle_contents").(*nbt.ListTag)
		if !ok || len(contents.Elements) != 1 {
			t.Fatalf("saved bundle contents=%#v", components.Get("minecraft:bundle_contents"))
		}
		nested, ok := contents.Elements[0].(*nbt.CompoundTag)
		if !ok {
			t.Fatal("saved bundle entry is not a compound")
		}
		nestedComponents, ok := nested.Get("components").(*nbt.CompoundTag)
		if !ok || nestedComponents.Get("minecraft:custom_name") == nil {
			t.Fatal("saved bundle item lost its custom name component")
		}
		bundleFound = true
	}
	if !bundleFound {
		t.Fatal("hopper save omitted its bundle")
	}
	reloaded := NewEngine()
	defer reloaded.CloseStorage()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("set reloaded storage: %v", err)
	}
	if _, err := reloaded.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatalf("load hopper chunk: %v", err)
	}
	got := reloaded.HopperSnapshot(pos)
	wantNestedName := "Preserve me"
	gotBundle := got.Slots[2]
	if got.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 23}) ||
		gotBundle.ItemID != inventory.ItemBundle || gotBundle.Count != 1 || gotBundle.BundleContentCount != 1 ||
		gotBundle.Components == nil || gotBundle.Components.Get("minecraft:custom_data").(*nbt.CompoundTag).GetString("test") != "hopper" ||
		gotBundle.BundleContents[0].ItemID != inventory.ItemIronPickaxe || gotBundle.BundleContents[0].Damage != 42 ||
		gotBundle.BundleContents[0].Components == nil ||
		gotBundle.BundleContents[0].Components.Get("minecraft:custom_name").(*nbt.CompoundTag).GetString("text") != wantNestedName ||
		got.Slots[4] != (inventory.ItemStack{ItemID: inventory.ItemIronPickaxe, Count: 1, Damage: 12}) || got.TransferCooldown != 5 {
		t.Fatalf("loaded hopper inventory=%+v", got)
	}
}

func TestUpdateHopperReportsRejectedTransactions(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
	if !engine.UpdateHopper(pos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
		hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2}
		return hopper
	}) {
		t.Fatal("valid hopper update was rejected")
	}
	if !engine.UpdateHopper(pos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
		hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{{ItemID: inventory.ItemDiamond, Count: 3}}, BundleContentCount: 1}
		return hopper
	}) {
		t.Fatal("valid bundle stack was rejected by hopper")
	}
	if engine.UpdateHopper(pos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
		hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: [inventory.BundleCapacity]inventory.BundleContentStack{{ItemID: inventory.ItemDiamond, Count: 255}}, BundleContentCount: 1}
		return hopper
	}) {
		t.Fatal("malformed bundle stack was committed to hopper")
	}
	if got := engine.HopperSnapshot(pos).Slots[0]; got.ItemID != inventory.ItemBundle || got.BundleContentCount != 1 || got.BundleContents[0] != (inventory.BundleContentStack{ItemID: inventory.ItemDiamond, Count: 3}) {
		t.Fatalf("rejected update changed hopper contents: %+v", got)
	}
}

func TestHopperRestoreRejectsMismatchedRuntimeItemExtension(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	pos := world.BlockPos{X: 2, Y: 64, Z: 5}
	chunk := world.NewChunk(pos.ToChunkPos())
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: "minecraft:hopper"})
	entity.Put("x", &nbt.IntTag{Value: pos.X})
	entity.Put("y", &nbt.IntTag{Value: pos.Y})
	entity.Put("z", &nbt.IntTag{Value: pos.Z})
	item := nbt.NewCompound()
	item.Put("Slot", &nbt.ByteTag{Value: 0})
	item.Put("id", &nbt.StringTag{Value: "minecraft:wheat_seeds"})
	item.Put("count", &nbt.IntTag{Value: 1})
	entity.Put("Items", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: []nbt.Tag{item}})
	entity.Put("MinecraftGoRuntimeItemIds", &nbt.IntArrayTag{Value: []int32{inventory.ItemApple, 0, 0, 0, 0}})
	entity.Put("MinecraftGoItemDamage", &nbt.IntArrayTag{Value: []int32{0, 0, 0, 0, 0}})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{entity}); err != nil {
		t.Fatalf("set malformed hopper entity: %v", err)
	}
	if err := storage.SaveChunk(chunk); err != nil {
		t.Fatalf("save malformed hopper chunk: %v", err)
	}
	reloaded := NewEngine()
	defer reloaded.CloseStorage()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	if _, err := reloaded.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err == nil {
		t.Fatal("accepted a hopper runtime item ID that disagrees with the namespaced item ID")
	}
}

func TestHopperCollectsItemsAndFeedsComposter(t *testing.T) {
	t.Run("item entity pickup", func(t *testing.T) {
		engine := NewEngine()
		pos := world.BlockPos{X: 3, Y: 64, Z: 4}
		engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		engine.SpawnItemDropWithDelay(inventory.ItemWheatSeeds, 3, Vec3{X: 3.5, Y: 65, Z: 4.5}, Vec3{}, 0)
		engine.Tick()
		got := engine.HopperSnapshot(pos)
		if got.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 3}) {
			t.Fatalf("hopper did not pick up the item entity: %+v", got.Slots)
		}
		if len(engine.ItemDrops) != 0 {
			t.Fatalf("hopper left picked-up item entity: %+v", engine.ItemDrops)
		}
	})
	t.Run("bundle entity pickup preserves contents", func(t *testing.T) {
		engine := NewEngine()
		pos := world.BlockPos{X: 4, Y: 64, Z: 5}
		engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		contents := [inventory.BundleCapacity]inventory.BundleContentStack{{ItemID: inventory.ItemDiamond, Count: 3}}
		engine.SpawnItemDropStack(inventory.ItemStack{ItemID: inventory.ItemBundle, Count: 1, BundleContents: contents, BundleContentCount: 1}, Vec3{X: 4.5, Y: 65, Z: 5.5}, Vec3{}, 0)
		engine.Tick()
		got := engine.HopperSnapshot(pos).Slots[0]
		if got.ItemID != inventory.ItemBundle || got.BundleContentCount != 1 || got.BundleContents != contents {
			t.Fatalf("hopper lost bundle item entity contents: %+v", got)
		}
		if len(engine.ItemDrops) != 0 {
			t.Fatalf("hopper left picked-up bundle item entity: %+v", engine.ItemDrops)
		}
	})
	t.Run("composter input", func(t *testing.T) {
		engine := NewEngine()
		hopperPos := world.BlockPos{X: 6, Y: 65, Z: 6}
		composterPos := world.BlockPos{X: 6, Y: 64, Z: 6}
		engine.SetBlock(composterPos.X, composterPos.Y, composterPos.Z, inventory.ComposterBlockState(0))
		engine.SetBlock(hopperPos.X, hopperPos.Y, hopperPos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		engine.UpdateHopper(hopperPos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
			hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 2}
			return hopper
		})
		engine.Tick()
		if got := engine.GetBlock(composterPos.X, composterPos.Y, composterPos.Z); got != inventory.ComposterBlockState(1) {
			t.Fatalf("composter state after hopper input=%d, want level one", got)
		}
		if got := engine.HopperSnapshot(hopperPos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 1}) {
			t.Fatalf("hopper stack after composter input=%+v", got)
		}
	})
}

func TestHopperTransfersToAndFromFurnaces(t *testing.T) {
	t.Run("top inserts recipe input", func(t *testing.T) {
		engine := NewEngine()
		furnacePos := world.BlockPos{X: 8, Y: 64, Z: 8}
		hopperPos := world.BlockPos{X: 8, Y: 65, Z: 8}
		engine.SetBlock(furnacePos.X, furnacePos.Y, furnacePos.Z, inventory.FurnaceBlockState(inventory.ItemFurnace, 0, false))
		engine.SetBlock(hopperPos.X, hopperPos.Y, hopperPos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		if !engine.UpdateHopper(hopperPos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
			hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 2}
			return hopper
		}) {
			t.Fatal("failed to initialize hopper input")
		}

		engine.Tick()
		if got := engine.HopperSnapshot(hopperPos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 1}) {
			t.Fatalf("hopper input remainder=%+v, want one raw iron", got)
		}
		if got := engine.FurnaceSnapshot(furnacePos).InputSlot; got != (inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 1}) {
			t.Fatalf("furnace input=%+v, want one raw iron", got)
		}
	})

	t.Run("side inserts fuel but rejects non-fuel", func(t *testing.T) {
		engine := NewEngine()
		furnacePos := world.BlockPos{X: 12, Y: 64, Z: 8}
		hopperPos := world.BlockPos{X: 13, Y: 64, Z: 8}
		engine.SetBlock(furnacePos.X, furnacePos.Y, furnacePos.Z, inventory.FurnaceBlockState(inventory.ItemFurnace, 0, false))
		engine.SetBlock(hopperPos.X, hopperPos.Y, hopperPos.Z, inventory.HopperBlockState(inventory.HopperFacingWest, true))
		if !engine.UpdateHopper(hopperPos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
			hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 2}
			hopper.Slots[1] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}
			return hopper
		}) {
			t.Fatal("failed to initialize hopper contents")
		}

		engine.Tick()
		if got := engine.FurnaceSnapshot(furnacePos).FuelSlot; got != (inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1}) {
			t.Fatalf("furnace fuel=%+v, want one coal", got)
		}
		got := engine.HopperSnapshot(hopperPos).Slots
		if got[0] != (inventory.ItemStack{ItemID: inventory.ItemCoal, Count: 1}) || got[1] != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}) {
			t.Fatalf("hopper after side transfer=%+v, expected one coal and untouched apples", got)
		}
	})

	t.Run("bottom pulls output one item", func(t *testing.T) {
		engine := NewEngine()
		furnacePos := world.BlockPos{X: 16, Y: 65, Z: 8}
		hopperPos := world.BlockPos{X: 16, Y: 64, Z: 8}
		engine.SetBlock(furnacePos.X, furnacePos.Y, furnacePos.Z, inventory.FurnaceBlockState(inventory.ItemFurnace, 0, false))
		engine.SetBlock(hopperPos.X, hopperPos.Y, hopperPos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		engine.UpdateFurnace(furnacePos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
			furnace.OutputSlot = inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 3}
			return furnace
		})

		engine.Tick()
		if got := engine.FurnaceSnapshot(furnacePos).OutputSlot; got != (inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 2}) {
			t.Fatalf("furnace output after extraction=%+v, want two ingots", got)
		}
		if got := engine.HopperSnapshot(hopperPos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemIronIngot, Count: 1}) {
			t.Fatalf("hopper output=%+v, want one ingot", got)
		}
	})

	t.Run("bottom extracts empty lava bucket", func(t *testing.T) {
		engine := NewEngine()
		furnacePos := world.BlockPos{X: 18, Y: 65, Z: 8}
		hopperPos := world.BlockPos{X: 18, Y: 64, Z: 8}
		engine.SetBlock(furnacePos.X, furnacePos.Y, furnacePos.Z, inventory.FurnaceBlockState(inventory.ItemFurnace, 0, false))
		engine.SetBlock(hopperPos.X, hopperPos.Y, hopperPos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		engine.UpdateFurnace(furnacePos, func(furnace inventory.FurnaceBlockEntity) inventory.FurnaceBlockEntity {
			furnace.FuelSlot = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
			return furnace
		})

		engine.Tick()
		if got := engine.FurnaceSnapshot(furnacePos).FuelSlot; !got.IsEmpty() {
			t.Fatalf("furnace retained empty bucket after downward extraction: %+v", got)
		}
		if got := engine.HopperSnapshot(hopperPos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}) {
			t.Fatalf("hopper did not extract empty bucket: %+v", got)
		}
	})

	t.Run("smoker rejects metal input", func(t *testing.T) {
		engine := NewEngine()
		furnacePos := world.BlockPos{X: 20, Y: 64, Z: 8}
		hopperPos := world.BlockPos{X: 20, Y: 65, Z: 8}
		engine.SetBlock(furnacePos.X, furnacePos.Y, furnacePos.Z, inventory.FurnaceBlockState(inventory.ItemSmoker, 0, false))
		engine.SetBlock(hopperPos.X, hopperPos.Y, hopperPos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		engine.UpdateHopper(hopperPos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
			hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 1}
			return hopper
		})

		engine.Tick()
		if got := engine.HopperSnapshot(hopperPos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 1}) {
			t.Fatalf("smoker incorrectly accepted metal input: %+v", got)
		}
		if got := engine.FurnaceSnapshot(furnacePos).InputSlot; !got.IsEmpty() {
			t.Fatalf("smoker input should remain empty, got %+v", got)
		}
	})
}

func TestHopperFurnaceTransferPersistsBothContainers(t *testing.T) {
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
	furnacePos := world.BlockPos{X: 5, Y: 64, Z: 5}
	hopperPos := world.BlockPos{X: 5, Y: 65, Z: 5}
	engine.SetBlock(furnacePos.X, furnacePos.Y, furnacePos.Z, inventory.FurnaceBlockState(inventory.ItemFurnace, 0, false))
	engine.SetBlock(hopperPos.X, hopperPos.Y, hopperPos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
	if !engine.UpdateHopper(hopperPos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
		hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 2}
		return hopper
	}) {
		t.Fatal("failed to initialize hopper input")
	}
	engine.Tick()
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save hopper/furnace transfer: %v", err)
	}

	reloaded := NewEngine()
	defer reloaded.CloseStorage()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("set reload storage: %v", err)
	}
	if _, err := reloaded.GetChunkInDimensionWithError(0, furnacePos.ToChunkPos()); err != nil {
		t.Fatalf("reload hopper/furnace chunk: %v", err)
	}
	if got := reloaded.HopperSnapshot(hopperPos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 1}) {
		t.Fatalf("reloaded hopper remainder=%+v", got)
	}
	if got := reloaded.FurnaceSnapshot(furnacePos).InputSlot; got != (inventory.ItemStack{ItemID: inventory.ItemRawIron, Count: 1}) {
		t.Fatalf("reloaded furnace input=%+v", got)
	}
}

func TestHopperTransfersBetweenContainersAndDropsContentsOnBreak(t *testing.T) {
	t.Run("hopper chain", func(t *testing.T) {
		engine := NewEngine()
		source := world.BlockPos{X: 12, Y: 64, Z: 3}
		target := world.BlockPos{X: 11, Y: 64, Z: 3}
		engine.SetBlock(source.X, source.Y, source.Z, inventory.HopperBlockState(inventory.HopperFacingWest, true))
		engine.SetBlock(target.X, target.Y, target.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		engine.UpdateHopper(source, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
			hopper.Slots[2] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 2}
			return hopper
		})
		engine.Tick()
		if got := engine.HopperSnapshot(source).Slots[2]; got.Count != 1 {
			t.Fatalf("source hopper retained stack=%+v", got)
		}
		if got := engine.HopperSnapshot(target).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 1}) {
			t.Fatalf("target hopper received stack=%+v", got)
		}
	})
	t.Run("break spills contents", func(t *testing.T) {
		engine := NewEngine()
		player := engine.AddPlayer("hopper-break", [16]byte{51}, Vec3{X: 0.5, Y: 70, Z: 0.5})
		pos := world.BlockPos{X: 9, Y: 64, Z: 2}
		engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.HopperBlockState(inventory.HopperFacingDown, true))
		engine.UpdateHopper(pos, func(hopper inventory.HopperBlockEntity) inventory.HopperBlockEntity {
			hopper.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 4}
			return hopper
		})
		if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemHopper {
			t.Fatalf("breaking hopper returned %d", got)
		}
		found := false
		for _, drop := range engine.ItemDrops {
			if drop.ItemID == inventory.ItemApple && drop.Count == 4 {
				found = true
			}
		}
		if !found {
			t.Fatal("breaking hopper did not spill its stored items")
		}
	})
}
