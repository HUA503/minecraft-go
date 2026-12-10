package inventory

import "testing"

func TestSulfurSpikeAllStatesRoundTripAndTextures(t *testing.T) {
	for _, down := range []bool{false, true} {
		for thickness := DripstoneTip; thickness <= DripstoneBase; thickness++ {
			for _, wet := range []bool{false, true} {
				state := SulfurSpikeBlockState(down, thickness, wet)
				gotDown, gotThickness, gotWet, ok := SulfurSpikeStateProperties(state)
				if !ok || gotDown != down || gotThickness != thickness || gotWet != wet {
					t.Fatalf("state round trip (%t,%d,%t) = (%t,%d,%t,%t)", down, thickness, wet, gotDown, gotThickness, gotWet, ok)
				}
				name, properties, ok := BlockStateNBT(state)
				if !ok || name != "minecraft:sulfur_spike" {
					t.Fatalf("NBT name for state %d = %q, ok=%t", state, name, ok)
				}
				decoded, ok := BlockStateFromNBT(name, properties)
				if !ok || decoded != state {
					t.Fatalf("NBT round trip state %d = %d, ok=%t", state, decoded, ok)
				}
				wantDirection := "up"
				if down {
					wantDirection = "down"
				}
				wantThickness := [...]string{"tip", "tip_merge", "frustum", "middle", "base"}[thickness]
				if properties["vertical_direction"] != wantDirection || properties["thickness"] != wantThickness {
					t.Fatalf("state %d has unexpected properties %v", state, properties)
				}
				texture := SulfurSpikeSegmentTexture(state)
				if texture == "" {
					t.Fatalf("state %d has no segment texture", state)
				}
			}
		}
	}
	if SulfurSpikeBlockState(false, PointedDripstoneThickness(5), false) != 0 || IsSulfurSpike(SulfurSpikeStateBase+20) {
		t.Fatal("invalid sulfur spike states were accepted")
	}
}

func TestSulfurSpikeCreativeItemIsPlaceableNaturalEntry(t *testing.T) {
	items := SearchCreativeCatalog(CreativeNatural, "minecraft:sulfur_spike")
	if len(items) != 1 || items[0].ID != ItemSulfurSpike || !IsPlaceableBlock(ItemSulfurSpike) {
		t.Fatalf("sulfur spike creative mapping = %#v", items)
	}
	definition, ok := ExtendedBlockByID(ItemSulfurSpike)
	if !ok || definition.Name != "minecraft:sulfur_spike" || definition.DropRuntimeID != ItemSulfurSpike {
		t.Fatalf("sulfur spike block definition = %+v, ok=%t", definition, ok)
	}
}

func TestFourSulfurSpikesCraftOneSulfurBlock(t *testing.T) {
	grid := []int32{ItemSulfurSpike, ItemSulfurSpike, ItemSulfurSpike, ItemSulfurSpike}
	output, ok := NewCraftingManager().MatchCrafting(grid, 2)
	if !ok || output != (ItemStack{ItemID: 10004, Count: 1}) {
		t.Fatalf("four spike recipe = (%+v, %t)", output, ok)
	}
	grid[3] = ItemAir
	if _, ok := NewCraftingManager().MatchCrafting(grid, 2); ok {
		t.Fatal("three sulfur spikes unexpectedly crafted a sulfur block")
	}
}
