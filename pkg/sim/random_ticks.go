package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const (
	poplarLogID     int32 = 10010
	poplarSaplingID int32 = 10063
	magmaBlockID    int32 = 14207
	sulfurBlockID   int32 = 10004
)

// tickRandomBlocksLocked applies Minecraft-style random samples to loaded
// chunks within simulation distance. The caller owns Engine.mu.
func (e *Engine) tickRandomBlocksLocked() {
	if len(e.Players) == 0 || len(e.World) == 0 {
		return
	}

	active := make(map[world.ChunkPos]struct{}, len(e.World))
	for pos := range e.World {
		for _, player := range e.Players {
			if player == nil || !player.IsAlive {
				continue
			}
			centerX := int32(math.Floor(player.Position.X)) >> 4
			centerZ := int32(math.Floor(player.Position.Z)) >> 4
			if absInt32(pos.X-centerX) <= 8 && absInt32(pos.Z-centerZ) <= 8 {
				active[pos] = struct{}{}
				break
			}
		}
	}

	for pos := range active {
		for section := 0; section < world.NumSections; section++ {
			baseY := world.MinWorldY + int32(section*16)
			for sample := 0; sample < 3; sample++ {
				random := e.nextRandomTickValueLocked()
				x := pos.X*world.ChunkWidth + int32(random&15)
				y := baseY + int32((random>>4)&15)
				z := pos.Z*world.ChunkWidth + int32((random>>8)&15)
				blockID := e.getBlockLocked(x, y, z)
				if inventory.IsCopperChestBlock(blockID) {
					e.randomTickCopperChestLocked(world.BlockPos{X: x, Y: y, Z: z}, blockID)
					continue
				}
				if _, ok := inventory.ChorusFlowerAge(blockID); ok {
					e.randomTickChorusFlowerLocked(world.BlockPos{X: x, Y: y, Z: z}, blockID)
					continue
				}
				if inventory.IsSulfurSpike(blockID) {
					e.randomTickSulfurSpikeLocked(world.BlockPos{X: x, Y: y, Z: z}, blockID)
					continue
				}
				if inventory.IsIcicle(blockID) {
					e.randomTickIcicleLocked(world.BlockPos{X: x, Y: y, Z: z}, blockID)
					continue
				}
				if inventory.IsTurtleEggBlock(blockID) {
					e.randomTickTurtleEggLocked(world.BlockPos{X: x, Y: y, Z: z})
					continue
				}
				if inventory.IsCocoaPod(blockID) {
					e.randomTickCocoaPodLocked(world.BlockPos{X: x, Y: y, Z: z}, blockID)
					continue
				}
				if blockID == inventory.ItemBuddingAmethyst {
					e.randomTickBuddingAmethystLocked(world.BlockPos{X: x, Y: y, Z: z})
					continue
				}
				if inventory.IsVineBlock(blockID) {
					e.randomTickVineLocked(world.BlockPos{X: x, Y: y, Z: z})
					continue
				}
				if inventory.IsNetherVine(blockID) {
					e.randomTickNetherVineLocked(world.BlockPos{X: x, Y: y, Z: z})
					continue
				}
				if inventory.IsCaveVines(blockID) {
					e.randomTickCaveVinesLocked(world.BlockPos{X: x, Y: y, Z: z})
					continue
				}
				if inventory.IsBambooBlock(blockID) {
					e.randomTickBambooLocked(world.BlockPos{X: x, Y: y, Z: z})
					continue
				}
				if inventory.IsKelp(blockID) {
					e.randomTickKelpLocked(world.BlockPos{X: x, Y: y, Z: z})
					continue
				}
				if inventory.IsCrop(blockID) {
					e.randomTickCropLocked(world.BlockPos{X: x, Y: y, Z: z}, blockID)
					continue
				}
				if inventory.IsFarmland(blockID) {
					e.randomTickFarmlandLocked(world.BlockPos{X: x, Y: y, Z: z}, blockID)
					continue
				}
				if inventory.IsLiveCoralBlock(blockID) {
					e.tickCoralBlockLocked(x, y, z)
					continue
				}
				if e.CurrentDimension != 0 || blockID != poplarSaplingID || e.nextRandomTickValueLocked()%7 != 0 {
					continue
				}
				e.growPoplarSaplingLocked(x, y, z)
			}
		}
	}
}

