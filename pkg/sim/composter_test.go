package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestComposterPlaceFillMatureCollectAndBreak(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("composter", [16]byte{42}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 10, Y: 64, Z: 10}
	if !engine.SetBlockChecked(pos.X, pos.Y-1, pos.Z, inventory.ItemStone) {
		t.Fatal("failed to set composter support")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemComposter, Count: 1}
	if !engine.PlaceBlock(player.ID, pos, inventory.ItemComposter) {
		t.Fatal("failed to place composter")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ComposterBlockState(0) {
		t.Fatalf("placed state=%d", got)
	}
	if held := player.Inventory.GetSelectedItem(); !held.IsEmpty() {
		t.Fatalf("placement did not consume composter: %+v", held)
	}

	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemPumpkinPie, Count: 7}
	for wantLevel := 1; wantLevel <= 7; wantLevel++ {
		state, used := engine.UseComposter(player.ID, pos)
		if !used {
			t.Fatalf("interaction for level %d not accepted", wantLevel)
		}
		if level, ok := inventory.ComposterStateProperties(state); !ok || level != wantLevel {
			t.Fatalf("after fill %d state=(%d,%v)", wantLevel, level, ok)
		}
	}
	for tick := 0; tick < 19; tick++ {
		engine.Tick()
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ComposterBlockState(7) {
		t.Fatalf("composter became ready before 20 ticks: state=%d", got)
	}
	engine.Tick()
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ComposterBlockState(8) {
		t.Fatalf("composter state after 20 ticks=%d, want ready", got)
	}
	if _, used := engine.UseComposter(player.ID, pos); !used {
		t.Fatal("failed to collect ready bone meal")
	}
	if got := engine.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ComposterBlockState(0) {
		t.Fatalf("composter not emptied after collection: state=%d", got)
	}
	if got := player.Inventory.GetSelectedItem(); got.ItemID != inventory.ItemBoneMeal || got.Count != 1 {
		t.Fatalf("collected output=%+v, want one bone meal", got)
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemComposter {
		t.Fatalf("breaking composter returned %d", got)
	}
}

func TestComposterFailedChanceConsumesCompostableItem(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("composter-chance", [16]byte{43}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 2, Y: 64, Z: 2}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ComposterBlockState(1)) {
		t.Fatal("failed to set composter")
	}
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 1}
	engine.randomTickState = 1 // deterministic next value is above the 30% threshold
	state, used := engine.UseComposter(player.ID, pos)
	if !used || state != inventory.ComposterBlockState(1) {
		t.Fatalf("failed compost roll returned state=%d used=%v", state, used)
	}
	if held := player.Inventory.GetSelectedItem(); !held.IsEmpty() {
		t.Fatalf("failed compost roll did not consume item: %+v", held)
	}
}

func TestComposterCreativeUseDoesNotConsumeCompost(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("creative-composter", [16]byte{44}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	player.GameMode = 1
	pos := world.BlockPos{X: 3, Y: 64, Z: 3}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.ComposterBlockState(0))
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 2}
	if _, used := engine.UseComposter(player.ID, pos); !used {
		t.Fatal("creative compost interaction was not accepted")
	}
	if held := player.Inventory.GetSelectedItem(); held.ItemID != inventory.ItemWheatSeeds || held.Count != 2 {
		t.Fatalf("creative composting consumed items: %+v", held)
	}
}

func TestBreakingReadyComposterAlsoYieldsBoneMeal(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("composter-break", [16]byte{45}, Vec3{X: 0.5, Y: 70, Z: 0.5})
	pos := world.BlockPos{X: 4, Y: 64, Z: 4}
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ComposterBlockState(8)) {
		t.Fatal("failed to set ready composter")
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.ItemComposter {
		t.Fatalf("breaking ready composter returned %d, want composter item", got)
	}
	composters, boneMeal := 0, 0
	for _, stack := range player.Inventory.Slots {
		if stack.ItemID == inventory.ItemComposter {
			composters += stack.Count
		}
		if stack.ItemID == inventory.ItemBoneMeal {
			boneMeal += stack.Count
		}
	}
	if composters != 1 || boneMeal != 1 {
		t.Fatalf("break drops: composter=%d bone_meal=%d, want one of each", composters, boneMeal)
	}
}

