package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCampfirePlacementUsesValidStateAndConsumesItem(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("campfire", [16]byte{21}, Vec3{X: .5, Y: 70, Z: .5})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) {
		t.Fatal("could not place campfire support")
	}
	for index, itemID := range []int32{inventory.ItemCampfire, inventory.ItemSoulCampfire} {
		support := inventory.ItemStone
		if index == 1 {
			support = inventory.ItemHayBale
		}
		if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, support) {
			t.Fatalf("could not replace support with %d", support)
		}
		player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: itemID, Count: 1}
		if !engine.PlaceBlock(player.ID, pos, itemID) {
			t.Fatalf("could not place item %d", itemID)
		}
		blockID := engine.GetBlock(pos.X, pos.Y, pos.Z)
		gotItem, facing, lit, signal, water, ok := inventory.CampfireStateProperties(blockID)
		if !ok || gotItem != itemID || facing != inventory.CampfireFacingNorth || !lit || signal != (index == 1) || water {
			t.Fatalf("placed campfire state=%d props=%d/%d/%t/%t/%t/%t", blockID, gotItem, facing, lit, signal, water, ok)
		}
		if !player.Inventory.GetSelectedItem().IsEmpty() {
			t.Fatalf("placement did not consume item %d", itemID)
		}
		if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
			t.Fatal("could not clear test position")
		}
	}
}

