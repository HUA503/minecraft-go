package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// TillFarmland turns grass or dirt into farmland when the player uses a hoe.
// Water in the nearby 9x9 area determines the initial moisture state.
func (e *Engine) TillFarmland(playerID int32, pos world.BlockPos) bool {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 || e.World[pos.ToChunkPos()] == nil {
		return false
	}
	selected := player.Inventory.GetSelectedItem()
	if props, ok := inventory.GetToolProperties(selected.ItemID); !ok || props.Type != inventory.ToolHoe {
		return false
	}
	soil := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	if soil != inventory.ItemGrass && soil != inventory.ItemDirt {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.FarmlandBlockState(e.farmlandMoistureLocked(pos)))
	if player.GameMode != 1 {
		slot := player.Inventory.SelectedHotbar
		if slot >= 0 && slot < len(player.Inventory.Slots) {
			inventory.ApplyToolWear(&player.Inventory.Slots[slot])
		}
	}
	return e.getBlockLocked(pos.X, pos.Y, pos.Z) != soil
}

// PlantWheat plants one seed on loaded farmland and consumes it outside
// Creative mode. The soil position is the block the player targeted.
func (e *Engine) PlantWheat(playerID int32, soilPos world.BlockPos) bool {
	return e.PlantCrop(playerID, soilPos, inventory.CropWheat)
}

// PlantCrop consumes the selected crop item only after placement on the
// correct soil succeeds.
func (e *Engine) PlantCrop(playerID int32, soilPos world.BlockPos, kind inventory.CropKind) bool {
	plantPos := world.BlockPos{X: soilPos.X, Y: soilPos.Y + 1, Z: soilPos.Z}
	if !world.ValidBlockCoordinates(soilPos.X, soilPos.Y, soilPos.Z) || !world.ValidBlockCoordinates(plantPos.X, plantPos.Y, plantPos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || (kind != inventory.CropNetherWart && e.CurrentDimension != 0) ||
		e.World[soilPos.ToChunkPos()] == nil || e.World[plantPos.ToChunkPos()] == nil ||
		!cropSupportedBySoil(kind, e.getBlockLocked(soilPos.X, soilPos.Y, soilPos.Z)) ||
		!inventory.IsReplaceableBlock(e.getBlockLocked(plantPos.X, plantPos.Y, plantPos.Z)) {
		return false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return false
	}
	selected := &player.Inventory.Slots[slotIndex]
	if selected.ItemID != inventory.CropPlantingItem(kind) || selected.Count < 1 {
		return false
	}
	state := inventory.CropBlockState(kind, 0)
	e.setBlockLocked(plantPos.X, plantPos.Y, plantPos.Z, state)
	if player.GameMode != 1 {
		selected.Count--
		if selected.Count == 0 {
			*selected = inventory.ItemStack{}
		}
	}
	return e.getBlockLocked(plantPos.X, plantPos.Y, plantPos.Z) == state
}

// UseBoneMealOnCrop advances a supported crop by two to five growth stages.
// Bone meal is consumed only when the crop can grow, except in Creative mode.
func (e *Engine) UseBoneMealOnCrop(playerID int32, pos world.BlockPos) (int32, bool) {
	if !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil || e.CurrentDimension != 0 || e.World[pos.ToChunkPos()] == nil {
		return 0, false
	}
	kind, age, ok := inventory.CropStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	if !ok || age >= inventory.CropMaxAge(kind) {
		return 0, false
	}
	if kind == inventory.CropNetherWart || !cropSupportedBySoil(kind, e.getBlockLocked(pos.X, pos.Y-1, pos.Z)) {
		return 0, false
	}
	slotIndex := player.Inventory.SelectedHotbar
	if slotIndex < 0 || slotIndex >= len(player.Inventory.Slots) {
		return 0, false
	}
	selected := &player.Inventory.Slots[slotIndex]
	if selected.ItemID != inventory.ItemBoneMeal || selected.Count < 1 {
		return 0, false
	}
	newAge := age + 2 + int(e.nextRandomTickValueLocked()%4)
	if newAge > inventory.CropMaxAge(kind) {
		newAge = inventory.CropMaxAge(kind)
	}
	state := e.setCropAgeLocked(pos, kind, newAge)
	if player.GameMode != 1 {
		selected.Count--
		if selected.Count == 0 {
			*selected = inventory.ItemStack{}
		}
	}
	return state, true
}

func (e *Engine) farmlandMoistureLocked(pos world.BlockPos) int {
	for dy := int32(0); dy <= 1; dy++ {
		for dx := int32(-4); dx <= 4; dx++ {
			for dz := int32(-4); dz <= 4; dz++ {
				block := e.getBlockLocked(pos.X+dx, pos.Y+dy, pos.Z+dz)
				if inventory.IsWaterBlock(block) {
					return 7
				}
			}
		}
	}
	return 0
}

func (e *Engine) randomTickFarmlandLocked(pos world.BlockPos, state int32) {
	moisture, ok := inventory.FarmlandMoisture(state)
	if !ok {
		return
	}
	next := moisture
	if hydration := e.farmlandMoistureLocked(pos); hydration > 0 {
		next = 7
	} else if next > 0 {
		next--
	}
	if next != moisture {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.FarmlandBlockState(next))
	}
}

