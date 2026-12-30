package sim

import (
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func TestHoePlantsAndHarvestsWheat(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWoodenHoe, Count: 1}
	engine.SetBlock(8, 63, 8, inventory.ItemDirt)
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	if !engine.TillFarmland(player.ID, soil) {
		t.Fatal("hoe did not till dirt")
	}
	if got := engine.GetBlock(8, 63, 8); !inventory.IsFarmland(got) {
		t.Fatalf("tilled block = %d, want farmland state", got)
	}
	if got := player.Inventory.Slots[0].Damage; got != 1 {
		t.Fatalf("hoe damage = %d, want one durability point", got)
	}
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 2}
	if !engine.PlantWheat(player.ID, soil) {
		t.Fatal("wheat seed did not plant on farmland")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("seeds remaining = %d, want 1", got)
	}
	crop := world.BlockPos{X: 8, Y: 64, Z: 8}
	if got := engine.GetBlock(crop.X, crop.Y, crop.Z); got != inventory.WheatCropBlockState(0) {
		t.Fatalf("planted crop state = %d, want age zero", got)
	}
	engine.SetBlock(9, 63, 8, 9) // adjacent water hydrates the soil
	engine.mu.Lock()
	engine.randomTickFarmlandLocked(soil, engine.getBlockLocked(soil.X, soil.Y, soil.Z))
	for i := 0; i < 500; i++ {
		engine.randomTickCropLocked(crop, engine.getBlockLocked(crop.X, crop.Y, crop.Z))
	}
	if age, ok := inventory.WheatCropAge(engine.getBlockLocked(crop.X, crop.Y, crop.Z)); !ok || age == 0 {
		engine.mu.Unlock()
		t.Fatalf("random ticks did not advance wheat growth: age=%d valid=%v", age, ok)
	}
	engine.setBlockLocked(crop.X, crop.Y, crop.Z, inventory.WheatCropBlockState(7))
	engine.mu.Unlock()
	serialized := engine.World[chunkPos].ToNBT()
	restored, err := world.ChunkFromNBT(serialized)
	if err != nil {
		t.Fatalf("serialize and restore farm chunk: %v", err)
	}
	if got := restored.GetBlock(soil.X, soil.Y, soil.Z); got != inventory.FarmlandBlockState(7) {
		t.Fatalf("restored farmland state = %d, want hydrated farmland", got)
	}
	if got := restored.GetBlock(crop.X, crop.Y, crop.Z); got != inventory.WheatCropBlockState(7) {
		t.Fatalf("restored mature crop state = %d, want age 7", got)
	}
	if moisture, ok := inventory.FarmlandMoisture(engine.GetBlock(soil.X, soil.Y, soil.Z)); !ok || moisture != 7 {
		t.Fatalf("water-adjacent farmland moisture = %d, valid=%v; want 7", moisture, ok)
	}
	if got, harvested := engine.BreakBlockWithTool(player.ID, crop, inventory.ItemAir); !harvested || got != inventory.ItemWheat {
		t.Fatalf("mature crop primary drop = %d, want wheat", got)
	}
	if engine.GetBlock(crop.X, crop.Y, crop.Z) != 0 {
		t.Fatal("harvest left the crop block behind")
	}
	if len(engine.ItemDrops) != 2 {
		t.Fatalf("mature crop produced %d item-drop stacks, want wheat and seeds", len(engine.ItemDrops))
	}
}