func TestFailedChunkEntityRestoreRollsBackCampfireRuntimeState(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("attach storage: %v", err)
	}
	defer engine.CloseStorage()

	first := world.BlockPos{X: 1, Y: 64, Z: 1}
	second := world.BlockPos{X: 2, Y: 64, Z: 2}
	makeChunk := func(secondCampfireMalformed, firstCampfireHasFood, malformedItemEntity bool) *world.Chunk {
		chunk := world.NewChunk(first.ToChunkPos())
		for _, pos := range []world.BlockPos{first, second} {
			chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.CampfireBlockState(
				inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false))
		}
		makeEntity := func(pos world.BlockPos, withFood, malformedTimer bool) *nbt.CompoundTag {
			entity := nbt.NewCompound()
			entity.Put("id", &nbt.StringTag{Value: "minecraft:campfire"})
			entity.Put("x", &nbt.IntTag{Value: pos.X})
			entity.Put("y", &nbt.IntTag{Value: pos.Y})
			entity.Put("z", &nbt.IntTag{Value: pos.Z})
			items := &nbt.ListTag{ElementType: nbt.TagCompound}
			progress := []int32{0, 0, 0, 0}
			totals := []int32{0, 0, 0, 0}
			if withFood {
				name, ok := inventory.ItemRegistryName(inventory.ItemRawBeef)
				if !ok {
					t.Fatal("raw beef has no registry name")
				}
				item := nbt.NewCompound()
				item.Put("Slot", &nbt.ByteTag{Value: 0})
				item.Put("id", &nbt.StringTag{Value: name})
				item.Put("count", &nbt.IntTag{Value: 1})
				items.Elements = append(items.Elements, item)
				progress[0] = 37
				totals[0] = inventory.CampfireCookTime
			}
			if malformedTimer {
				progress = []int32{0, 0, 0}
			}
			entity.Put("Items", items)
			entity.Put("CookingTimes", &nbt.IntArrayTag{Value: progress})
			entity.Put("CookingTotalTimes", &nbt.IntArrayTag{Value: totals})
			return entity
		}
		entities := []*nbt.CompoundTag{
			makeEntity(first, firstCampfireHasFood, false),
			makeEntity(second, false, secondCampfireMalformed),
		}
		if err := chunk.SetBlockEntities(entities); err != nil {
			t.Fatalf("set campfire entities: %v", err)
		}
		if malformedItemEntity {
			malformed := nbt.NewCompound()
			malformed.Put("id", &nbt.StringTag{Value: "minecraft:item"})
			malformed.Put("Pos", &nbt.ListTag{ElementType: nbt.TagDouble, Elements: []nbt.Tag{
				&nbt.DoubleTag{Value: float64(first.X) + 0.5},
				&nbt.DoubleTag{Value: float64(first.Y) + 0.5},
				&nbt.DoubleTag{Value: float64(first.Z) + 0.5},
			}})
			if err := chunk.SetEntities([]*nbt.CompoundTag{malformed}); err != nil {
				t.Fatalf("set malformed item entity: %v", err)
			}
		}
		return chunk
	}
	if err := storage.SaveChunk(makeChunk(true, true, false)); err != nil {
		t.Fatalf("save malformed campfire chunk fixture: %v", err)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, first.ToChunkPos()); err == nil {
		t.Fatal("loaded chunk with a malformed later campfire")
	}
	if len(engine.campfires) != 0 {
		t.Fatalf("failed restore leaked campfire runtime entries: %+v", engine.campfires)
	}
	if engine.World[first.ToChunkPos()] != nil {
		t.Fatal("failed restore installed the corrupt chunk")
	}

	// A separate chunk load gets through the campfire restorer before the later
	// item-entity restorer rejects malformed data. The transaction must undo it.
	if err := storage.SaveChunk(makeChunk(false, true, true)); err != nil {
		t.Fatalf("save malformed item chunk fixture: %v", err)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, first.ToChunkPos()); err == nil {
		t.Fatal("loaded chunk with a malformed item entity")
	}
	if len(engine.campfires) != 0 || engine.World[first.ToChunkPos()] != nil {
		t.Fatalf("later restore failure leaked earlier campfire state: campfires=%+v chunk=%v", engine.campfires, engine.World[first.ToChunkPos()])
	}

	if err := storage.SaveChunk(makeChunk(false, false, false)); err != nil {
		t.Fatalf("save repaired chunk fixture: %v", err)
	}
	if _, err := engine.GetChunkInDimensionWithError(0, first.ToChunkPos()); err != nil {
		t.Fatalf("load repaired chunk: %v", err)
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save repaired chunk: %v", err)
	}
	saved, err := storage.LoadChunk(first.ToChunkPos())
	if err != nil {
		t.Fatalf("read repaired saved chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil {
		t.Fatalf("read saved block entities: %v", err)
	}
	for _, entity := range entities {
		if entity.GetString("id") != "minecraft:campfire" {
			continue
		}
		items, ok := entity.Get("Items").(*nbt.ListTag)
		if !ok || len(items.Elements) != 0 {
			t.Fatalf("repaired campfire item data resurrected: %#v", entity.Get("Items"))
		}
		progress, ok := entity.Get("CookingTimes").(*nbt.IntArrayTag)
		if !ok || len(progress.Value) != 4 || progress.Value[0] != 0 {
			t.Fatalf("repaired campfire progress resurrected: %#v", entity.Get("CookingTimes"))
		}
	}
}

func TestLoadedCampfiresNearReturnsOnlyLoadedLitCampfiresInStableOrder(t *testing.T) {
	engine := NewEngine()
	positions := []world.BlockPos{{X: 2, Y: 64, Z: 1}, {X: -2, Y: 64, Z: 1}}
	for _, pos := range positions {
		if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false)) {
			t.Fatalf("set campfire at %+v", pos)
		}
	}
	unlit := world.BlockPos{X: 3, Y: 64, Z: 4}
	if !engine.SetBlockChecked(unlit.X, unlit.Y, unlit.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, false, false, false)) {
		t.Fatal("set unlit campfire")
	}
	// Block entities are created when placed/used; register the two simulated
	// campfires as placement does, without depending on test player inventory.
	engine.mu.Lock()
	engine.campfires[FurnaceKey{Dimension: 0, Position: positions[0]}] = &inventory.CampfireBlockEntity{}
	engine.campfires[FurnaceKey{Dimension: 0, Position: positions[1]}] = &inventory.CampfireBlockEntity{}
	engine.campfires[FurnaceKey{Dimension: 0, Position: unlit}] = &inventory.CampfireBlockEntity{}
	engine.mu.Unlock()
	got := engine.LoadedCampfiresNear(0, 64, 0, 4)
	if len(got) != 2 || got[0].Position != positions[1] || got[1].Position != positions[0] {
		t.Fatalf("near campfires=%+v, want both lit campfires sorted by position", got)
	}
	if distant := engine.LoadedCampfiresNear(0, 64, 0, 1); len(distant) != 0 {
		t.Fatalf("out-of-range campfires=%+v", distant)
	}
}

