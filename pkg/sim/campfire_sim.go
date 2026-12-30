package sim

import (
	"sort"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// CampfireSnapshot is a detached view of a loaded campfire for client effects.
type CampfireSnapshot struct {
	Position   world.BlockPos
	ItemID     int32
	SignalFire bool
}

// LoadedCampfiresNear returns lit, non-waterlogged campfires in the active
// dimension. It never triggers chunk loads and returns deterministic results.
func (e *Engine) LoadedCampfiresNear(x, y, z float64, radius float64) []CampfireSnapshot {
	if e == nil || radius < 0 {
		return nil
	}
	maxDistanceSq := radius * radius
	e.mu.RLock()
	defer e.mu.RUnlock()
	result := make([]CampfireSnapshot, 0)
	for key := range e.campfires {
		if key.Dimension != e.CurrentDimension {
			continue
		}
		chunk := e.DimensionWorlds[key.Dimension][key.Position.ToChunkPos()]
		if chunk == nil {
			continue
		}
		dx := float64(key.Position.X) + .5 - x
		dy := float64(key.Position.Y) + .5 - y
		dz := float64(key.Position.Z) + .5 - z
		if dx*dx+dy*dy+dz*dz > maxDistanceSq {
			continue
		}
		itemID, _, lit, signal, waterlogged, ok := inventory.CampfireStateProperties(
			chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z))
		if !ok || !lit || waterlogged {
			continue
		}
		result = append(result, CampfireSnapshot{Position: key.Position, ItemID: itemID, SignalFire: signal})
	}
	sort.Slice(result, func(i, j int) bool {
		a, b := result[i].Position, result[j].Position
		if a.X != b.X {
			return a.X < b.X
		}
		if a.Y != b.Y {
			return a.Y < b.Y
		}
		return a.Z < b.Z
	})
	return result
}

// UseCampfire adds one food item to an available cooking slot.
func (e *Engine) UseCampfire(playerID int32, pos world.BlockPos) bool {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return false
	}
	_, _, lit, _, waterlogged, ok := inventory.CampfireStateProperties(e.getBlockLocked(pos.X, pos.Y, pos.Z))
	if !ok || !lit || waterlogged {
		return false
	}
	selected := player.Inventory.GetSelectedItem()
	if !inventory.IsCampfireFood(selected.ItemID) {
		return false
	}
	key := FurnaceKey{Dimension: e.CurrentDimension, Position: pos}
	campfire := e.campfires[key]
	if campfire == nil {
		campfire = &inventory.CampfireBlockEntity{}
	}
	slot, inserted := campfire.InsertOne(selected)
	if !inserted {
		return false
	}
	if player.GameMode != 1 {
		hotbar := player.Inventory.SelectedHotbar
		if hotbar < 0 || hotbar >= len(player.Inventory.Slots) || player.Inventory.RemoveItem(hotbar, 1) != nil {
			campfire.Slots[slot] = inventory.CampfireCookingSlot{}
			return false
		}
	}
	e.campfires[key] = campfire
	e.markChunkDirtyLocked(key.Dimension, pos)
	return true
}

// ExtinguishCampfireWithShovel turns off a lit campfire and wears a held shovel
// in survival. It preserves facing, signal-fire and waterlogged block state.
func (e *Engine) ExtinguishCampfireWithShovel(playerID int32, pos world.BlockPos) (int32, bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return 0, false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	itemID, facing, lit, signal, waterlogged, ok := inventory.CampfireStateProperties(state)
	if !ok || !lit {
		return state, false
	}
	selected := player.Inventory.GetSelectedItem()
	tool, ok := inventory.GetToolProperties(selected.ItemID)
	if !ok || tool.Type != inventory.ToolShovel {
		return state, false
	}
	updated := inventory.CampfireBlockState(itemID, facing, false, signal, waterlogged)
	if updated == 0 {
		return state, false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, updated)
	if player.GameMode != 1 {
		hotbar := player.Inventory.SelectedHotbar
		if hotbar >= 0 && hotbar < len(player.Inventory.Slots) {
			inventory.ApplyToolWear(&player.Inventory.Slots[hotbar])
		}
	}
	return updated, true
}