func TestCocoaPodPlacementGrowthHarvestAndSupportLoss(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemCocoaBeans, Count: 3}
	logPos := world.BlockPos{X: 8, Y: 64, Z: 8}
	log, ok := inventory.ExtendedBlockByName("minecraft:jungle_log")
	if !ok {
		t.Fatal("jungle log is absent from the block catalog")
	}
	engine.SetBlock(logPos.X, logPos.Y, logPos.Z, log.RuntimeID)
	podPos, placed := engine.UseCocoaBeansOnLog(player.ID, logPos, world.BlockPos{Z: -1})
	if !placed || podPos != (world.BlockPos{X: 8, Y: 64, Z: 7}) {
		t.Fatalf("cocoa pod placement = %+v, placed=%v", podPos, placed)
	}
	if player.Inventory.Slots[0].Count != 2 {
		t.Fatalf("cocoa beans after placement = %d, want 2", player.Inventory.Slots[0].Count)
	}
	state := engine.GetBlock(podPos.X, podPos.Y, podPos.Z)
	if facing, age, valid := inventory.CocoaPodStateProperties(state); !valid || facing != 0 || age != 0 {
		t.Fatalf("placed cocoa state = facing %d age %d valid=%v", facing, age, valid)
	}
	encoded := engine.World[chunkPos].ToNBT()
	restoredChunk, err := world.ChunkFromNBT(encoded)
	if err != nil {
		t.Fatalf("serialize cocoa pod chunk: %v", err)
	}
	if got := restoredChunk.GetBlock(podPos.X, podPos.Y, podPos.Z); got != state {
		t.Fatalf("saved cocoa state = %d, want facing/age state %d", got, state)
	}
	if _, placed := engine.UseCocoaBeansOnLog(player.ID, logPos, world.BlockPos{Y: 1}); placed {
		t.Fatal("placed cocoa pod on a vertical face")
	}
	engine.mu.Lock()
	for i := 0; i < 500; i++ {
		engine.randomTickCocoaPodLocked(podPos, engine.getBlockLocked(podPos.X, podPos.Y, podPos.Z))
		_, age, valid := inventory.CocoaPodStateProperties(engine.getBlockLocked(podPos.X, podPos.Y, podPos.Z))
		if valid && age == 2 {
			break
		}
	}
	_, age, valid := inventory.CocoaPodStateProperties(engine.getBlockLocked(podPos.X, podPos.Y, podPos.Z))
	engine.mu.Unlock()
	if !valid || age != 2 {
		t.Fatalf("cocoa pod age after random ticks = %d (valid=%v), want mature age 2", age, valid)
	}
	if item, harvested := engine.BreakBlockWithTool(player.ID, podPos, inventory.ItemAir); !harvested || item != inventory.ItemCocoaBeans {
		t.Fatalf("mature cocoa harvest = item %d, harvested=%v", item, harvested)
	}
	if engine.GetBlock(podPos.X, podPos.Y, podPos.Z) != 0 {
		t.Fatal("harvest left cocoa block in world")
	}
	count := 0
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemCocoaBeans {
			count += drop.Count
		}
	}
	if count != 3 {
		t.Fatalf("mature cocoa drop count = %d, want 3", count)
	}

	engine.SetBlock(podPos.X, podPos.Y, podPos.Z, inventory.CocoaPodBlockState(0, 1))
	if _, harvested := engine.BreakBlockWithTool(player.ID, logPos, inventory.ItemAir); !harvested {
		t.Fatal("jungle log was not breakable")
	}
	if engine.GetBlock(podPos.X, podPos.Y, podPos.Z) != 0 {
		t.Fatal("cocoa pod remained attached after its support was removed")
	}
	foundImmatureDrop := false
	for _, drop := range engine.ItemDrops {
		if drop.ItemID == inventory.ItemCocoaBeans && drop.Count == 1 {
			foundImmatureDrop = true
		}
	}
	if !foundImmatureDrop {
		t.Fatal("support removal did not drop one bean from the immature pod")
	}
}

