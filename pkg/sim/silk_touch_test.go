package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestSilkTouchHarvestsBrittleIceAndSculkVein(t *testing.T) {
	for _, test := range []struct {
		name  string
		place func(*Engine, int32, world.BlockPos) bool
		want  int32
	}{
		{
			name: "brittle ice",
			place: func(engine *Engine, playerID int32, pos world.BlockPos) bool {
				return engine.PlaceBlock(playerID, pos, inventory.ItemBrittleIce)
			},
			want: inventory.ItemBrittleIce,
		},
		{
			name: "sculk vein",
			place: func(engine *Engine, playerID int32, pos world.BlockPos) bool {
				return engine.PlaceBlock(playerID, pos, inventory.SculkVeinBlockState(inventory.LichenFaceUp, false))
			},
			want: inventory.ItemSculkVein,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			chunk.SetBlock(8, 63, 8, inventory.ItemStone)
			engine.LoadChunk(world.ChunkPos{}, chunk)
			player := engine.AddPlayer("silk-touch", [16]byte{1}, Vec3{X: 8.5, Y: 64, Z: 10.5})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			if !test.place(engine, player.ID, pos) {
				t.Fatal("failed to place target block")
			}
			tool := silkTouchPickaxe()
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = tool
			got, broken := engine.BreakBlockWithToolStack(player.ID, pos, tool)
			if !broken || got != test.want {
				t.Fatalf("silk-touch break=(%d,%v), want item %d and broken", got, broken, test.want)
			}
			if engine.GetBlock(pos.X, pos.Y, pos.Z) != inventory.ItemAir {
				t.Fatal("target block was not removed")
			}
			drops := engine.GetItemDrops()
			if len(drops) != 1 || drops[0].ItemID != test.want || drops[0].Count != 1 {
				t.Fatalf("world drops = %+v, want one item %d", drops, test.want)
			}
		})
	}
}

func TestSilkTouchPreservesCommonBlocksAndOres(t *testing.T) {
	tests := []struct {
		name       string
		block      int32
		normalDrop int32
	}{
		{name: "stone", block: inventory.ItemStone, normalDrop: inventory.ItemCobblestone},
		{name: "grass block", block: inventory.ItemGrass, normalDrop: inventory.ItemDirt},
		{name: "glass", block: inventory.ItemGlass},
		{name: "ice", block: inventory.ItemIce},
		{name: "coal ore", block: 16, normalDrop: inventory.ItemCoal},
		{name: "gold ore", block: 14, normalDrop: inventory.ItemRawGold},
		{name: "iron ore", block: 15, normalDrop: inventory.ItemRawIron},
		{name: "diamond ore", block: 56, normalDrop: inventory.ItemDiamond},
		{name: "redstone ore", block: 73, normalDrop: 331},
		{name: "lapis ore", block: 74, normalDrop: inventory.ItemLapisLazuli},
		{name: "emerald ore", block: 129, normalDrop: inventory.ItemEmerald},
	}
	for _, name := range []string{
		"minecraft:copper_ore", "minecraft:deepslate_copper_ore",
		"minecraft:deepslate_coal_ore", "minecraft:deepslate_iron_ore",
		"minecraft:deepslate_gold_ore", "minecraft:deepslate_diamond_ore",
		"minecraft:deepslate_emerald_ore", "minecraft:deepslate_lapis_ore",
		"minecraft:deepslate_redstone_ore", "minecraft:nether_quartz_ore",
		"minecraft:ancient_debris",
	} {
		definition, ok := inventory.ExtendedBlockByName(name)
		if !ok {
			t.Fatalf("registered block %s not found", name)
		}
		normalDrop := definition.DropRuntimeID
		if normalDrop == inventory.ItemAir {
			normalDrop = definition.RuntimeID
		}
		tests = append(tests, struct {
			name       string
			block      int32
			normalDrop int32
		}{name: name, block: definition.RuntimeID, normalDrop: normalDrop})
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, silk := range []bool{false, true} {
				engine := NewEngine()
				chunk := world.NewChunk(world.ChunkPos{})
				pos := world.BlockPos{X: 8, Y: 64, Z: 8}
				chunk.SetBlock(pos.X, pos.Y, pos.Z, test.block)
				engine.LoadChunk(world.ChunkPos{}, chunk)
				player := engine.AddPlayer("silk-touch-common", [16]byte{3}, Vec3{X: 8.5, Y: 65, Z: 10.5})
				tool := inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1}
				if silk {
					tool = silkTouchPickaxe()
				}
				player.Inventory.Slots[player.Inventory.SelectedHotbar] = tool
				if _, broken := engine.BreakBlockWithToolStack(player.ID, pos, tool); !broken {
					t.Fatal("block was not broken")
				}
				drops := engine.GetItemDrops()
				if silk {
					if len(drops) != 1 || drops[0].ItemID != test.block || drops[0].Count != 1 {
						t.Fatalf("Silk Touch drops = %+v, want one block item %d", drops, test.block)
					}
				} else if test.normalDrop == inventory.ItemAir {
					if len(drops) != 0 {
						t.Fatalf("ordinary drops = %+v, want no drop", drops)
					}
				} else if len(drops) != 1 || drops[0].ItemID != test.normalDrop {
					t.Fatalf("ordinary drops = %+v, want item %d", drops, test.normalDrop)
				}
			}
		})
	}
}

