package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func requireComparatorOutput(t *testing.T, e *Engine, pos world.BlockPos, want int) {
	t.Helper()
	state := e.GetBlock(pos.X, pos.Y, pos.Z)
	_, _, powered, output, ok := inventory.ComparatorStateProperties(state)
	if !ok || powered != (want > 0) || output != want {
		t.Fatalf("tick %d at %v: state=%d power=(%t,%d), want %d", e.TickCount, pos, state, powered, output, want)
	}
}

func TestComparatorReadsPairedChestAndPreservesWireStrength(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 15, Y: 64, Z: 8}
	input := world.BlockPos{X: 16, Y: 64, Z: 7}
	e.SetBlock(15, 64, 7, inventory.ItemChest)
	e.SetBlock(16, 64, 7, inventory.ItemChest)
	if !e.UpdateChest(input, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		for i := range chest.Slots {
			chest.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
		}
		return chest
	}) {
		t.Fatal("fill second half")
	}
	e.SetBlock(15, 64, 8, inventory.ComparatorBlockState(2, false, false, 0))
	e.SetBlock(14, 64, 8, inventory.RedstoneLampOff)
	for z := int32(9); z <= 10; z++ {
		e.SetBlock(15, 64, z, inventory.RedstoneWireBlockState(0, [4]int{}))
	}
	for _, want := range []int{0, 0, 8} {
		e.Tick()
		requireComparatorOutput(t, e, pos, want)
	}
	for z, want := range map[int32]int{9: 8, 10: 7} {
		if power, _, ok := inventory.RedstoneWireStateProperties(e.GetBlock(15, 64, z)); !ok || power != want {
			t.Fatalf("wire z=%d power=%d want %d", z, power, want)
		}
	}
	if e.GetBlock(14, 64, 8) != inventory.RedstoneLampOff {
		t.Fatal("side lamp should be off")
	}
	e.SetBlock(16, 64, 7, inventory.ItemAir)
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, pos, 0)
}

func TestComparatorReadsShelfSlotPresenceFromItsBack(t *testing.T) {
	e := NewEngine()
	shelfPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	comparatorPos := world.BlockPos{X: 8, Y: 64, Z: 9}
	e.SetBlock(shelfPos.X, shelfPos.Y, shelfPos.Z, inventory.WoodShelfBlockState(inventory.FirstWoodShelfItem, inventory.WoodShelfFacingNorth, false))
	e.SetBlock(comparatorPos.X, comparatorPos.Y, comparatorPos.Z, inventory.ComparatorBlockState(2, false, false, 0))
	for _, tc := range []struct {
		name string
		mask uint8
		want int
	}{
		{"empty", 0, 0},
		{"left", 1, 1},
		{"middle", 2, 2},
		{"right", 4, 4},
		{"all", 7, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !e.UpdateChest(shelfPos, func(shelf inventory.ChestBlockEntity) inventory.ChestBlockEntity {
				for slot := 0; slot < inventory.WoodShelfSlotCount; slot++ {
					shelf.Slots[slot] = inventory.ItemStack{}
					if tc.mask&(1<<slot) != 0 {
						shelf.Slots[slot] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}
					}
				}
				return shelf
			}) {
				t.Fatal("update shelf contents")
			}
			for range 3 {
				e.Tick()
			}
			requireComparatorOutput(t, e, comparatorPos, tc.want)
		})
	}
	// A comparator touching the shelf front must not read it; the rear of this
	// north-facing shelf is on its south side.
	wrongSide := world.BlockPos{X: 8, Y: 64, Z: 7}
	e.SetBlock(wrongSide.X, wrongSide.Y, wrongSide.Z, inventory.ComparatorBlockState(0, false, false, 0))
	if !e.UpdateChest(shelfPos, func(shelf inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		shelf.Slots[2] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 1}
		return shelf
	}) {
		t.Fatal("seed shelf front-side check")
	}
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, wrongSide, 0)
}

func TestComparatorReadsCopperGolemStatuePose(t *testing.T) {
	e := NewEngine()
	statuePos := world.BlockPos{X: 8, Y: 64, Z: 7}
	comparatorPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	e.SetBlock(comparatorPos.X, comparatorPos.Y, comparatorPos.Z, inventory.ComparatorBlockState(2, false, false, 0))
	for pose := inventory.CopperGolemPoseStanding; pose <= inventory.CopperGolemPoseStar; pose++ {
		state := inventory.CopperGolemStatueBlockState(inventory.FirstCopperGolemStatueItem, pose, 0, false)
		e.SetBlock(statuePos.X, statuePos.Y, statuePos.Z, state)
		for range 3 {
			e.Tick()
		}
		requireComparatorOutput(t, e, comparatorPos, int(pose)+1)
	}
}