func TestBoneMealAdvancesCocoaAndDoesNotConsumeOnFailure(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 2}
	log, _ := inventory.ExtendedBlockByName("minecraft:jungle_log")
	engine.SetBlock(8, 64, 8, log.RuntimeID)
	pos := world.BlockPos{X: 8, Y: 64, Z: 7}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.CocoaPodBlockState(0, 0))
	state, ok := engine.UseBoneMealOnCocoaPod(player.ID, pos)
	if !ok {
		t.Fatal("bone meal did not advance supported cocoa pod")
	}
	if _, age, valid := inventory.CocoaPodStateProperties(state); !valid || age != 1 {
		t.Fatalf("bone-mealed cocoa state age = %d, valid=%v; want age 1", age, valid)
	}
	if player.Inventory.Slots[0].Count != 1 {
		t.Fatalf("bone meal count after growth = %d, want 1", player.Inventory.Slots[0].Count)
	}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.CocoaPodBlockState(0, 2))
	if _, ok := engine.UseBoneMealOnCocoaPod(player.ID, pos); ok {
		t.Fatal("bone meal grew an already mature cocoa pod")
	}
	if player.Inventory.Slots[0].Count != 1 {
		t.Fatalf("failed mature growth consumed bone meal; count=%d", player.Inventory.Slots[0].Count)
	}
	engine.SetBlock(8, 64, 8, inventory.ItemDirt)
	if _, ok := engine.UseBoneMealOnCocoaPod(player.ID, pos); ok {
		t.Fatal("bone meal grew unsupported cocoa pod")
	}
	if player.Inventory.Slots[0].Count != 1 {
		t.Fatalf("failed unsupported growth consumed bone meal; count=%d", player.Inventory.Slots[0].Count)
	}
}

func TestCarrotPotatoAndBeetrootCropLoop(t *testing.T) {
	for _, kind := range []inventory.CropKind{inventory.CropCarrot, inventory.CropPotato, inventory.CropBeetroot} {
		t.Run(map[inventory.CropKind]string{inventory.CropCarrot: "carrot", inventory.CropPotato: "potato", inventory.CropBeetroot: "beetroot"}[kind], func(t *testing.T) {
			engine := NewEngine()
			chunkPos := world.ChunkPos{}
			engine.World[chunkPos] = world.NewChunk(chunkPos)
			player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
			plantingItem := inventory.CropPlantingItem(kind)
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: plantingItem, Count: 2}
			soil := world.BlockPos{X: 8, Y: 63, Z: 8}
			engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7))
			if !engine.PlantCrop(player.ID, soil, kind) {
				t.Fatal("crop did not plant on hydrated farmland")
			}
			if got := player.Inventory.Slots[0].Count; got != 1 {
				t.Fatalf("planting item count = %d, want 1", got)
			}
			crop := world.BlockPos{X: soil.X, Y: soil.Y + 1, Z: soil.Z}
			engine.SetBlock(crop.X, crop.Y, crop.Z, inventory.CropBlockState(kind, inventory.CropMaxAge(kind)))
			wantProduct := inventory.CropProduceItem(kind)
			if got, ok := engine.BreakBlockWithTool(player.ID, crop, inventory.ItemAir); !ok || got != wantProduct {
				t.Fatalf("mature crop primary drop = %d (harvested=%v), want %d", got, ok, wantProduct)
			}
			foundProduct := false
			for _, drop := range engine.ItemDrops {
				if drop.ItemID == wantProduct && drop.Count > 0 {
					foundProduct = true
				}
			}
			if !foundProduct {
				t.Fatalf("mature crop did not drop produce item %d", wantProduct)
			}
		})
	}
}