func TestSilkTouchHarvestsFoliageAndShearBlocks(t *testing.T) {
	for _, test := range []struct {
		name  string
		block int32
		item  int32
	}{
		{name: "oak leaves", block: 18, item: 18},
		{name: "cobweb", block: inventory.ItemCobweb, item: inventory.ItemCobweb},
		{name: "glow lichen", block: inventory.GlowLichenBlockState(1, false), item: inventory.ItemGlowLichen},
		{name: "vine", block: inventory.ItemVines, item: inventory.ItemVines},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			chunk.SetBlock(pos.X, pos.Y, pos.Z, test.block)
			engine.LoadChunk(world.ChunkPos{}, chunk)
			player := engine.AddPlayer("silk-touch-foliage", [16]byte{4}, Vec3{X: 8.5, Y: 65, Z: 10.5})
			tool := silkTouchPickaxe()
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = tool
			got, broken := engine.BreakBlockWithToolStack(player.ID, pos, tool)
			if !broken || got != test.item {
				t.Fatalf("Silk Touch break=(%d,%v), want item %d", got, broken, test.item)
			}
			drops := engine.GetItemDrops()
			if len(drops) != 1 || drops[0].ItemID != test.item || drops[0].Count != 1 {
				t.Fatalf("Silk Touch drops = %+v, want one item %d", drops, test.item)
			}
		})
	}
}

func TestFortuneMultipliesOreDropsAndSilkTouchTakesPrecedence(t *testing.T) {
	for _, test := range []struct {
		name      string
		tool      inventory.ItemStack
		wantItem  int32
		wantCount int
	}{
		{name: "no fortune", tool: inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1}, wantItem: inventory.ItemCoal, wantCount: 1},
		{name: "fortune III", tool: enchantedPickaxe(3, false), wantItem: inventory.ItemCoal, wantCount: 4},
		{name: "silk touch overrides fortune", tool: enchantedPickaxe(3, true), wantItem: 16, wantCount: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			chunk.SetBlock(pos.X, pos.Y, pos.Z, 16) // Coal ore has a base drop count of one.
			engine.LoadChunk(world.ChunkPos{}, chunk)
			player := engine.AddPlayer("fortune-miner", [16]byte{5}, Vec3{X: 8.5, Y: 65, Z: 10.5})
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = test.tool
			seed := seedForFortuneRemainder(5, 4)
			engine.mu.Lock()
			engine.randomTickState = seed
			engine.mu.Unlock()
			if _, broken := engine.BreakBlockWithToolStack(player.ID, pos, test.tool); !broken {
				t.Fatal("ore was not broken")
			}
			drops := engine.GetItemDrops()
			if len(drops) != 1 || drops[0].ItemID != test.wantItem || drops[0].Count != test.wantCount {
				t.Fatalf("drops = %+v, want item %d count %d", drops, test.wantItem, test.wantCount)
			}
		})
	}
}

