package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestChestBlockEntitySaveLoadAndDetachedSnapshot(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("attach storage: %v", err)
	}
	defer engine.CloseStorage()
	pos := world.BlockPos{X: -17, Y: 65, Z: 49}
	cp := pos.ToChunkPos()
	engine.LoadGeneratedChunk(cp, world.NewChunk(cp))
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
		t.Fatal("place chest block")
	}
	if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemCobblestone, Count: 62}
		chest.Slots[8] = inventory.ItemStack{ItemID: inventory.ItemIronPickaxe, Count: 1, Damage: 37}
		custom := nbt.NewCompound()
		custom.Put("owner", &nbt.StringTag{Value: "test"})
		chest.Slots[12] = inventory.ItemStack{
			ItemID: inventory.ItemBundle, Count: 1, Components: custom,
			BundleContents:     [inventory.BundleCapacity]inventory.BundleContentStack{{ItemID: inventory.ItemDiamond, Count: 3}},
			BundleContentCount: 1,
		}
		return chest
	}) {
		t.Fatal("update chest inventory")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save chest chunk: %v", err)
	}
	saved, err := storage.LoadChunk(cp)
	if err != nil {
		t.Fatalf("read saved chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].GetString("id") != "minecraft:chest" {
		t.Fatalf("saved chest block entities=%#v err=%v", entities, err)
	}
	items, ok := entities[0].Get("Items").(*nbt.ListTag)
	if !ok || len(items.Elements) != 3 {
		t.Fatalf("saved chest Items=%#v", entities[0].Get("Items"))
	}

	reloaded := NewEngine()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("attach reloaded engine: %v", err)
	}
	defer reloaded.CloseStorage()
	if _, err := reloaded.GetChunkInDimensionWithError(0, cp); err != nil {
		t.Fatalf("load chest chunk: %v", err)
	}
	got := reloaded.ChestSnapshot(pos)
	if got.Slots[0] != (inventory.ItemStack{ItemID: inventory.ItemCobblestone, Count: 62}) ||
		got.Slots[8] != (inventory.ItemStack{ItemID: inventory.ItemIronPickaxe, Count: 1, Damage: 37}) {
		t.Fatalf("restored chest inventory=%+v", got)
	}
	bundle := got.Slots[12]
	if bundle.ItemID != inventory.ItemBundle || bundle.BundleContentCount != 1 || bundle.BundleContents[0].ItemID != inventory.ItemDiamond ||
		bundle.BundleContents[0].Count != 3 || bundle.Components == nil || bundle.Components.GetString("owner") != "test" {
		t.Fatalf("restored chest bundle=%+v", bundle)
	}
	got.Slots[0].Count = 1
	if actual := reloaded.ChestSnapshot(pos).Slots[0].Count; actual != 62 {
		t.Fatalf("mutating detached snapshot changed runtime chest: count=%d", actual)
	}
}

func TestCopperChestInventoryPersistsAcrossOxidationAndWaxStates(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("attach storage: %v", err)
	}
	defer engine.CloseStorage()
	pos := world.BlockPos{X: 18, Y: 70, Z: -7}
	cp := pos.ToChunkPos()
	engine.LoadGeneratedChunk(cp, world.NewChunk(cp))
	state := inventory.CopperChestBlockState(inventory.CopperChestItem(2, true), inventory.CopperChestFacingWest, inventory.CopperChestTypeSingle, false, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("place waxed weathered copper chest")
	}
	if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[26] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 13}
		return chest
	}) {
		t.Fatal("write copper chest inventory")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save copper chest chunk: %v", err)
	}
	saved, err := storage.LoadChunk(cp)
	if err != nil {
		t.Fatalf("read saved copper chest chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].GetString("id") != "minecraft:copper_chest" {
		t.Fatalf("saved copper chest block entities=%#v err=%v", entities, err)
	}
	reloaded := NewEngine()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("attach reloaded engine: %v", err)
	}
	defer reloaded.CloseStorage()
	if _, err := reloaded.GetChunkInDimensionWithError(0, cp); err != nil {
		t.Fatalf("load copper chest chunk: %v", err)
	}
	if got := reloaded.ChestSnapshot(pos).Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 13}) {
		t.Fatalf("reloaded copper chest slot = %+v", got)
	}
}

