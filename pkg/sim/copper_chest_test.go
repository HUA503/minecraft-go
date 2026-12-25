package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestCopperChestPairingAcrossChunkBoundaryAndVariantDifference(t *testing.T) {
	engine := NewEngine()
	left := world.BlockPos{X: 15, Y: 64, Z: 0}
	right := world.BlockPos{X: 16, Y: 64, Z: 0}
	leftState := inventory.CopperChestBlockState(inventory.CopperChestItem(0, false), inventory.CopperChestFacingSouth, inventory.CopperChestTypeLeft, false, false)
	rightState := inventory.CopperChestBlockState(inventory.CopperChestItem(3, true), inventory.CopperChestFacingSouth, inventory.CopperChestTypeRight, false, false)
	for _, placed := range []struct {
		pos   world.BlockPos
		state int32
	}{{left, leftState}, {right, rightState}} {
		if !engine.SetBlockChecked(placed.pos.X, placed.pos.Y, placed.pos.Z, placed.state) {
			t.Fatalf("place copper chest at %v", placed.pos)
		}
	}
	if got, ok := engine.ChestPartner(left); !ok || got != right {
		t.Fatalf("left partner=(%v,%v), want %v", got, ok, right)
	}
	if got, ok := engine.ChestPartner(right); !ok || got != left {
		t.Fatalf("right partner=(%v,%v), want %v", got, ok, left)
	}
}

func TestBreakingCopperChestSpillsContentsAndRemovesEntity(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: 6}
	player := engine.AddPlayer("copper-chest-breaker", [16]byte{}, Vec3{X: 4.5, Y: 64, Z: 6.5})
	state := inventory.CopperChestBlockState(inventory.CopperChestItem(2, true), inventory.CopperChestFacingWest, inventory.CopperChestTypeSingle, false, true)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("place copper chest")
	}
	if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[26] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 11}
		return chest
	}) {
		t.Fatal("fill copper chest")
	}
	if got := engine.BreakBlock(player.ID, pos); got != inventory.CopperChestItem(2, true) {
		t.Fatalf("breaking copper chest returned item %d", got)
	}
	found := false
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemDiamond && drop.Count == 11 {
			found = true
		}
	}
	if !found {
		t.Fatalf("copper chest contents did not spill: %+v", engine.ItemDrops)
	}
	if got := engine.ChestSnapshot(pos).Slots[26]; !got.IsEmpty() {
		t.Fatalf("broken copper chest retained contents: %+v", got)
	}
}

func TestCopperChestOxidationPreservesInventory(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: 6}
	state := inventory.CopperChestBlockState(inventory.CopperChestItem(1, false), inventory.CopperChestFacingWest, inventory.CopperChestTypeSingle, false, true)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) {
		t.Fatal("place copper chest")
	}
	if !engine.UpdateChest(pos, func(chest inventory.ChestBlockEntity) inventory.ChestBlockEntity {
		chest.Slots[8] = inventory.ItemStack{ItemID: inventory.ItemDiamond, Count: 7}
		return chest
	}) {
		t.Fatal("fill copper chest")
	}
	engine.mu.Lock()
	for seed := uint64(1); ; seed++ {
		candidate := seed
		if nextCopperTestRandom(&candidate)%1125 < 64 {
			engine.randomTickState = seed
			break
		}
	}
	got := engine.randomTickCopperChestLocked(pos, state)
	engine.mu.Unlock()
	if !got {
		t.Fatal("isolated unwaxed chest did not pass deterministic oxidation tick")
	}
	engine.mu.Lock()
	newState := engine.getBlockLocked(pos.X, pos.Y, pos.Z)
	engine.mu.Unlock()
	itemID, facing, chestType, open, wet, ok := inventory.CopperChestStateProperties(newState)
	stage, waxed, itemOK := inventory.CopperChestItemProperties(itemID)
	if !ok || !itemOK || stage != 2 || waxed || facing != inventory.CopperChestFacingWest || chestType != inventory.CopperChestTypeSingle || open || !wet {
		t.Fatalf("oxidized state lost properties: item=%d facing=%d type=%d open=%t wet=%t ok=%t", itemID, facing, chestType, open, wet, ok)
	}
	if got := engine.ChestSnapshot(pos).Slots[8]; got.ItemID != inventory.ItemDiamond || got.Count != 7 {
		t.Fatalf("oxidation changed stored item: %+v", got)
	}
}

func nextCopperTestRandom(state *uint64) uint64 {
	x := *state
	if x == 0 {
		x = 0x9e3779b97f4a7c15
	}
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*state = x
	return x
}

func TestCopperChestNearbyLessOxidizedChestBlocksOxidation(t *testing.T) {
	engine := NewEngine()
	pos := world.BlockPos{X: 4, Y: 64, Z: 6}
	state := inventory.CopperChestBlockState(inventory.CopperChestItem(2, false), inventory.CopperChestFacingNorth, inventory.CopperChestTypeSingle, false, false)
	neighbor := inventory.CopperChestBlockState(inventory.CopperChestItem(1, false), inventory.CopperChestFacingNorth, inventory.CopperChestTypeSingle, false, false)
	if !engine.SetBlockChecked(pos.X, pos.Y, pos.Z, state) || !engine.SetBlockChecked(pos.X+1, pos.Y, pos.Z, neighbor) {
		t.Fatal("place copper chests")
	}
	engine.mu.Lock()
	engine.randomTickState = 1
	got := engine.randomTickCopperChestLocked(pos, state)
	newState := engine.getBlockLocked(pos.X, pos.Y, pos.Z)
	engine.mu.Unlock()
	if got || newState != state {
		t.Fatal("less oxidized nearby copper chest did not block oxidation")
	}
}