// randomTickChorusFlowerLocked grows a mature-tipped chorus stalk one block
// upward. It intentionally omits the vanilla horizontal branch selection.
func (e *Engine) randomTickChorusFlowerLocked(pos world.BlockPos, state int32) bool {
	age, ok := inventory.ChorusFlowerAge(state)
	if !ok || age >= 5 || e.CurrentDimension != 2 || pos.Y+2 > world.MaxWorldY ||
		e.getBlockLocked(pos.X, pos.Y-1, pos.Z) != inventory.ItemChorusPlant ||
		e.getBlockLocked(pos.X, pos.Y+1, pos.Z) != inventory.ItemAir || e.nextRandomTickValueLocked()%150 != 0 {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.ItemChorusPlant)
	e.setBlockLocked(pos.X, pos.Y+1, pos.Z, inventory.ChorusFlowerBlockState(age+1))
	return true
}

// randomTickSulfurSpikeLocked grows a hanging spike rooted in sulfur. The
// caller owns Engine.mu. Java uses a 64/5625 chance per random tick and caps
// naturally grown spikes at three segments.
func (e *Engine) randomTickSulfurSpikeLocked(pos world.BlockPos, state int32) bool {
	down, _, _, ok := inventory.SulfurSpikeStateProperties(state)
	if !ok || !down || e.getBlockLocked(pos.X, pos.Y+1, pos.Z) != sulfurBlockID {
		return false
	}
	if e.nextRandomTickValueLocked()%5625 >= 64 {
		return false
	}

	length := 0
	bottomY := pos.Y
	for y := pos.Y; y >= world.MinWorldY; y-- {
		segmentDown, _, _, isSpike := inventory.SulfurSpikeStateProperties(e.getBlockLocked(pos.X, y, pos.Z))
		if !isSpike || !segmentDown {
			break
		}
		length++
		bottomY = y
	}
	newY := bottomY - 1
	if length == 0 || length >= 3 || newY < world.MinWorldY || e.World[(world.BlockPos{X: pos.X, Y: newY, Z: pos.Z}).ToChunkPos()] == nil || e.getBlockLocked(pos.X, newY, pos.Z) != 0 {
		return false
	}
	e.setBlockLocked(pos.X, newY, pos.Z, inventory.SulfurSpikeBlockState(true, inventory.DripstoneTip, false))
	e.updateSulfurSpikeColumnLocked(world.BlockPos{X: pos.X, Y: bottomY, Z: pos.Z}, true)
	return true
}

// randomTickIcicleLocked implements the growth and magma interaction used by
// Java icicles. The caller owns Engine.mu. Lighting-based melting and falling
// stalactite entities are not modeled by this simulator yet.
func (e *Engine) randomTickIcicleLocked(pos world.BlockPos, state int32) bool {
	down, _, _, ok := inventory.IcicleStateProperties(state)
	if !ok {
		return false
	}

	// A hanging column grows only from its uppermost segment, rooted in packed
	// ice. Java's random-tick growth roll is 0.011377778.
	if down && e.getBlockLocked(pos.X, pos.Y+1, pos.Z) == inventory.ItemPackedIce &&
		e.nextRandomTickValueLocked()%1_000_000 < 11_378 {
		length := 0
		bottomY := pos.Y
		for y := pos.Y; y >= world.MinWorldY && inventory.IsIcicle(e.getBlockLocked(pos.X, y, pos.Z)); y-- {
			segmentDown, _, _, _ := inventory.IcicleStateProperties(e.getBlockLocked(pos.X, y, pos.Z))
			if !segmentDown {
				break
			}
			length++
			bottomY = y
		}
		newY := bottomY - 1
		if length > 0 && length < 4 && newY >= world.MinWorldY && e.World[(world.BlockPos{X: pos.X, Y: newY, Z: pos.Z}).ToChunkPos()] != nil {
			newPos := world.BlockPos{X: pos.X, Y: newY, Z: pos.Z}
			if e.getBlockLocked(newPos.X, newPos.Y, newPos.Z) == 0 {
				e.setBlockLocked(newPos.X, newPos.Y, newPos.Z, inventory.IcicleBlockState(true, inventory.DripstoneTip, false))
				e.updateIcicleColumnLocked(pos.X, pos.Z, pos.Y, newY)
				return true
			}
		}
	}

	// A rooted icicle is exempt from melting checks. A downward tip directly
	// touching magma breaks; other melt cases need falling-entity support.
	_, thickness, attached, _ := inventory.IcicleStateProperties(state)
	if attached {
		return false
	}
	if down && thickness == inventory.DripstoneTip && e.getBlockLocked(pos.X, pos.Y-1, pos.Z) == magmaBlockID {
		e.setBlockLocked(pos.X, pos.Y, pos.Z, 0)
		return true
	}
	return false
}