func TestFortuneCropHarvestsIncreaseOnlyAffectedDrops(t *testing.T) {
	for _, test := range []struct {
		name    string
		kind    inventory.CropKind
		fortune int32
		want    map[int32]int
	}{
		{name: "wheat no fortune", kind: inventory.CropWheat, want: map[int32]int{inventory.ItemWheat: 1, inventory.ItemWheatSeeds: 4}},
		{name: "wheat fortune III", kind: inventory.CropWheat, fortune: 3, want: map[int32]int{inventory.ItemWheat: 1, inventory.ItemWheatSeeds: 7}},
		{name: "carrot no fortune", kind: inventory.CropCarrot, want: map[int32]int{inventory.ItemCarrot: 5}},
		{name: "carrot fortune III", kind: inventory.CropCarrot, fortune: 3, want: map[int32]int{inventory.ItemCarrot: 8}},
		{name: "potato no fortune", kind: inventory.CropPotato, want: map[int32]int{inventory.ItemPotato: 5}},
		{name: "potato fortune III", kind: inventory.CropPotato, fortune: 3, want: map[int32]int{inventory.ItemPotato: 8}},
		{name: "beetroot no fortune", kind: inventory.CropBeetroot, want: map[int32]int{inventory.ItemBeetroot: 1, inventory.ItemBeetrootSeeds: 4}},
		{name: "beetroot fortune III", kind: inventory.CropBeetroot, fortune: 3, want: map[int32]int{inventory.ItemBeetroot: 1, inventory.ItemBeetrootSeeds: 7}},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			chunk := world.NewChunk(world.ChunkPos{})
			pos := world.BlockPos{X: 8, Y: 64, Z: 8}
			chunk.SetBlock(pos.X, pos.Y, pos.Z, inventory.CropBlockState(test.kind, inventory.CropMaxAge(test.kind)))
			engine.LoadChunk(world.ChunkPos{}, chunk)
			player := engine.AddPlayer("fortune-farmer", [16]byte{8}, Vec3{X: 8.5, Y: 65, Z: 10.5})
			tool := enchantedPickaxe(test.fortune, false)
			player.Inventory.Slots[player.Inventory.SelectedHotbar] = tool
			engine.mu.Lock()
			engine.randomTickState = seedForCropSuccesses(3 + int(test.fortune))
			engine.mu.Unlock()
			if _, broken := engine.BreakBlockWithToolStack(player.ID, pos, tool); !broken {
				t.Fatal("mature crop was not harvested")
			}
			got := make(map[int32]int)
			for _, drop := range engine.GetItemDrops() {
				got[drop.ItemID] += drop.Count
			}
			for itemID, wantCount := range test.want {
				if got[itemID] != wantCount {
					t.Errorf("drop item %d count=%d, want %d (all tested binomial rolls succeed)", itemID, got[itemID], wantCount)
				}
			}
		})
	}
}

func TestFortuneIncreasesPumpkinAndMelonStemSeedAttempts(t *testing.T) {
	for _, test := range []struct {
		name    string
		kind    inventory.CropKind
		age     int
		fortune int
		allPass bool
		want    int
	}{
		{name: "young pumpkin stem can drop none", kind: inventory.CropPumpkinStem, age: 0, fortune: 3, allPass: false, want: 0},
		{name: "mature pumpkin stem base three attempts", kind: inventory.CropPumpkinStem, age: 7, allPass: true, want: 3},
		{name: "mature pumpkin stem fortune III six attempts", kind: inventory.CropPumpkinStem, age: 7, fortune: 3, allPass: true, want: 6},
		{name: "young melon stem can drop none", kind: inventory.CropMelonStem, age: 0, fortune: 3, allPass: false, want: 0},
		{name: "mature melon stem fortune III six attempts", kind: inventory.CropMelonStem, age: 7, fortune: 3, allPass: true, want: 6},
	} {
		t.Run(test.name, func(t *testing.T) {
			engine := NewEngine()
			attempts := 3 + test.fortune
			seed := seedForStemSeedAttempts(attempts, test.age+1, test.allPass)
			engine.mu.Lock()
			engine.randomTickState = seed
			engine.mu.Unlock()
			drops := engine.rollCropDrops(test.kind, test.age, test.fortune)
			got := 0
			if len(drops) == 1 {
				got = drops[0].Count
			} else if len(drops) != 0 {
				t.Fatalf("stem drops=%+v, want at most one seed stack", drops)
			}
			if got != test.want {
				t.Fatalf("stem seeds=%d, want %d", got, test.want)
			}
		})
	}
}

func seedForCropSuccesses(attempts int) uint64 {
	for seed := uint64(1); seed < 1_000_000; seed++ {
		x := seed
		successes := true
		for i := 0; i < attempts; i++ {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			if x%7 >= 4 {
				successes = false
				break
			}
		}
		if successes {
			return seed
		}
	}
	panic("could not find deterministic crop RNG seed")
}