func TestCampfireCooksFoodAndPersistsSlotProgress(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatalf("create storage: %v", err)
	}
	defer storage.Close()
	engine := NewEngine()
	if err := engine.SetStorage(storage); err != nil {
		t.Fatalf("set storage: %v", err)
	}
	defer engine.CloseStorage()
	pos := world.BlockPos{X: 7, Y: 64, Z: 9}
	chunk := world.NewChunk(pos.ToChunkPos())
	unknown := nbt.NewCompound()
	unknown.Put("id", &nbt.StringTag{Value: "minecraft:chest"})
	unknown.Put("x", &nbt.IntTag{Value: 8})
	unknown.Put("y", &nbt.IntTag{Value: 64})
	unknown.Put("z", &nbt.IntTag{Value: 9})
	unknown.Put("CustomName", &nbt.StringTag{Value: "preserve"})
	if err := chunk.SetBlockEntities([]*nbt.CompoundTag{unknown}); err != nil {
		t.Fatal(err)
	}
	engine.LoadGeneratedChunk(pos.ToChunkPos(), chunk)
	state := inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingSouth, true, false, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("set campfire block")
	}
	player := engine.AddPlayer("campfire-cook", [16]byte{32}, Vec3{X: 20, Y: 70, Z: 20})
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemRawBeef, Count: 1}
	if !engine.UseCampfire(player.ID, pos) {
		t.Fatal("could not insert raw beef")
	}
	for i := 0; i < 37; i++ {
		engine.Tick()
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save campfire: %v", err)
	}
	saved, err := storage.LoadChunk(pos.ToChunkPos())
	if err != nil {
		t.Fatalf("load saved chunk: %v", err)
	}
	entities, err := saved.BlockEntities()
	if err != nil {
		t.Fatal(err)
	}
	var campfireEntity *nbt.CompoundTag
	preserved := false
	for _, entity := range entities {
		switch entity.GetString("id") {
		case "minecraft:campfire":
			campfireEntity = entity
		case "minecraft:chest":
			preserved = entity.GetString("CustomName") == "preserve"
		}
	}
	if campfireEntity == nil || !preserved {
		t.Fatalf("saved block entities lost campfire or unrelated entity: %#v", entities)
	}

	restored := NewEngine()
	defer restored.CloseStorage()
	if err := restored.SetStorage(storage); err != nil {
		t.Fatalf("attach restored engine: %v", err)
	}
	if _, err := restored.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatalf("reload campfire chunk: %v", err)
	}
	entity := restored.campfires[FurnaceKey{Dimension: 0, Position: pos}]
	if entity == nil || entity.Slots[0].Input.ItemID != inventory.ItemRawBeef || entity.Slots[0].Progress != 37 {
		t.Fatalf("restored campfire = %+v", entity)
	}
	if !restored.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingSouth, false, false, false)) {
		t.Fatal("put campfire out")
	}
	for i := 0; i < inventory.CampfireCookTime; i++ {
		restored.Tick()
	}
	if drops := restored.GetItemDrops(); len(drops) != 0 {
		t.Fatalf("unlit campfire cooked food: %+v", drops)
	}
}