func (e *Engine) randomTickCropLocked(pos world.BlockPos, state int32) {
	kind, age, ok := inventory.CropStateProperties(state)
	if !ok {
		return
	}
	soil := e.getBlockLocked(pos.X, pos.Y-1, pos.Z)
	if !cropSupportedBySoil(kind, soil) {
		return
	}
	if kind == inventory.CropNetherWart {
		if age < inventory.CropMaxAge(kind) && e.nextRandomTickValueLocked()%10 == 0 {
			e.setCropAgeLocked(pos, kind, age+1)
		}
		return
	}
	if age >= inventory.CropMaxAge(kind) {
		if kind == inventory.CropPumpkinStem || kind == inventory.CropMelonStem {
			e.tryGrowStemFruitLocked(pos, kind)
		} else if kind == inventory.CropPitcher {
			e.setCropAgeLocked(pos, kind, age)
		}
		return
	}
	speed := e.cropGrowthSpeedLocked(pos, kind)
	bound := uint64(25/speed) + 1
	if e.nextRandomTickValueLocked()%bound == 0 {
		age++
		e.setCropAgeLocked(pos, kind, age)
		if (kind == inventory.CropPumpkinStem || kind == inventory.CropMelonStem) && age == inventory.CropMaxAge(kind) {
			e.tryGrowStemFruitLocked(pos, kind)
		}
	}
}

func (e *Engine) setCropAgeLocked(pos world.BlockPos, kind inventory.CropKind, age int) int32 {
	if kind == inventory.CropTorchflower && age >= inventory.CropMaxAge(kind) {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemTorchflower)
		return inventory.ItemTorchflower
	}
	if kind == inventory.CropPitcher && age >= inventory.CropMaxAge(kind) {
		upper := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
		if world.ValidBlockCoordinates(upper.X, upper.Y, upper.Z) && e.World[upper.ToChunkPos()] != nil &&
			inventory.IsReplaceableBlock(e.getBlockLocked(upper.X, upper.Y, upper.Z)) {
			upperState, _ := inventory.TallFlowerBlockState(inventory.ItemPitcherPlant, true)
			e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemPitcherPlant)
			e.setBlockLocked(upper.X, upper.Y, upper.Z, upperState)
			return inventory.ItemPitcherPlant
		}
	}
	state := inventory.CropBlockState(kind, age)
	e.setBlockLocked(pos.X, pos.Y, pos.Z, state)
	return state
}