func TestGlowstoneAndMelonMiningDrops(t *testing.T) {
	for _, test := range []struct {
		name     string
		block    int32
		drop     int32
		min, max int
		fortune3 int
	}{
		{name: "glowstone", block: inventory.ItemGlowstoneBlock, drop: inventory.ItemGlowstoneDust, min: 2, max: 4, fortune3: 4},
		{name: "melon", block: inventory.ItemMelon, drop: inventory.ItemMelonSlice, min: 3, max: 7, fortune3: 9},
		{name: "sea lantern", block: inventory.ItemSeaLantern, drop: inventory.ItemPrismarineCrystals, min: 2, max: 3, fortune3: 5},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, mode := range []struct {
				name string
				tool inventory.ItemStack
			}{
				{name: "ordinary", tool: inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1}},
				{name: "fortune III", tool: enchantedPickaxe(3, false)},
				{name: "silk touch", tool: silkTouchPickaxe()},
			} {
				t.Run(mode.name, func(t *testing.T) {
					engine := NewEngine()
					chunk := world.NewChunk(world.ChunkPos{})
					pos := world.BlockPos{X: 8, Y: 64, Z: 8}
					chunk.SetBlock(pos.X, pos.Y, pos.Z, test.block)
					engine.LoadChunk(world.ChunkPos{}, chunk)
					player := engine.AddPlayer("special-block-drop", [16]byte{8}, Vec3{X: 8.5, Y: 65, Z: 10.5})
					player.Inventory.Slots[player.Inventory.SelectedHotbar] = mode.tool
					if _, broken := engine.BreakBlockWithToolStack(player.ID, pos, mode.tool); !broken {
						t.Fatal("block was not broken")
					}
					drops := engine.GetItemDrops()
					wantItem := test.drop
					if mode.name == "silk touch" {
						wantItem = test.block
					}
					if len(drops) != 1 || drops[0].ItemID != wantItem {
						t.Fatalf("drops = %+v, want one item %d", drops, wantItem)
					}
					if mode.name == "silk touch" {
						if drops[0].Count != 1 {
							t.Fatalf("Silk Touch count=%d, want 1", drops[0].Count)
						}
					} else {
						low, high := test.min, test.max
						if mode.name == "fortune III" {
							high = test.fortune3
						}
						if drops[0].Count < low || drops[0].Count > high {
							t.Fatalf("%s count=%d, want %d..%d", mode.name, drops[0].Count, low, high)
						}
					}
				})
			}
		})
	}
}

func TestFortuneDiscreteGlowstoneAndMelonDistributions(t *testing.T) {
	for _, test := range []struct {
		name  string
		block int32
		want  []int
	}{
		{name: "glowstone fortune III", block: inventory.ItemGlowstoneBlock, want: []int{2, 3, 4, 4, 4, 4}},
		{name: "melon fortune III", block: inventory.ItemMelon, want: []int{3, 4, 5, 6, 7, 8, 9, 9}},
		{name: "sea lantern fortune III", block: inventory.ItemSeaLantern, want: []int{2, 3, 4, 5, 5}},
	} {
		t.Run(test.name, func(t *testing.T) {
			for roll, want := range test.want {
				got, ok := fortuneDiscreteBlockDrop(test.block, 3, uint64(roll))
				if !ok || got != want {
					t.Errorf("roll %d got (%d,%v), want (%d,true)", roll, got, ok, want)
				}
			}
		})
	}
}

func TestFortuneAppliesToRegisteredOreBlocks(t *testing.T) {
	for _, name := range []string{
		"minecraft:copper_ore", "minecraft:deepslate_copper_ore",
		"minecraft:deepslate_coal_ore", "minecraft:deepslate_iron_ore",
		"minecraft:deepslate_gold_ore", "minecraft:deepslate_diamond_ore",
		"minecraft:deepslate_emerald_ore", "minecraft:deepslate_lapis_ore",
		"minecraft:deepslate_redstone_ore", "minecraft:nether_quartz_ore",
	} {
		definition, ok := inventory.ExtendedBlockByName(name)
		if !ok {
			t.Fatalf("registered ore %s not found", name)
		}
		if !fortuneAffectsBlock(definition.RuntimeID) {
			t.Errorf("Fortune does not apply to registered ore %s", name)
		}
	}
	ancientDebris, ok := inventory.ExtendedBlockByName("minecraft:ancient_debris")
	if !ok {
		t.Fatal("registered ancient debris block not found")
	}
	if fortuneAffectsBlock(inventory.ItemStone) || fortuneAffectsBlock(ancientDebris.RuntimeID) {
		t.Fatal("Fortune incorrectly applies to stone or ancient debris")
	}
}