func seedForStemSeedAttempts(attempts, chanceNumerator int, allPass bool) uint64 {
	for seed := uint64(1); seed < 1_000_000; seed++ {
		x := seed
		matches := true
		for i := 0; i < attempts; i++ {
			x ^= x << 13
			x ^= x >> 7
			x ^= x << 17
			pass := x%15 < uint64(chanceNumerator)
			if pass != allPass {
				matches = false
				break
			}
		}
		if matches {
			return seed
		}
	}
	panic("could not find deterministic stem drop seed")
}

func TestPumpkinAndMelonSeedsGrowStemsAndFruit(t *testing.T) {
	for _, kind := range []inventory.CropKind{inventory.CropPumpkinStem, inventory.CropMelonStem} {
		t.Run(map[inventory.CropKind]string{inventory.CropPumpkinStem: "pumpkin", inventory.CropMelonStem: "melon"}[kind], func(t *testing.T) {
			engine := NewEngine()
			chunkPos := world.ChunkPos{}
			engine.World[chunkPos] = world.NewChunk(chunkPos)
			player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
			seed := inventory.CropPlantingItem(kind)
			player.Inventory.Slots[0] = inventory.ItemStack{ItemID: seed, Count: 1}
			soil := world.BlockPos{X: 8, Y: 63, Z: 8}
			stem := world.BlockPos{X: 8, Y: 64, Z: 8}
			engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7))
			engine.SetBlock(9, 63, 8, inventory.ItemGrass)
			if !engine.PlantCrop(player.ID, soil, kind) {
				t.Fatal("seed did not plant on farmland")
			}
			if player.Inventory.Slots[0].Count != 0 {
				t.Fatal("planting did not consume the selected seed")
			}
			engine.mu.Lock()
			for i := 0; i < 5000; i++ {
				engine.randomTickCropLocked(stem, engine.getBlockLocked(stem.X, stem.Y, stem.Z))
				if _, age, ok := inventory.CropStateProperties(engine.getBlockLocked(stem.X, stem.Y, stem.Z)); ok && age == inventory.CropMaxAge(kind) {
					break
				}
			}
			_, age, ok := inventory.CropStateProperties(engine.getBlockLocked(stem.X, stem.Y, stem.Z))
			engine.mu.Unlock()
			if !ok || age != inventory.CropMaxAge(kind) {
				t.Fatalf("stem age = %d (valid=%v), want mature stage %d", age, ok, inventory.CropMaxAge(kind))
			}

			engine.mu.Lock()
			for i := 0; i < 100; i++ {
				if engine.tryGrowStemFruitLocked(stem, kind) {
					break
				}
			}
			fruitID := inventory.CropProduceItem(kind)
			grown := engine.getBlockLocked(9, 64, 8) == fruitID
			engine.mu.Unlock()
			if !grown {
				t.Fatalf("mature stem did not grow adjacent fruit block %d", fruitID)
			}
			// Mature pumpkin and melon stems make three independent 8/15 seed
			// drop attempts. Pin those rolls so this test checks the successful
			// harvest path instead of intermittently expecting a seed on a miss.
			engine.mu.Lock()
			engine.randomTickState = seedForStemSeedAttempts(3, 8, true)
			engine.mu.Unlock()
			if got, harvested := engine.BreakBlockWithTool(player.ID, stem, inventory.ItemAir); !harvested || got != seed {
				t.Fatalf("breaking the stem returned item %d (harvested=%v), want its seed %d", got, harvested, seed)
			}
		})
	}
}

func TestTorchflowerSeedsGrowIntoHarvestableFlowers(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("gardener", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemTorchflowerSeeds, Count: 1}
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	crop := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7))
	if !engine.PlantCrop(player.ID, soil, inventory.CropTorchflower) {
		t.Fatal("torchflower seeds did not plant on farmland")
	}
	if player.Inventory.Slots[0].Count != 0 {
		t.Fatal("planting did not consume the torchflower seed")
	}
	engine.mu.Lock()
	for i := 0; i < 500; i++ {
		state := engine.getBlockLocked(crop.X, crop.Y, crop.Z)
		if state == inventory.ItemTorchflower {
			break
		}
		engine.randomTickCropLocked(crop, state)
	}
	flower := engine.getBlockLocked(crop.X, crop.Y, crop.Z)
	engine.mu.Unlock()
	if flower != inventory.ItemTorchflower {
		t.Fatalf("torchflower crop matured into block %d, want torchflower %d", flower, inventory.ItemTorchflower)
	}
	if got, harvested := engine.BreakBlockWithTool(player.ID, crop, inventory.ItemAir); !harvested || got != inventory.ItemTorchflower {
		t.Fatalf("mature torchflower harvest returned %d (harvested=%v)", got, harvested)
	}
}