func TestShulkerBoxInventoryPersistsUnderVanillaBlockEntityType(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("attach storage: %v", err)
	}
	defer engine.CloseStorage()
	pos := world.BlockPos{X: 17, Y: 70, Z: -2}
	cp := pos.ToChunkPos()
	engine.LoadGeneratedChunk(cp, world.NewChunk(cp))
	shulker := inventory.FirstDyedShulkerBox + 4
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, shulker) {
		t.Fatal("place shulker box")
	}
	if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[5] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 12}
		return chest
	}) {
		t.Fatal("write shulker inventory")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save shulker chunk: %v", err)
	}
	saved, err := storage.LoadChunk(cp)
	if err != nil {
		t.Fatalf("read saved shulker chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil || len(entities) != 1 || entities[0].GetString("id") != "minecraft:shulker_box" {
		t.Fatalf("saved shulker block entities=%#v err=%v", entities, err)
	}
	if items, ok := entities[0].Get("Items").(*nbt.ListTag); !ok || len(items.Elements) != 1 {
		t.Fatalf("saved shulker Items=%#v", entities[0].Get("Items"))
	}
	reloaded := NewEngine()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("attach reloaded engine: %v", err)
	}
	defer reloaded.CloseStorage()
	if _, err := reloaded.GetChunkInDimensionWithError(0, cp); err != nil {
		t.Fatalf("reload shulker chunk: %v", err)
	}
	if got := reloaded.ChestSnapshot(pos).Slots[5]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 12}) {
		t.Fatalf("reloaded shulker slot = %+v", got)
	}
}

func TestChestUpdateRejectsInvalidContentsWithoutChangingState(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
		t.Fatal("place chest")
	}
	if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}
		return chest
	}) {
		t.Fatal("save valid chest contents")
	}
	if engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[0].Count = inventory.GetMaxStackSize(inventory.ItemApple) + 1
		return chest
	}) {
		t.Fatal("accepted invalid chest stack")
	}
	if got := engine.ChestSnapshot(pos).Slots[0]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 3}) {
		t.Fatalf("rejected update changed chest slot: %+v", got)
	}
}

func TestChestPartnerUsesOnlyAdjacentLoadedChest(t *testing.T) {
	engine := NewEngine()
	primary := world.BlockPos{X: 15, Y: 64, Z: 0}
	partner := world.BlockPos{X: 16, Y: 64, Z: 0}
	for _, pos := range []world.BlockPos{primary, partner} {
		if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
			t.Fatalf("place chest at %v", pos)
		}
	}
	got, ok := engine.ChestPartner(primary)
	if !ok || got != partner {
		t.Fatalf("ChestPartner(%v)=(%v,%v), want adjacent %v", primary, got, ok, partner)
	}
	if _, ok := engine.ChestPartner(world.BlockPos{X: 13, Y: 64, Z: 0}); ok {
		t.Fatal("paired a chest across a gap")
	}
	if !engine.IsChunkLoadedInDimension(0, partner.ToChunkPos()) {
		t.Fatal("partner lookup changed chunk residency unexpectedly")
	}
}

func TestChestPartnerPairsAreReciprocalInMalformedLayouts(t *testing.T) {
	tests := []struct {
		name      string
		positions []world.BlockPos
		pairs     [][2]world.BlockPos
	}{
		{
			name: "three in a row",
			positions: []world.BlockPos{
				{X: 0, Y: 64, Z: 0}, {X: 1, Y: 64, Z: 0}, {X: 2, Y: 64, Z: 0},
			},
			pairs: [][2]world.BlockPos{{{X: 1, Y: 64, Z: 0}, {X: 2, Y: 64, Z: 0}}},
		},
		{
			name: "T layout",
			positions: []world.BlockPos{
				{X: 0, Y: 64, Z: 0}, {X: 1, Y: 64, Z: 0}, {X: 2, Y: 64, Z: 0}, {X: 1, Y: 64, Z: 1},
			},
			pairs: [][2]world.BlockPos{{{X: 1, Y: 64, Z: 0}, {X: 2, Y: 64, Z: 0}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			engine := NewEngine()
			for _, pos := range tt.positions {
				if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
					t.Fatalf("place chest at %v", pos)
				}
			}
			want := make(map[world.BlockPos]world.BlockPos)
			for _, pair := range tt.pairs {
				want[pair[0]] = pair[1]
				want[pair[1]] = pair[0]
			}
			for _, pos := range tt.positions {
				got, ok := engine.ChestPartner(pos)
				partner, paired := want[pos]
				if ok != paired || (ok && got != partner) {
					t.Errorf("ChestPartner(%v)=(%v,%v), want (%v,%v)", pos, got, ok, partner, paired)
				}
			}
		})
	}
}