// updateIcicleColumnLocked refreshes the shape properties after natural
// growth without entering the public, locking block APIs.
func (e *Engine) updateIcicleColumnLocked(x, z, topY, bottomY int32) {
	length := int(topY - bottomY + 1)
	for index := 0; index < length; index++ {
		thickness := inventory.DripstoneTip
		attached := index == 0
		if length > 1 {
			switch {
			case index == 0:
				thickness = inventory.DripstoneBase
			case index == length-1:
				thickness = inventory.DripstoneTip
			case index == 1:
				thickness = inventory.DripstoneFrustum
			default:
				thickness = inventory.DripstoneMiddle
			}
		}
		e.setBlockLocked(x, topY-int32(index), z, inventory.IcicleBlockState(true, thickness, attached))
	}
}

// randomTickBuddingAmethystLocked grows one of the six exposed faces. The
// caller owns Engine.mu. A selected occupied face advances one bud stage;
// otherwise a new small bud is placed into air or water.
func (e *Engine) randomTickBuddingAmethystLocked(pos world.BlockPos) bool {
	if e.getBlockLocked(pos.X, pos.Y, pos.Z) != inventory.ItemBuddingAmethyst || e.nextRandomTickValueLocked()%5 != 0 {
		return false
	}
	facing := inventory.AmethystBudFacing(e.nextRandomTickValueLocked() % 6)
	offsets := [...]world.BlockPos{
		{Y: -1}, {Y: 1}, {Z: -1}, {Z: 1}, {X: -1}, {X: 1},
	}
	offset := offsets[facing]
	target := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
	if target.Y < world.MinWorldY || target.Y > world.MaxWorldY || e.World[target.ToChunkPos()] == nil {
		return false
	}
	old := e.getBlockLocked(target.X, target.Y, target.Z)
	if old == 0 || inventory.IsWaterBlock(old) {
		state := inventory.AmethystBudBlockState(inventory.ItemSmallAmethystBud, facing, inventory.IsWaterBlock(old))
		e.setBlockLocked(target.X, target.Y, target.Z, state)
		return e.getBlockLocked(target.X, target.Y, target.Z) == state
	}
	itemID, existingFacing, waterlogged, isBud := inventory.AmethystBudStateProperties(old)
	if !isBud || existingFacing != facing || itemID == inventory.ItemAmethystCluster {
		return false
	}
	var next int32
	switch itemID {
	case inventory.ItemSmallAmethystBud:
		next = inventory.ItemMediumAmethystBud
	case inventory.ItemMediumAmethystBud:
		next = inventory.ItemLargeAmethystBud
	case inventory.ItemLargeAmethystBud:
		next = inventory.ItemAmethystCluster
	default:
		return false
	}
	state := inventory.AmethystBudBlockState(next, facing, waterlogged)
	e.setBlockLocked(target.X, target.Y, target.Z, state)
	return e.getBlockLocked(target.X, target.Y, target.Z) == state
}

// randomTickKelpLocked grows the top segment by one waterlogged kelp block,
// up to the vanilla 25-block stalk limit. The caller owns Engine.mu.
func (e *Engine) randomTickKelpLocked(pos world.BlockPos) bool {
	if e.CurrentDimension != 0 || !inventory.IsKelp(e.getBlockLocked(pos.X, pos.Y, pos.Z)) ||
		pos.Y >= world.MaxWorldY || e.nextRandomTickValueLocked()%3 != 0 {
		return false
	}
	above := world.BlockPos{X: pos.X, Y: pos.Y + 1, Z: pos.Z}
	if !inventory.IsWaterBlock(e.getBlockLocked(above.X, above.Y, above.Z)) {
		return false
	}
	height := 0
	for y := pos.Y; y >= world.MinWorldY && inventory.IsKelp(e.getBlockLocked(pos.X, y, pos.Z)); y-- {
		height++
	}
	if height >= 25 || e.World[above.ToChunkPos()] == nil {
		return false
	}
	e.setBlockLocked(above.X, above.Y, above.Z, inventory.ItemKelp)
	return true
}