func TestPlantWheatRejectsInvalidSoilAndDoesNotConsumeSeed(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemWheatSeeds, Count: 1}
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	engine.SetBlock(8, 63, 8, inventory.ItemDirt)
	if engine.PlantWheat(player.ID, soil) {
		t.Fatal("planted wheat directly on dirt")
	}
	if stack := player.Inventory.Slots[0]; stack.ItemID != inventory.ItemWheatSeeds || stack.Count != 1 {
		t.Fatalf("failed planting consumed seed: %+v", stack)
	}
}

func TestCropIsHarvestedWhenItsFarmlandSupportBreaks(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	crop := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7))
	engine.SetBlock(crop.X, crop.Y, crop.Z, inventory.WheatCropBlockState(7))
	if got := engine.BreakBlock(player.ID, soil); got != inventory.ItemDirt {
		t.Fatalf("farmland break returned item %d, want dirt", got)
	}
	if got := engine.GetBlock(crop.X, crop.Y, crop.Z); got != 0 {
		t.Fatalf("unsupported crop remained at %d", got)
	}
	counts := make(map[int32]int)
	for _, stack := range player.Inventory.Slots {
		if !stack.IsEmpty() {
			counts[stack.ItemID] += stack.Count
		}
	}
	if counts[inventory.ItemWheat] < 1 || counts[inventory.ItemWheatSeeds] < 1 {
		t.Fatalf("support loss did not harvest mature wheat: inventory counts=%v", counts)
	}
}

func TestFarmlandReturnsToDirtWhenItsSupportBreaks(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	support := world.BlockPos{X: 8, Y: 62, Z: 8}
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	crop := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(support.X, support.Y, support.Z, inventory.ItemDirt)
	engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7))
	engine.SetBlock(crop.X, crop.Y, crop.Z, inventory.WheatCropBlockState(7))
	if got := engine.BreakBlock(player.ID, support); got != inventory.ItemDirt {
		t.Fatalf("support break returned item %d, want dirt", got)
	}
	if got := engine.GetBlock(soil.X, soil.Y, soil.Z); got != inventory.ItemDirt {
		t.Fatalf("unsupported farmland state = %d, want dirt", got)
	}
	if got := engine.GetBlock(crop.X, crop.Y, crop.Z); got != 0 {
		t.Fatalf("crop remained after farmland reverted: state=%d", got)
	}
	counts := make(map[int32]int)
	for _, stack := range player.Inventory.Slots {
		if !stack.IsEmpty() {
			counts[stack.ItemID] += stack.Count
		}
	}
	if counts[inventory.ItemWheat] < 1 || counts[inventory.ItemWheatSeeds] < 1 {
		t.Fatalf("crop support failure did not drop mature produce and seeds: %v", counts)
	}
}

func TestBoneMealAdvancesCropAndOnlyConsumesOnSuccess(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 2}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.FarmlandBlockState(7))
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.CropBlockState(inventory.CropBeetroot, 0))
	state, ok := engine.UseBoneMealOnCrop(player.ID, pos)
	if !ok {
		t.Fatal("bone meal did not advance a growing crop")
	}
	kind, age, valid := inventory.CropStateProperties(state)
	if !valid || kind != inventory.CropBeetroot || age < 2 || age > inventory.CropMaxAge(kind) {
		t.Fatalf("bone meal produced invalid crop state %d (kind=%d age=%d valid=%v)", state, kind, age, valid)
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("bone meal remaining = %d, want 1", got)
	}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.CropBlockState(inventory.CropBeetroot, inventory.CropMaxAge(inventory.CropBeetroot)))
	if _, ok := engine.UseBoneMealOnCrop(player.ID, pos); ok {
		t.Fatal("bone meal advanced a mature crop")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("failed mature-crop use consumed bone meal; remaining=%d", got)
	}
}