func TestDoubleChestInventoriesPersistIndependentlyAcrossChunkBoundary(t *testing.T) {
	worldDir := t.TempDir()
	storage, err := world.NewSaveManager(worldDir)
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("attach storage: %v", err)
	}
	defer engine.CloseStorage()
	primary := world.BlockPos{X: 15, Y: 64, Z: 0}
	partner := world.BlockPos{X: 16, Y: 64, Z: 0}
	for _, pos := range []world.BlockPos{primary, partner} {
		if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
			t.Fatalf("place chest at %v", pos)
		}
	}
	if !engine.UpdateChest(primary, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[4] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 7}
		return chest
	}) {
		t.Fatal("set primary chest contents")
	}
	if !engine.UpdateChest(partner, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[4] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 4}
		return chest
	}) {
		t.Fatal("set partner chest contents")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save paired chests: %v", err)
	}

	reloaded := NewEngine()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("attach reloaded engine: %v", err)
	}
	defer reloaded.CloseStorage()
	for _, cp := range []world.ChunkPos{primary.ToChunkPos(), partner.ToChunkPos()} {
		if _, err := reloaded.GetChunkInDimensionWithError(0, cp); err != nil {
			t.Fatalf("reload chunk %v: %v", cp, err)
		}
	}
	if got := reloaded.ChestSnapshot(primary).Slots[4]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 7}) {
		t.Fatalf("primary chest after reload=%+v", got)
	}
	if got := reloaded.ChestSnapshot(partner).Slots[4]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 4}) {
		t.Fatalf("partner chest after reload=%+v", got)
	}
	if got, ok := reloaded.ChestPartner(primary); !ok || got != partner {
		t.Fatalf("reloaded ChestPartner(%v)=(%v,%v), want %v", primary, got, ok, partner)
	}

	player := reloaded.AddPlayer("double-chest-breaker", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	if got := reloaded.BreakBlock(player.ID, primary); got != inventory.ItemChest {
		t.Fatalf("breaking primary chest returned %d", got)
	}
	if got := reloaded.ChestSnapshot(partner).Slots[4]; got != (inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 4}) {
		t.Fatalf("breaking primary chest changed partner inventory: %+v", got)
	}
}

func TestBarrelInventoryPersistsAndSpillsOnBreak(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("attach storage: %v", err)
	}
	defer engine.CloseStorage()
	pos := world.BlockPos{X: -3, Y: 64, Z: 7}
	barrelState := inventory.BarrelBlockState(inventory.BarrelFacingEast, true, true)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, barrelState) {
		t.Fatal("place barrel")
	}
	if !engine.UpdateChest(pos, func(container inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		container.Slots[26] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 12}
		return container
	}) {
		t.Fatal("store items in barrel")
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save barrel: %v", err)
	}

	reloaded := NewEngine()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("attach reloaded engine: %v", err)
	}
	defer reloaded.CloseStorage()
	if _, err := reloaded.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatalf("reload barrel chunk: %v", err)
	}
	if got := reloaded.GetBlockIfLoaded(pos.X, pos.Y, pos.Z); got != barrelState {
		t.Fatalf("barrel facing/open state after reload=%d, want %d", got, barrelState)
	}
	if got := reloaded.ChestSnapshot(pos).Slots[26]; got != (inventory.ItemStack{ItemID: inventory.ItemApple, Count: 12}) {
		t.Fatalf("barrel inventory after reload=%+v", got)
	}
	player := reloaded.AddPlayer("barrel-breaker", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	if got := reloaded.BreakBlock(player.ID, pos); got != inventory.ItemBarrel {
		t.Fatalf("breaking barrel returned %d, want barrel item", got)
	}
	if got := reloaded.GetBlockIfLoaded(pos.X, pos.Y, pos.Z); got != inventory.FluidBlockState(false, 0) {
		t.Fatalf("breaking saved waterlogged barrel left state %d, want source water", got)
	}
	foundContents := false
	for _, drop := range reloaded.ItemDrops {
		if drop.ItemID == inventory.ItemApple && drop.Count == 12 {
			foundContents = true
			break
		}
	}
	if !foundContents {
		t.Fatalf("barrel contents did not spill: %+v", reloaded.ItemDrops)
	}
}

func TestBreakingChestSpillsContents(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	player := engine.AddPlayer("chest-breaker", [16]byte{}, Vec3{X: .5, Y: 64, Z: .5})
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ItemChest) {
		t.Fatal("place chest")
	}
	if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemApple, Count: 17}
		return chest
	}) {
		t.Fatal("fill chest")
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemChest {
		t.Fatalf("break chest returned item %d", got)
	}
	if len(engine.ItemDrops) != 1 {
		t.Fatalf("breaking chest created %d item drops, want chest contents plus block pickup behavior", len(engine.ItemDrops))
	}
	foundContents := false
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemApple && drop.Count == 17 {
			foundContents = true
		}
	}
	if !foundContents {
		t.Fatalf("chest contents did not spill: %+v", engine.ItemDrops)
	}
	if got := engine.ChestSnapshot(pos); got.Slots[0] != (inventory.ItemStack{}) {
		t.Fatalf("broken chest retained runtime inventory: %+v", got)
	}
	chunk := engine.World[pos.ToChunkPos()]
	entities, err := chunk.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	for _, entity := range entities {
		x, _ := entity.Get("x").(*nbt.IntTag)
		y, _ := entity.Get("y").(*nbt.IntTag)
		z, _ := entity.Get("z").(*nbt.IntTag)
		if entity.GetString("id") == "minecraft:chest" && x != nil && y != nil && z != nil && x.Value == pos.X && y.Value == pos.Y && z.Value == pos.Z {
			t.Fatal("broken chest left a block entity that could restore stale contents later")
		}
	}
}