// randomTickBambooLocked grows the top segment by one block. The caller owns Engine.mu.
func (e *Engine) randomTickBambooLocked(pos world.BlockPos) bool {
	if e.CurrentDimension != 0 || !inventory.IsBambooBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) ||
		e.getBlockLocked(pos.X, pos.Y+1, pos.Z) != inventory.ItemAir || e.nextRandomTickValueLocked()%3 != 0 {
		return false
	}
	length := int32(1)
	for y := pos.Y - 1; y >= world.MinWorldY && inventory.IsBambooBlock(e.getBlockLocked(pos.X, y, pos.Z)); y-- {
		length++
	}
	for y := pos.Y + 1; y <= world.MaxWorldY && inventory.IsBambooBlock(e.getBlockLocked(pos.X, y, pos.Z)); y++ {
		length++
	}
	if length >= 16 || pos.Y >= world.MaxWorldY {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y+1, pos.Z, inventory.ItemBamboo)
	return true
}

// randomTickVineLocked extends a vine downward into air. The new segment uses
// the vanilla `up` attachment property to remain attached to the vine above.
func (e *Engine) randomTickVineLocked(pos world.BlockPos) bool {
	if e.CurrentDimension != 0 || pos.Y <= world.MinWorldY || !inventory.IsVineBlock(e.getBlockLocked(pos.X, pos.Y, pos.Z)) {
		return false
	}
	if e.nextRandomTickValueLocked()%4 != 0 || e.getBlockLocked(pos.X, pos.Y-1, pos.Z) != inventory.ItemAir {
		return false
	}
	length := 1
	for y := pos.Y - 1; y >= world.MinWorldY && length < 8; y-- {
		if !inventory.IsVineBlock(e.getBlockLocked(pos.X, y, pos.Z)) {
			break
		}
		length++
	}
	for y := pos.Y + 1; y <= world.MaxWorldY && length < 8; y++ {
		if !inventory.IsVineBlock(e.getBlockLocked(pos.X, y, pos.Z)) {
			break
		}
		length++
	}
	if length >= 8 {
		return false
	}
	child := inventory.VineBlockState(inventory.VineFaceUp)
	if child == 0 {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y-1, pos.Z, child)
	return true
}

// randomTickNetherVineLocked grows one segment from the exposed end of a
// Nether vine stalk. The caller owns Engine.mu.
func (e *Engine) randomTickNetherVineLocked(pos world.BlockPos) bool {
	itemID, head, ok := inventory.NetherVineItem(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	if !ok || !head || e.CurrentDimension != 1 || e.nextRandomTickValueLocked()%4 != 0 {
		return false
	}
	direction := int32(-1)
	if itemID == inventory.ItemTwistingVines {
		direction = 1
	}
	nextY := pos.Y + direction
	if nextY < world.MinWorldY || nextY > world.MaxWorldY || e.getBlockLocked(pos.X, nextY, pos.Z) != inventory.ItemAir || e.World[(world.BlockPos{X: pos.X, Y: nextY, Z: pos.Z}).ToChunkPos()] == nil {
		return false
	}
	length := 0
	for y := pos.Y; y >= world.MinWorldY && y <= world.MaxWorldY; y -= direction {
		segmentItem, _, segment := inventory.NetherVineItem(e.getBlockLocked(pos.X, y, pos.Z))
		if !segment || segmentItem != itemID {
			break
		}
		length++
	}
	if length >= 25 {
		return false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.NetherVineState(itemID, false))
	e.setBlockLocked(pos.X, nextY, pos.Z, inventory.NetherVineState(itemID, true))
	return true
}

// randomTickCaveVinesLocked extends the cave vine tip down by one block.
// A newly grown tip may bear glow berries, matching the plant's slow random growth.
func (e *Engine) randomTickCaveVinesLocked(pos world.BlockPos) bool {
	head, _, ok := inventory.CaveVinesStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	if !ok || !head || pos.Y <= world.MinWorldY || e.nextRandomTickValueLocked()%4 != 0 {
		return false
	}
	next := world.BlockPos{X: pos.X, Y: pos.Y - 1, Z: pos.Z}
	if e.getBlockLocked(next.X, next.Y, next.Z) != inventory.ItemAir || e.World[next.ToChunkPos()] == nil {
		return false
	}
	length := 0
	for y := pos.Y; y >= world.MinWorldY; y-- {
		if !inventory.IsCaveVines(e.getBlockLocked(pos.X, y, pos.Z)) {
			break
		}
		length++
	}
	if length >= 25 {
		return false
	}
	_, existingBerries, _ := inventory.CaveVinesStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	berries := e.nextRandomTickValueLocked()%4 == 0
	e.setBlockLocked(pos.X, pos.Y, pos.Z, inventory.CaveVinesState(false, existingBerries))
	e.setBlockLocked(next.X, next.Y, next.Z, inventory.CaveVinesState(true, berries))
	return true
}

// tickCoralBlockLocked applies Java's exposed-coral check at a random tick:
// adjacent water keeps live coral alive; without water, contact with air or
// void turns it into the matching dead coral block. Coral sealed on all six
// sides by solid blocks remains live.
func (e *Engine) tickCoralBlockLocked(x, y, z int32) bool {
	blockID := e.getBlockLocked(x, y, z)
	if !inventory.IsLiveCoralBlock(blockID) {
		return false
	}
	neighbors := [6][3]int32{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}}
	hasWater, touchesAir := false, false
	for _, offset := range neighbors {
		neighbor := e.getBlockLocked(x+offset[0], y+offset[1], z+offset[2])
		if inventory.IsWaterBlock(neighbor) {
			hasWater = true
		}
		if neighbor == 0 {
			touchesAir = true
		}
	}
	if hasWater || !touchesAir {
		return false
	}
	e.setBlockLocked(x, y, z, inventory.DeadCoralBlockForLive(blockID))
	return true
}