func TestCropHarvestPreservesDropsWhenInventoryIsFull(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	for i := range player.Inventory.Slots {
		player.Inventory.Slots[i] = inventory.ItemStack{ItemID: inventory.ItemStone, Count: 64}
	}
	soil := world.BlockPos{X: 8, Y: 63, Z: 8}
	crop := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(soil.X, soil.Y, soil.Z, inventory.FarmlandBlockState(7))
	engine.SetBlock(crop.X, crop.Y, crop.Z, inventory.WheatCropBlockState(7))
	if got := engine.BreakBlock(player.ID, crop); got != inventory.ItemWheat {
		t.Fatalf("crop harvest returned item %d, want wheat", got)
	}
	counts := make(map[int32]int)
	for _, drop := range engine.ItemDrops {
		counts[drop.ItemID] += drop.Count
	}
	if counts[inventory.ItemWheat] == 0 || counts[inventory.ItemWheatSeeds] == 0 {
		t.Fatalf("full inventory lost crop overflow drops: %v", counts)
	}
}

func TestBoneMealRejectsCropWithoutFarmlandSupport(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	player := engine.AddPlayer("farmer", [16]byte{}, Vec3{X: 8, Y: 64, Z: 8})
	player.Inventory.Slots[0] = inventory.ItemStack{ItemID: inventory.ItemBoneMeal, Count: 1}
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y, pos.Z, inventory.CropBlockState(inventory.CropWheat, 0))
	if _, ok := engine.UseBoneMealOnCrop(player.ID, pos); ok {
		t.Fatal("bone meal advanced an unsupported crop")
	}
	if got := player.Inventory.Slots[0].Count; got != 1 {
		t.Fatalf("failed bone-meal use consumed item; count=%d", got)
	}
}

func TestCropGrowthSpeedUsesHydratedNeighboringFarmlandAndRowPenalty(t *testing.T) {
	engine := NewEngine()
	chunkPos := world.ChunkPos{}
	engine.World[chunkPos] = world.NewChunk(chunkPos)
	pos := world.BlockPos{X: 8, Y: 64, Z: 8}
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.FarmlandBlockState(0))
	engine.mu.Lock()
	drySpeed := engine.cropGrowthSpeedLocked(pos, inventory.CropWheat)
	engine.mu.Unlock()
	if drySpeed != 2 {
		t.Fatalf("dry center farmland growth speed = %.2f, want 2", drySpeed)
	}
	engine.SetBlock(pos.X, pos.Y-1, pos.Z, inventory.FarmlandBlockState(7))
	engine.mu.Lock()
	centerHydratedSpeed := engine.cropGrowthSpeedLocked(pos, inventory.CropWheat)
	engine.mu.Unlock()
	if centerHydratedSpeed != 4 {
		t.Fatalf("hydrated center farmland growth speed = %.2f, want 4", centerHydratedSpeed)
	}
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			engine.SetBlock(pos.X+dx, pos.Y-1, pos.Z+dz, inventory.FarmlandBlockState(7))
		}
	}
	engine.mu.Lock()
	fullPlotSpeed := engine.cropGrowthSpeedLocked(pos, inventory.CropWheat)
	engine.mu.Unlock()
	if fullPlotSpeed != 10 {
		t.Fatalf("fully hydrated 3x3 farmland growth speed = %.2f, want 10", fullPlotSpeed)
	}
	engine.SetBlock(pos.X+1, pos.Y, pos.Z, inventory.CropBlockState(inventory.CropWheat, 1))
	engine.mu.Lock()
	rowSpeed := engine.cropGrowthSpeedLocked(pos, inventory.CropWheat)
	engine.mu.Unlock()
	if rowSpeed != fullPlotSpeed/2 {
		t.Fatalf("same-crop row growth speed = %.2f, want half of %.2f", rowSpeed, fullPlotSpeed)
	}
}