func TestComparatorModesSampleInputsAtDeadline(t *testing.T) {
	e := NewEngine()
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	e.SetBlock(8, 64, 8, inventory.ComparatorBlockState(2, false, false, 0))
	e.SetBlock(8, 64, 9, inventory.RedstoneLampOff)
	e.SetBlock(8, 64, 7, inventory.CakeBlockState(1))
	e.SetBlock(9, 64, 8, inventory.ComparatorBlockState(3, false, false, 0))
	e.SetBlock(10, 64, 8, inventory.ComposterBlockState(6))
	for range 6 {
		e.Tick()
	}
	requireComparatorOutput(t, e, pos, 12)
	if e.GetBlock(8, 64, 9) != inventory.ItemRedstoneLamp {
		t.Fatal("front lamp did not light")
	}
	if !e.CycleComparatorMode(pos) {
		t.Fatal("could not toggle mode")
	}
	for i := range 3 {
		e.SetBlock(8, 64, 7, inventory.CakeBlockState(i))
		e.Tick()
	}
	requireComparatorOutput(t, e, pos, 4)
	if !e.CycleComparatorMode(pos) {
		t.Fatal("could not restore comparison")
	}
	e.SetBlock(8, 64, 7, inventory.CakeBlockState(5))
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, pos, 0)
	if e.GetBlock(8, 64, 9) != inventory.RedstoneLampOff {
		t.Fatal("lamp stayed on")
	}
	e.SetBlock(9, 64, 8, inventory.CakeBlockState(0))
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, pos, 4)
}

func TestComparatorSaveReloadAndSupportRemoval(t *testing.T) {
	storage, err := world.NewSaveManager(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	e := NewEngine()
	defer e.CloseStorage()
	if err := e.SetStorage(storage); err != nil {
		t.Fatal(err)
	}
	pos := world.BlockPos{X: -3, Y: 64, Z: 5}
	support := world.BlockPos{X: -3, Y: 63, Z: 5}
	if e.PlaceBlock(0, pos, inventory.ItemComparator) {
		t.Fatal("placed without support")
	}
	e.SetBlock(-3, 63, 5, inventory.ItemStone)
	e.SetBlock(-3, 64, 4, inventory.CakeBlockState(2))
	if !e.PlaceBlock(0, pos, inventory.ItemComparator) || !e.CycleComparatorMode(pos) {
		t.Fatal("place or toggle failed")
	}
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, pos, 10)
	if err := e.UnloadChunk(pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	if _, err := e.GetChunkInDimensionWithError(0, pos.ToChunkPos()); err != nil {
		t.Fatal(err)
	}
	requireComparatorOutput(t, e, pos, 10)
	if got := e.GetBlock(-3, 64, 5); got != inventory.ComparatorBlockState(2, true, true, 10) {
		t.Fatalf("restored state=%d", got)
	}
	e.SetBlock(-3, 64, 4, inventory.ItemAir)
	for range 3 {
		e.Tick()
	}
	requireComparatorOutput(t, e, pos, 0)
	e.BreakBlock(0, support)
	if e.GetBlock(-3, 64, 5) != inventory.ItemAir || e.CycleComparatorMode(pos) {
		t.Fatal("comparator survived loss of support")
	}
	count := 0
	for _, drop := range e.GetItemDrops() {
		if drop.ItemID == inventory.ItemComparator {
			count += int(drop.Count)
		}
	}
	if count != 1 {
		t.Fatalf("dropped %d comparators", count)
	}
}

func TestRedstoneLampPlacementStateDropAndPalette(t *testing.T) {
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	for _, powered := range []bool{true, false} {
		e := NewEngine()
		want := inventory.RedstoneLampOff
		if powered {
			e.SetBlock(8, 64, 7, 152)
			want = inventory.ItemRedstoneLamp
		}
		if !e.PlaceBlock(0, pos, inventory.ItemRedstoneLamp) || e.GetBlock(8, 64, 8) != want {
			t.Fatalf("lamp placement powered=%t state=%d", powered, e.GetBlock(8, 64, 8))
		}
		name, props, ok := inventory.BlockStateNBT(want)
		if got, valid := inventory.BlockStateFromNBT(name, props); !ok || !valid || got != want || name != "minecraft:redstone_lamp" {
			t.Fatalf("lamp palette name=%s props=%v got %d", name, props, got)
		}
		if got := e.BreakBlock(0, pos); got != inventory.ItemRedstoneLamp {
			t.Fatalf("lamp dropped %d", got)
		}
	}
}