func (e *Engine) tryGrowStemFruitLocked(stemPos world.BlockPos, kind inventory.CropKind) bool {
	fruitID := inventory.CropProduceItem(kind)
	offsets := [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	if e.nextRandomTickValueLocked()%3 != 0 {
		return false
	}
	for _, offset := range offsets {
		if e.getBlockLocked(stemPos.X+offset[0], stemPos.Y, stemPos.Z+offset[1]) == fruitID {
			return false
		}
	}
	start := int(e.nextRandomTickValueLocked() % uint64(len(offsets)))
	for i := 0; i < len(offsets); i++ {
		offset := offsets[(start+i)%len(offsets)]
		fruitPos := world.BlockPos{X: stemPos.X + offset[0], Y: stemPos.Y, Z: stemPos.Z + offset[1]}
		soilPos := world.BlockPos{X: fruitPos.X, Y: fruitPos.Y - 1, Z: fruitPos.Z}
		if !world.ValidBlockCoordinates(fruitPos.X, fruitPos.Y, fruitPos.Z) ||
			e.World[fruitPos.ToChunkPos()] == nil || e.World[soilPos.ToChunkPos()] == nil ||
			!inventory.IsReplaceableBlock(e.getBlockLocked(fruitPos.X, fruitPos.Y, fruitPos.Z)) ||
			!canStemFruitGrowOn(e.getBlockLocked(soilPos.X, soilPos.Y, soilPos.Z)) {
			continue
		}
		e.setBlockLocked(fruitPos.X, fruitPos.Y, fruitPos.Z, fruitID)
		return e.getBlockLocked(fruitPos.X, fruitPos.Y, fruitPos.Z) == fruitID
	}
	return false
}

func canStemFruitGrowOn(blockID int32) bool {
	if blockID == inventory.ItemDirt || blockID == inventory.ItemGrass || inventory.IsFarmland(blockID) {
		return true
	}
	for _, name := range []string{"coarse_dirt", "podzol", "rooted_dirt", "moss_block", "mud"} {
		if definition, ok := inventory.ExtendedBlockByName("minecraft:" + name); ok && definition.RuntimeID == blockID {
			return true
		}
	}
	return false
}

func (e *Engine) cropGrowthSpeedLocked(cropPos world.BlockPos, kind inventory.CropKind) float64 {
	if kind == inventory.CropNetherWart {
		return 1
	}
	speed := 1.0
	for dx := int32(-1); dx <= 1; dx++ {
		for dz := int32(-1); dz <= 1; dz++ {
			soilPos := world.BlockPos{X: cropPos.X + dx, Y: cropPos.Y - 1, Z: cropPos.Z + dz}
			soil := e.getBlockLocked(soilPos.X, soilPos.Y, soilPos.Z)
			moisture, ok := inventory.FarmlandMoisture(soil)
			if !ok {
				continue
			}
			soilSpeed := 1.0
			if moisture > 0 {
				soilSpeed = 3.0
			}
			if dx != 0 || dz != 0 {
				soilSpeed /= 4.0
			}
			speed += soilSpeed
		}
	}
	for _, offset := range [][2]int32{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		neighbor := e.getBlockLocked(cropPos.X+offset[0], cropPos.Y, cropPos.Z+offset[1])
		neighborKind, _, isCrop := inventory.CropStateProperties(neighbor)
		if isCrop && neighborKind == kind {
			return speed / 2
		}
	}
	return speed
}

func (e *Engine) breakCropBlock(playerID int32, pos world.BlockPos, state int32, collect bool) (int32, bool) {
	return e.breakCropBlockWithTool(playerID, pos, state, collect, inventory.ItemStack{})
}

func (e *Engine) breakCropBlockWithTool(playerID int32, pos world.BlockPos, state int32, collect bool, tool inventory.ItemStack) (int32, bool) {
	kind, age, ok := inventory.CropStateProperties(state)
	if !ok || !e.SetBlockChecked(pos.X, pos.Y, pos.Z, 0) {
		return 0, false
	}
	drops := e.rollCropDrops(kind, age, itemEnchantmentLevel(tool, "minecraft:fortune"))
	if collect {
		e.mu.Lock()
		if player := e.Players[playerID]; player != nil && player.Inventory != nil {
			for _, drop := range drops {
				if remaining := player.Inventory.AddItemStack(drop); remaining > 0 {
					e.spawnItemDropLocked(drop.ItemID, remaining, Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}, Vec3{Y: .18}, .2)
				}
			}
		}
		e.mu.Unlock()
	} else {
		center := Vec3{X: float64(pos.X) + .5, Y: float64(pos.Y) + .5, Z: float64(pos.Z) + .5}
		for _, drop := range drops {
			e.SpawnItemDropWithDelay(drop.ItemID, drop.Count, center, Vec3{Y: .18}, .2)
		}
	}
	if len(drops) == 0 {
		return 0, true
	}
	return drops[0].ItemID, true
}

func (e *Engine) removeUnsupportedCropAbove(playerID int32, supportPos world.BlockPos, collect bool) {
	cropPos := world.BlockPos{X: supportPos.X, Y: supportPos.Y + 1, Z: supportPos.Z}
	if !world.ValidBlockCoordinates(cropPos.X, cropPos.Y, cropPos.Z) {
		return
	}
	kind, _, isCrop := inventory.CropStateProperties(e.GetBlock(cropPos.X, cropPos.Y, cropPos.Z))
	if !isCrop || cropSupportedBySoil(kind, e.GetBlock(supportPos.X, supportPos.Y, supportPos.Z)) {
		return
	}
	state := e.GetBlock(cropPos.X, cropPos.Y, cropPos.Z)
	_, _ = e.breakCropBlock(playerID, cropPos, state, collect)
}