func TestComposterMaturationDeadlineSurvivesChunkSaveAndReload(t *testing.T) {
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
	engine.SetWorldClock(500, 500)
	pos := world.BlockPos{X: -3, Y: 70, Z: 18}
	cp := pos.ToChunkPos()
	engine.LoadGeneratedChunk(cp, world.NewChunk(cp))
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, inventory.ComposterBlockState(6)) {
		t.Fatal("failed to seed composter level 6")
	}
	player := engine.AddPlayer("composter-persistence", [16]byte{46}, Vec3{X: -2.5, Y: 70, Z: 18.5})
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = inventory.ItemStack{ItemID: inventory.ItemPumpkinPie, Count: 1}
	state, used := engine.UseComposter(player.ID, pos)
	if !used || state != inventory.ComposterBlockState(7) {
		t.Fatalf("fill to level 7 returned state=%d used=%v", state, used)
	}
	for tick := 0; tick < 5; tick++ {
		engine.Tick()
	}
	if err := engine.SaveAll(); err != nil {
		t.Fatalf("save scheduled composter: %v", err)
	}
	dueTick := engine.composterReadyAt[composterRuntimeKey{Dimension: 0, Position: pos}]
	if dueTick != 520 {
		t.Fatalf("maturation due tick=%d, want 520", dueTick)
	}
	savedChunk, err := storage.LoadChunk(cp)
	if err != nil {
		t.Fatalf("read scheduled composter chunk: %v", err)
	}
	rawTicks, found, err := savedChunk.ExtraNBT(composterTickNBTKey)
	if err != nil || !found {
		t.Fatalf("saved composter timer: found=%v err=%v", found, err)
	}
	savedTicks := rawTicks.(*nbt.ListTag)
	if len(savedTicks.Elements) != 1 || savedTicks.Elements[0].(*nbt.CompoundTag).Get("due").(*nbt.LongTag).Value != dueTick {
		t.Fatalf("saved composter timer data=%#v, want due tick %d", savedTicks, dueTick)
	}
	if err := engine.UnloadChunk(cp); err != nil {
		t.Fatalf("unload chunk with active maturation timer: %v", err)
	}
	for tick := 0; tick < 5; tick++ {
		engine.Tick()
	}
	if _, scheduled := engine.composterReadyAt[composterRuntimeKey{Dimension: 0, Position: pos}]; !scheduled {
		t.Fatal("unloaded chunk lost its active composter timer")
	}

	reloaded := NewEngine()
	reloaded.SetWorldClock(engine.TickCount, engine.WorldTime)
	defer reloaded.CloseStorage()
	if err := reloaded.SetStorage(storage); err != nil {
		t.Fatalf("set restored storage: %v", err)
	}
	if _, err := reloaded.GetChunkInDimensionWithError(0, cp); err != nil {
		t.Fatalf("load saved composter chunk: %v", err)
	}
	for tick := 0; tick < 9; tick++ {
		reloaded.Tick()
	}
	if got := reloaded.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ComposterBlockState(7) {
		t.Fatalf("composter matured before the saved due tick: state=%d", got)
	}
	reloaded.Tick()
	if got := reloaded.GetBlock(pos.X, pos.Y, pos.Z); got != inventory.ComposterBlockState(8) {
		t.Fatalf("composter did not mature at the saved due tick: state=%d", got)
	}
	if err := reloaded.SaveAll(); err != nil {
		t.Fatalf("save matured composter: %v", err)
	}
	saved, err := storage.LoadChunk(cp)
	if err != nil {
		t.Fatalf("read matured chunk: %v", err)
	}
	if _, exists, err := saved.ExtraNBT(composterTickNBTKey); err != nil || exists {
		t.Fatalf("matured chunk retained scheduled tick: exists=%v err=%v", exists, err)
	}
}

func TestLoadedLevelSevenComposterWithoutProjectTimerGetsScheduled(t *testing.T) {
	engine := NewEngine()
	engine.SetWorldClock(240, 240)
	pos := world.BlockPos{X: 7, Y: 66, Z: -2}
	chunk := world.NewChunk(pos.ToChunkPos())
	chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.ComposterBlockState(7))
	engine.LoadGeneratedChunk(chunk.Pos, chunk)
	key := composterRuntimeKey{Dimension: 0, Position: pos}
	if due := engine.composterReadyAt[key]; due != 260 {
		t.Fatalf("imported level-7 composter due tick=%d, want 260", due)
	}
	if _, found, err := chunk.ExtraNBT(composterTickNBTKey); err != nil || !found {
		t.Fatalf("imported composter tick not persisted: found=%v err=%v", found, err)
	}
}