// ExtinguishCampfireWithWaterBucket extinguishes and waterlogs a campfire.
// Survival players exchange their water bucket for an empty bucket.
func (e *Engine) ExtinguishCampfireWithWaterBucket(playerID int32, pos world.BlockPos) (int32, bool) {
	if e == nil || !world.ValidBlockCoordinates(pos.X, pos.Y, pos.Z) {
		return 0, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || player.Inventory == nil {
		return 0, false
	}
	state := e.getBlockLocked(pos.X, pos.Y, pos.Z)
	itemID, facing, lit, signal, waterlogged, ok := inventory.CampfireStateProperties(state)
	if !ok || waterlogged || !lit {
		return state, false
	}
	hotbar := player.Inventory.SelectedHotbar
	if hotbar < 0 || hotbar >= len(player.Inventory.Slots) {
		return state, false
	}
	selected := &player.Inventory.Slots[hotbar]
	if selected.ItemID != inventory.ItemWaterBucket || selected.Count <= 0 {
		return state, false
	}
	updated := inventory.CampfireBlockState(itemID, facing, false, signal, true)
	if updated == 0 {
		return state, false
	}
	e.setBlockLocked(pos.X, pos.Y, pos.Z, updated)
	if player.GameMode != 1 {
		*selected = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
	}
	return updated, true
}

func (e *Engine) tickCampfiresLocked() {
	for key, campfire := range e.campfires {
		if key.Dimension != e.CurrentDimension || campfire == nil {
			continue
		}
		chunks := e.DimensionWorlds[key.Dimension]
		if chunks == nil || chunks[key.Position.ToChunkPos()] == nil {
			continue
		}
		itemID, _, lit, _, waterlogged, ok := inventory.CampfireStateProperties(e.getBlockLocked(key.Position.X, key.Position.Y, key.Position.Z))
		if !ok || (itemID != inventory.ItemCampfire && itemID != inventory.ItemSoulCampfire) {
			delete(e.campfires, key)
			continue
		}
		hasFood := false
		for _, slot := range campfire.Slots {
			if !slot.Input.IsEmpty() {
				hasFood = true
				break
			}
		}
		cooked := campfire.Tick(lit && !waterlogged)
		if hasFood {
			e.markChunkDirtyLocked(key.Dimension, key.Position)
		}
		if len(cooked) == 0 {
			continue
		}
		position := Vec3{X: float64(key.Position.X) + .5, Y: float64(key.Position.Y) + .5, Z: float64(key.Position.Z) + .5}
		for _, stack := range cooked {
			e.spawnItemDropLocked(stack.ItemID, stack.Count, position, Vec3{Y: .12}, .2)
		}
		e.markChunkDirtyLocked(key.Dimension, key.Position)
	}
}

// tickCampfireContactDamageLocked applies the campfire's half-second contact
// damage interval. Engine.mu and mobMu are held by Tick when this runs.
func (e *Engine) tickCampfireContactDamageLocked() {
	if e == nil || e.TickCount%10 != 0 {
		return
	}
	for key := range e.campfires {
		if key.Dimension != e.CurrentDimension {
			continue
		}
		chunk := e.DimensionWorlds[key.Dimension][key.Position.ToChunkPos()]
		if chunk == nil {
			continue
		}
		_, _, lit, _, waterlogged, ok := inventory.CampfireStateProperties(
			chunk.GetBlock(key.Position.X, key.Position.Y, key.Position.Z))
		if !ok || !lit || waterlogged {
			continue
		}
		for _, player := range e.Players {
			if player != nil && player.GameMode != 3 && campfireContactPosition(player.Position, key.Position) {
				e.applyPlayerDamageLocked(player, 1, "campfire")
			}
		}
		for id, mob := range e.Mobs {
			if mob == nil || mob.Dimension != key.Dimension || !validMobState(mob) || !campfireContactPosition(mob.Position, key.Position) || mob.HurtTime > 0 || mobHasFireResistance(mob) {
				continue
			}
			damage := mobDamageAfterResistance(mob, 1)
			if damage <= 0 {
				continue
			}
			mob.Health -= damage
			e.trySpawnSilverfishFromInfestedMobHitLocked(mob)
			mob.HurtTime = 10
			mob.LastHurtTime = time.Now()
			e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
			if mob.Health > 0 {
				continue
			}
			mob.Health = 0
			mob.IsAlive = false
			for _, stack := range e.resolveMobDeathLocked(mob) {
				e.spawnItemDropStackLocked(stack, mob.Position.Add(Vec3{Y: .5}), Vec3{Y: .15}, .2)
			}
			delete(e.Mobs, id)
		}
	}
}

func campfireContactPosition(position Vec3, campfire world.BlockPos) bool {
	if !finiteVec3(position) {
		return false
	}
	// The vanilla grate collision reaches 7/16 block high. Include the tiny
	// contact overlap around its top so entities resting on it are hurt too.
	feetY := float64(campfire.Y)
	if position.Y < feetY+.40 || position.Y > feetY+.60 {
		return false
	}
	halfWidth := .3
	return position.X+halfWidth > float64(campfire.X)+1.0/16 &&
		position.X-halfWidth < float64(campfire.X)+15.0/16 &&
		position.Z+halfWidth > float64(campfire.Z)+1.0/16 &&
		position.Z-halfWidth < float64(campfire.Z)+15.0/16
}