func cropSupportedBySoil(kind inventory.CropKind, soil int32) bool {
	if kind == inventory.CropNetherWart {
		return soil == inventory.ItemSoulSand
	}
	return inventory.IsFarmland(soil)
}

func (e *Engine) removeUnsupportedFarmlandAbove(playerID int32, supportPos world.BlockPos, collect bool) {
	farmlandPos := world.BlockPos{X: supportPos.X, Y: supportPos.Y + 1, Z: supportPos.Z}
	if !world.ValidBlockCoordinates(farmlandPos.X, farmlandPos.Y, farmlandPos.Z) ||
		!inventory.IsFarmland(e.GetBlock(farmlandPos.X, farmlandPos.Y, farmlandPos.Z)) ||
		IsSolidBlock(e.GetBlock(supportPos.X, supportPos.Y, supportPos.Z)) {
		return
	}
	if e.SetBlockChecked(farmlandPos.X, farmlandPos.Y, farmlandPos.Z, inventory.ItemDirt) {
		e.removeUnsupportedCropAbove(playerID, farmlandPos, collect)
	}
}

func (e *Engine) rollCropDrops(kind inventory.CropKind, age, fortuneLevel int) []inventory.ItemStack {
	e.mu.Lock()
	defer e.mu.Unlock()
	fortuneLevel = min(max(fortuneLevel, 0), 3)
	product := inventory.CropProduceItem(kind)
	plantingItem := inventory.CropPlantingItem(kind)
	if kind == inventory.CropPumpkinStem || kind == inventory.CropMelonStem {
		seedCount := e.rollStemSeedCountLocked(age, fortuneLevel)
		if seedCount == 0 {
			return nil
		}
		return []inventory.ItemStack{{ItemID: plantingItem, Count: seedCount}}
	}
	if kind == inventory.CropTorchflower {
		return []inventory.ItemStack{{ItemID: plantingItem, Count: 1}}
	}
	if kind == inventory.CropNetherWart {
		if age < inventory.CropMaxAge(kind) {
			return []inventory.ItemStack{{ItemID: plantingItem, Count: 1}}
		}
		maxDrops := min(4+fortuneLevel, 7)
		return []inventory.ItemStack{{ItemID: product, Count: 2 + int(e.nextRandomTickValueLocked()%uint64(maxDrops-1))}}
	}
	if age < inventory.CropMaxAge(kind) {
		if kind == inventory.CropCarrot || kind == inventory.CropPotato {
			return []inventory.ItemStack{{ItemID: product, Count: 1}}
		}
		return []inventory.ItemStack{{ItemID: plantingItem, Count: 1}}
	}
	switch kind {
	case inventory.CropWheat:
		return []inventory.ItemStack{
			{ItemID: product, Count: 1},
			{ItemID: plantingItem, Count: 1 + e.rollCropBinomialLocked(3+fortuneLevel)},
		}
	case inventory.CropCarrot:
		return []inventory.ItemStack{{ItemID: product, Count: 2 + e.rollCropBinomialLocked(3+fortuneLevel)}}
	case inventory.CropPotato:
		drops := []inventory.ItemStack{{ItemID: product, Count: 2 + e.rollCropBinomialLocked(3+fortuneLevel)}}
		if e.nextRandomTickValueLocked()%50 == 0 {
			drops = append(drops, inventory.ItemStack{ItemID: inventory.ItemPoisonousPotato, Count: 1})
		}
		return drops
	case inventory.CropBeetroot:
		return []inventory.ItemStack{
			{ItemID: product, Count: 1},
			{ItemID: plantingItem, Count: 1 + e.rollCropBinomialLocked(3+fortuneLevel)},
		}
	default:
		return nil
	}
}

func (e *Engine) rollStemSeedCountLocked(age, fortuneLevel int) int {
	if age < 0 {
		age = 0
	}
	if age > 7 {
		age = 7
	}
	attempts := 3 + min(max(fortuneLevel, 0), 3)
	chanceNumerator := age + 1 // One chance per seed attempt: (age + 1) / 15.
	seeds := 0
	for i := 0; i < attempts; i++ {
		if e.nextRandomTickValueLocked()%15 < uint64(chanceNumerator) {
			seeds++
		}
	}
	return seeds
}

func (e *Engine) rollCropBinomialLocked(attempts int) int {
	successes := 0
	for i := 0; i < attempts; i++ {
		if e.nextRandomTickValueLocked()%7 < 4 {
			successes++
		}
	}
	return successes
}