func (e *Engine) nextRandomTickValueLocked() uint64 {
	x := e.randomTickState
	if x == 0 {
		x = 0x9e3779b97f4a7c15
	}
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	e.randomTickState = x
	return x
}

// growPoplarSaplingLocked replaces a mature, unobstructed sapling with a
// small poplar tree. All touched chunks must already be resident so a random
// tick can never create a blank chunk over unloaded saved data.
func (e *Engine) growPoplarSaplingLocked(x, y, z int32) bool {
	if e.CurrentDimension != 0 || y <= world.MinWorldY || y+5 > world.MaxWorldY || e.getBlockLocked(x, y, z) != poplarSaplingID {
		return false
	}
	soil := e.getBlockLocked(x, y-1, z)
	if soil != 2 && soil != 3 {
		return false
	}
	for skyY := y + 1; skyY <= world.MaxWorldY; skyY++ {
		block := e.getBlockLocked(x, skyY, z)
		if block != 0 && block != 6 && block != 18 && block != 31 && block != 32 &&
			block != poplarSaplingID && !between(block, 10060, 10062) {
			return false
		}
	}

	type placedBlock struct {
		pos world.BlockPos
		id  int32
	}
	blocks := make([]placedBlock, 0, 60)
	for dy := int32(0); dy < 5; dy++ {
		blocks = append(blocks, placedBlock{pos: world.BlockPos{X: x, Y: y + dy, Z: z}, id: poplarLogID})
	}
	for _, layer := range []struct {
		y      int32
		radius int32
	}{{y + 3, 2}, {y + 4, 2}, {y + 5, 1}} {
		for dx := -layer.radius; dx <= layer.radius; dx++ {
			for dz := -layer.radius; dz <= layer.radius; dz++ {
				if layer.radius == 2 && absInt32(dx) == 2 && absInt32(dz) == 2 {
					continue
				}
				if dx == 0 && dz == 0 && layer.y < y+5 {
					continue
				}
				color := int32(10060 + ((dx-dz+int32(layer.y))&3)%3)
				blocks = append(blocks, placedBlock{pos: world.BlockPos{X: x + dx, Y: layer.y, Z: z + dz}, id: color})
			}
		}
	}

	for _, block := range blocks {
		if !world.ValidBlockCoordinates(block.pos.X, block.pos.Y, block.pos.Z) || e.World[block.pos.ToChunkPos()] == nil {
			return false
		}
		current := e.getBlockLocked(block.pos.X, block.pos.Y, block.pos.Z)
		if current != 0 && current != poplarSaplingID && current != 18 && (current < 10060 || current > 10062) {
			return false
		}
	}
	for _, block := range blocks {
		e.setBlockLocked(block.pos.X, block.pos.Y, block.pos.Z, block.id)
	}
	return true
}

func between(value, minimum, maximum int32) bool {
	return value >= minimum && value <= maximum
}

func absInt32(value int32) int32 {
	if value < 0 {
		return -value
	}
	return value
}