func TestBreakingCampfireDropsUncookedFood(t *testing.T) {
	for _, tool := range []int32{inventory.ItemAir, inventory.ItemWoodenAxe} {
		engine := NewEngine()
		player := engine.AddPlayer("campfire-break", [16]byte{45}, Vec3{X: .5, Y: 70, Z: .5})
		pos := world.BlockPos{X: 10, Y: 64, Z: 10}
		if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) {
			t.Fatal("set support")
		}
		player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemCampfire, Count: 1}
		if !engine.PlaceBlock(player.ID, pos, inventory.ItemCampfire) {
			t.Fatal("place campfire")
		}
		player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemRawChicken, Count: 1}
		if !engine.UseCampfire(player.ID, pos) {
			t.Fatal("insert raw chicken")
		}
		if tool == inventory.ItemAir {
			if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemCampfire {
				t.Fatalf("break result=%d", got)
			}
		} else if _, ok := engine.BreakBlockWithTool(player.ID, pos, tool); !ok {
			t.Fatal("tool break failed")
		}
		foundFood := false
		for _, drop := range engine.GetItemDrops() {
			if drop.ItemID == inventory.ItemRawChicken && drop.Count == 1 {
				foundFood = true
			}
		}
		if !foundFood {
			t.Fatalf("breaking campfire with tool %d lost uncooked food", tool)
		}
	}
}

func TestCampfireSimulationDropsCookedOutputAfterThirtySeconds(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("campfire-finish", [16]byte{52}, Vec3{X: .5, Y: 70, Z: .5})
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	state := inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("set campfire")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemRawBeef, Count: 1}
	if !engine.UseCampfire(player.ID, pos) {
		t.Fatal("insert food")
	}
	for tick := 0; tick < inventory.CampfireCookTime-1; tick++ {
		engine.Tick()
		if len(engine.GetItemDrops()) != 0 {
			t.Fatalf("food dropped before tick %d", tick+1)
		}
	}
	engine.Tick()
	drops := engine.GetItemDrops()
	if len(drops) != 1 || drops[0].ItemID != inventory.ItemSteak || drops[0].Count != 1 {
		t.Fatalf("cooked output drops=%+v", drops)
	}
}

func TestLitCampfireContactDamageRespectsStateAndFireResistance(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("campfire-contact", [16]byte{91}, Vec3{X: .5, Y: 64.4375, Z: .5})
	player.ClientDriven = true
	player.Hunger = 10
	player.Saturation = 0
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false)) {
		t.Fatal("set lit campfire")
	}
	engine.mu.Lock()
	engine.campfires[FurnaceKey{Dimension: 0, Position: pos}] = &inventory.CampfireBlockEntity{}
	engine.mu.Unlock()
	for tick := 0; tick < 9; tick++ {
		engine.Tick()
	}
	if player.Health != 20 {
		t.Fatalf("campfire damaged player before half-second interval: health=%v", player.Health)
	}
	engine.Tick()
	if player.Health != 19 {
		t.Fatalf("lit campfire health=%v after 10 ticks, want 19", player.Health)
	}
	for tick := 0; tick < 10; tick++ {
		engine.Tick()
	}
	if player.Health != 18 {
		t.Fatalf("continuous campfire contact health=%v after 20 ticks, want 18", player.Health)
	}

	player.ActiveEffects[0] = world.PlayerStatusEffect{ID: inventory.EffectFireResistance, DurationTicks: 100, Amplifier: 0}
	player.EffectCount = 1
	for tick := 0; tick < 10; tick++ {
		engine.Tick()
	}
	if player.Health != 18 {
		t.Fatalf("fire resistance did not prevent campfire damage: health=%v", player.Health)
	}

	player.EffectCount = 0
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, false, false, false)) {
		t.Fatal("extinguish campfire")
	}
	for tick := 0; tick < 10; tick++ {
		engine.Tick()
	}
	if player.Health != 18 {
		t.Fatalf("unlit campfire dealt contact damage: health=%v", player.Health)
	}

	player.GameMode = 1
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false)) {
		t.Fatal("relight creative test campfire")
	}
	for tick := 0; tick < 10; tick++ {
		engine.Tick()
	}
	if player.Health != 20 {
		t.Fatalf("creative player health=%v, want 20", player.Health)
	}
	player.GameMode = 3
	for tick := 0; tick < 10; tick++ {
		engine.Tick()
	}
	if player.Health != 20 {
		t.Fatalf("spectator player health=%v, want 20", player.Health)
	}
}

