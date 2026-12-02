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