func TestFortuneDropMultiplierMatchesOreDistribution(t *testing.T) {
	for _, test := range []struct {
		level int
		roll  uint64
		want  int
	}{
		{level: 1, roll: 0, want: 1}, {level: 1, roll: 1, want: 1}, {level: 1, roll: 2, want: 2},
		{level: 2, roll: 0, want: 1}, {level: 2, roll: 1, want: 1}, {level: 2, roll: 2, want: 2}, {level: 2, roll: 3, want: 3},
		{level: 3, roll: 0, want: 1}, {level: 3, roll: 1, want: 1}, {level: 3, roll: 2, want: 2}, {level: 3, roll: 3, want: 3}, {level: 3, roll: 4, want: 4},
	} {
		if got := fortuneDropMultiplier(test.level, test.roll); got != test.want {
			t.Errorf("fortune level %d roll %d multiplier=%d, want %d", test.level, test.roll, got, test.want)
		}
	}
}

func TestGravelFortuneFlintChanceAndSilkTouch(t *testing.T) {
	for _, test := range []struct {
		name      string
		level     int
		remainder uint64
		want      int32
	}{
		{name: "no fortune flint", level: 0, remainder: 0, want: inventory.ItemFlint},
		{name: "no fortune gravel", level: 0, remainder: 1, want: 13},
		{name: "fortune I flint", level: 1, remainder: 0, want: inventory.ItemFlint},
		{name: "fortune I gravel", level: 1, remainder: 1, want: 13},
		{name: "fortune II flint", level: 2, remainder: 0, want: inventory.ItemFlint},
		{name: "fortune II gravel", level: 2, remainder: 1, want: 13},
		{name: "fortune III always flint", level: 3, remainder: 1, want: inventory.ItemFlint},
		{name: "silk touch keeps gravel", level: 3, remainder: 0, want: 13},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			chunk.SetBlock(pos.X, pos.Y, pos.Z, 13)
			engine.LoadChunk(world.ChunkPos{}, chunk)
			player := engine.AddPlayer("gravel-fortune", [16]byte{6}, Vec3{X: 8.5, Y: 65, Z: 10.5})
			tool := inventory.ItemStack{ItemID: inventory.ItemDiamondShovel, Count: 1}
			if test.name == "silk touch keeps gravel" {
				tool = enchantedPickaxe(int32(test.level), true)
			} else if test.level > 0 {
				tool = enchantedPickaxe(int32(test.level), false)
			}
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = tool
			seed := seedForFortuneRemainder(map[bool]uint64{true: 7, false: 10}[test.level == 1], test.remainder)
			if test.level == 2 {
				seed = seedForFortuneRemainder(4, test.remainder)
			} else if test.level == 3 {
				seed = seedForFortuneRemainder(5, test.remainder)
			}
			engine.mu.Lock()
			engine.randomTickState = seed
			engine.mu.Unlock()
			if _, broken := engine.BreakBlockWithToolStack(player.ID, pos, tool); !broken {
				t.Fatal("gravel was not broken")
			}
			drops := engine.GetItemDrops()
			if len(drops) != 1 || drops[0].ItemID != test.want || drops[0].Count != 1 {
				t.Fatalf("gravel drops = %+v, want item %d x1", drops, test.want)
			}
		})
	}
}