func TestLitCampfireContactDamageHurtsMobs(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 0, Y: 64, Z: 0}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingNorth, true, false, false)) {
		t.Fatal("set lit campfire")
	}
	engine.mu.Lock()
	engine.campfires[FurnaceKey{Dimension: 0, Position: pos}] = &inventory.CampfireBlockEntity{}
	engine.mu.Unlock()
	mob := engine.SpawnMob(MobCow, Vec3{X: .5, Y: 64.4375, Z: .5})
	if mob == nil {
		t.Fatal("spawn cow")
	}
	engine.mobMu.Lock()
	engine.mu.Lock()
	engine.TickCount = 10
	engine.tickCampfireContactDamageLocked()
	engine.mu.Unlock()
	engine.mobMu.Unlock()
	if mob.Health != mob.MaxHealth-1 || mob.HurtTime != 10 {
		t.Fatalf("mob after campfire contact = health %v, hurt %d; want %v and 10", mob.Health, mob.HurtTime, mob.MaxHealth-1)
	}
}

func TestShovelExtinguishesCampfirePreservesPropertiesAndWearsInSurvival(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("campfire-shovel", [16]byte{63}, Vec3{X: .5, Y: 70, Z: .5})
	pos := world.BlockPos{X: 6, Y: 64, Z: 6}
	state := inventory.CampfireBlockState(inventory.ItemSoulCampfire, inventory.CampfireFacingWest, true, true, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("set lit soul campfire")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemIronShovel, Count: 1}
	updated, used := engine.ExtinguishCampfireWithShovel(player.ID, pos)
	itemID, facing, lit, signal, water, ok := inventory.CampfireStateProperties(updated)
	if !used || !ok || itemID != inventory.ItemSoulCampfire || facing != inventory.CampfireFacingWest || lit || !signal || water {
		t.Fatalf("extinguished state=%d props=%d/%d/%t/%t/%t/%t used=%v", updated, itemID, facing, lit, signal, water, ok, used)
	}
	if player.Inventory.GetSelectedItem().Damage != 1 {
		t.Fatalf("shovel damage=%d, want 1", player.Inventory.GetSelectedItem().Damage)
	}
	if _, used := engine.ExtinguishCampfireWithShovel(player.ID, pos); used {
		t.Fatal("already-extinguished campfire consumed another shovel use")
	}

	player.GameMode = 1
	state = inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingEast, true, false, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("set creative test campfire")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemIronShovel, Count: 1, Damage: 5}
	if _, used := engine.ExtinguishCampfireWithShovel(player.ID, pos); !used {
		t.Fatal("creative shovel failed to extinguish")
	}
	if player.Inventory.GetSelectedItem().Damage != 5 {
		t.Fatalf("creative shovel wear=%d, want 5", player.Inventory.GetSelectedItem().Damage)
	}
}

func TestWaterBucketExtinguishesAndWaterlogsCampfire(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("campfire-water", [16]byte{74}, Vec3{X: .5, Y: 70, Z: .5})
	pos := world.BlockPos{X: 12, Y: 64, Z: 12}
	state := inventory.CampfireBlockState(inventory.ItemCampfire, inventory.CampfireFacingEast, true, true, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("set lit campfire")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemWaterBucket, Count: 1}
	updated, used := engine.ExtinguishCampfireWithWaterBucket(player.ID, pos)
	itemID, facing, lit, signal, water, ok := inventory.CampfireStateProperties(updated)
	if !used || !ok || itemID != inventory.ItemCampfire || facing != inventory.CampfireFacingEast || lit || !signal || !water {
		t.Fatalf("watered state=%d props=%d/%d/%t/%t/%t/%t used=%v", updated, itemID, facing, lit, signal, water, ok, used)
	}
	if got := player.Inventory.GetSelectedItem(); got.ItemID != inventory.ItemBucket || got.Count != 1 {
		t.Fatalf("bucket result=%+v", got)
	}
	if _, used := engine.ExtinguishCampfireWithWaterBucket(player.ID, pos); used {
		t.Fatal("waterlogged campfire accepted another water bucket")
	}
}