func TestFortuneLeafDropRatesAndAdditionalLoot(t *testing.T) {
	for level, want := range []int{20, 16, 12, 10} {
		if got := leafSaplingDropDenominator(18, level); got != want {
			t.Errorf("oak leaf Fortune %d sapling denominator=%d, want %d", level, got, want)
		}
	}
	jungleLeaves, ok := inventory.ExtendedBlockByName("minecraft:jungle_leaves")
	if !ok {
		t.Fatal("jungle leaves definition not found")
	}
	for level, want := range []int{40, 36, 32, 24} {
		if got := leafSaplingDropDenominator(jungleLeaves.RuntimeID, level); got != want {
			t.Errorf("jungle leaf Fortune %d sapling denominator=%d, want %d", level, got, want)
		}
	}
	for level, want := range []int{50, 45, 40, 30} {
		if got := leafStickDropDenominator(level); got != want {
			t.Errorf("Fortune %d stick denominator=%d, want %d", level, got, want)
		}
	}
	for level, want := range []int{200, 180, 160, 120} {
		if got := leafAppleDropDenominator(level); got != want {
			t.Errorf("Fortune %d apple denominator=%d, want %d", level, got, want)
		}
	}

	engine := NewEngine()
	chunk := world.NewChunk(world.ChunkPos{})
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	chunk.SetBlock(pos.X, pos.Y, pos.Z, 18)
	engine.LoadChunk(world.ChunkPos{}, chunk)
	player := engine.AddPlayer("fortune-leaves", [16]byte{7}, Vec3{X: 8.5, Y: 65, Z: 10.5})
	tool := enchantedPickaxe(3, false)
	player.Inventory.Slots[player.Inventory.SelectedHotbar] = tool
	engine.mu.Lock()
	engine.randomTickState = seedForLeafBonusDrops()
	engine.mu.Unlock()
	if _, broken := engine.BreakBlockWithToolStack(player.ID, pos, tool); !broken {
		t.Fatal("oak leaves were not broken")
	}
	drops := engine.GetItemDrops()
	if len(drops) != 3 {
		t.Fatalf("Fortune III oak leaf drops=%+v, want sapling, sticks, and apple", drops)
	}
	got := make(map[int32]int, len(drops))
	for _, drop := range drops {
		got[drop.ItemID] += drop.Count
	}
	if got[6] != 1 || got[inventory.ItemStick] < 1 || got[inventory.ItemStick] > 2 || got[inventory.ItemApple] != 1 {
		t.Fatalf("Fortune III oak leaf drops=%+v, want one oak sapling, one or two sticks, and one apple", drops)
	}
}

func TestSilkTouchRequiresPositiveEnchantmentLevel(t *testing.T) {
	for _, level := range []int32{0, -1} {
		tool := silkTouchPickaxe()
		levels := tool.Components.Get("minecraft:enchantments").(*nbt.CompoundTag).Get("levels").(*nbt.CompoundTag)
		levels.Put("minecraft:silk_touch", &nbt.IntTag{Value: level})
		if hasSilkTouch(tool) {
			t.Errorf("Silk Touch level %d was treated as active", level)
		}
	}
	if hasSilkTouch(inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1}) {
		t.Fatal("unenchanted pickaxe was treated as Silk Touch")
	}
}

func TestPlayerSelectedItemStackReturnsDetachedComponents(t *testing.T) {
	engine := NewEngine()
	player := engine.AddPlayer("detached-tool", [16]byte{2}, Vec3{X: 0.5, Y: 64, Z: 0.5})
	player.Inventory.Slots[0] = silkTouchPickaxe()
	selected := engine.PlayerSelectedItemStack(player.ID)
	levels := selected.Components.Get("minecraft:enchantments").(*nbt.CompoundTag).Get("levels").(*nbt.CompoundTag)
	levels.Put("minecraft:silk_touch", &nbt.IntTag{Value: 0})
	if !hasSilkTouch(engine.PlayerSelectedItemStack(player.ID)) {
		t.Fatal("mutating the returned selected-stack copy changed the authoritative enchantment")
	}
}

func silkTouchPickaxe() inventory.ItemStack {
	return enchantedPickaxe(0, true)
}

func enchantedPickaxe(fortune int32, silkTouch bool) inventory.ItemStack {
	components := nbt.NewCompound()
	enchantments := nbt.NewCompound()
	levels := nbt.NewCompound()
	if silkTouch {
		levels.Put("minecraft:silk_touch", &nbt.IntTag{Value: 1})
	}
	if fortune > 0 {
		levels.Put("minecraft:fortune", &nbt.IntTag{Value: fortune})
	}
	enchantments.Put("levels", levels)
	components.Put("minecraft:enchantments", enchantments)
	return inventory.ItemStack{ItemID: inventory.ItemDiamondPickaxe, Count: 1, Components: components}
}

func seedForFortuneRemainder(modulus, remainder uint64) uint64 {
	for seed := uint64(1); seed < 1_000_000; seed++ {
		x := seed
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%modulus == remainder {
			return seed
		}
	}
	panic("could not find deterministic fortune RNG seed")
}

func seedForLeafBonusDrops() uint64 {
	for seed := uint64(1); seed < 10_000_000; seed++ {
		x := seed
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%10 != 0 { // Fortune III oak sapling.
			continue
		}
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%30 != 0 { // Fortune III sticks.
			continue
		}
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17 // Stick quantity roll.
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		if x%120 == 0 { // Fortune III oak apple.
			return seed
		}
	}
	panic("could not find deterministic leaf loot RNG seed")
}
