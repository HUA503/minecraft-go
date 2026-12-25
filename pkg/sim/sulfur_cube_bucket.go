package sim

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

const sulfurCubeBucketEntityData = "minecraft:bucket_entity_data"

func sulfurCubeBucketStack(mob *MobEntity) inventory.ItemStack {
	data := nbt.NewCompound()
	data.Put("id", &nbt.StringTag{Value: "minecraft:sulfur_cube"})
	data.Put("MinecraftGoSulfurCubeSize", &nbt.IntTag{Value: mobSulfurCubeSize(mob)})
	data.Put("Health", &nbt.FloatTag{Value: mob.Health})
	data.Put("MinecraftGoMobMaxHealth", &nbt.FloatTag{Value: mob.MaxHealth})
	data.Put("Motion", floatList(mob.Velocity.X, mob.Velocity.Y, mob.Velocity.Z))
	data.Put("MinecraftGoMobAgeTicks", &nbt.IntTag{Value: mob.AgeTicks})
	components := nbt.NewCompound()
	components.Put(sulfurCubeBucketEntityData, data)
	return inventory.ItemStack{ItemID: inventory.ItemSulfurCubeBucket, Count: 1, Components: components}
}

func sulfurCubeFromBucket(stack inventory.ItemStack, pos Vec3) (*MobEntity, bool) {
	mob := NewMobEntity(1, MobSulfurCube, pos)
	if stack.Components == nil || stack.Components.Get(sulfurCubeBucketEntityData) == nil {
		return mob, true
	}
	data, ok := stack.Components.Get(sulfurCubeBucketEntityData).(*nbt.CompoundTag)
	if !ok || data == nil || data.GetString("id") != "minecraft:sulfur_cube" {
		return nil, false
	}
	size, sizeOK := data.Get("MinecraftGoSulfurCubeSize").(*nbt.IntTag)
	health, healthOK := data.Get("Health").(*nbt.FloatTag)
	maxHealth, maxHealthOK := data.Get("MinecraftGoMobMaxHealth").(*nbt.FloatTag)
	motion, motionOK := readEntityVec3(data, "Motion")
	age, ageOK := data.Get("MinecraftGoMobAgeTicks").(*nbt.IntTag)
	if !sizeOK || size.Value < 1 || size.Value > 2 || !healthOK || !maxHealthOK || !motionOK || !ageOK ||
		math.IsNaN(float64(health.Value)) || math.IsInf(float64(health.Value), 0) ||
		math.IsNaN(float64(maxHealth.Value)) || math.IsInf(float64(maxHealth.Value), 0) || health.Value <= 0 || maxHealth.Value < health.Value ||
		!finiteVec3(motion) || age.Value < -24000 || age.Value > 0 {
		return nil, false
	}
	mob.SulfurCubeSize = size.Value
	mob.Health = health.Value
	mob.MaxHealth = maxHealth.Value
	mob.Velocity = motion
	mob.AgeTicks = age.Value
	return mob, validMobState(mob)
}

// CaptureSulfurCubeInFront catches the closest visible Sulfur Cube in the
// player's view ray. Survival consumes one empty bucket; Creative keeps the
// empty bucket and adds the filled bucket to inventory.
func (e *Engine) CaptureSulfurCubeInFront(playerID int32, origin, look Vec3, reach float64) (targeted, captured bool) {
	if e == nil || !validPlayerKinematics(origin, 0, 0) || !finiteVec3(look) ||
		math.IsNaN(reach) || math.IsInf(reach, 0) || reach <= 0 {
		return false, false
	}
	look = look.Normalize()
	if look.Length() == 0 {
		return false, false
	}

	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.GameMode == 3 || player.Inventory == nil {
		return false, false
	}
	selectedIndex := player.Inventory.SelectedHotbar
	if selectedIndex < 0 || selectedIndex >= len(player.Inventory.Slots) {
		return false, false
	}
	selected := player.Inventory.Slots[selectedIndex]
	if selected.ItemID != inventory.ItemBucket || selected.Count <= 0 {
		return false, false
	}

	var closest *MobEntity
	closestDistance := reach
	for _, mob := range e.Mobs {
		if !validMobState(mob) || mob.Type != MobSulfurCube || mob.Dimension != e.CurrentDimension {
			continue
		}
		center := mob.Position.Add(Vec3{Y: mobTargetHeightForMob(mob)})
		toMob := center.Sub(origin)
		forward := toMob.X*look.X + toMob.Y*look.Y + toMob.Z*look.Z
		if forward <= 0 || forward > closestDistance {
			continue
		}
		perpendicular := toMob.Sub(look.Scale(forward))
		if perpendicular.Length() > mobTargetRadiusForMob(mob) {
			continue
		}
		closest, closestDistance = mob, forward
	}
	if closest == nil {
		return false, false
	}
	toMob := closest.Position.Add(Vec3{Y: mobTargetHeightForMob(closest)}).Sub(origin)
	if RaycastBlocks(origin, toMob, math.Max(0, closestDistance-1e-4), e.getBlockLocked).Hit {
		return true, false
	}

	trial := *player.Inventory
	if player.GameMode != 1 {
		if err := trial.RemoveItem(selectedIndex, 1); err != nil {
			return true, false
		}
	}
	if remaining := trial.AddItemStack(sulfurCubeBucketStack(closest)); remaining != 0 {
		return true, false
	}
	*player.Inventory = trial
	e.markMobChunkDirtyLocked(closest.Dimension, closest.Position)
	delete(e.Mobs, closest.ID)
	return true, true
}

// ReleaseSulfurCubeFromBucket spawns the contained cube at pos. Survival
// exchanges the selected filled bucket for an empty bucket; Creative keeps it.
func (e *Engine) ReleaseSulfurCubeFromBucket(playerID int32, pos Vec3) bool {
	if e == nil || !validPlayerKinematics(pos, 0, 0) {
		return false
	}
	e.mobMu.Lock()
	defer e.mobMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	player := e.Players[playerID]
	if player == nil || !player.IsAlive || player.Inventory == nil {
		return false
	}
	selectedIndex := player.Inventory.SelectedHotbar
	if selectedIndex < 0 || selectedIndex >= len(player.Inventory.Slots) {
		return false
	}
	selected := &player.Inventory.Slots[selectedIndex]
	if selected.ItemID != inventory.ItemSulfurCubeBucket || selected.Count <= 0 {
		return false
	}
	blockX, blockY, blockZ := int32(math.Floor(pos.X)), int32(math.Floor(pos.Y)), int32(math.Floor(pos.Z))
	if !world.ValidBlockCoordinates(blockX, blockY, blockZ) || !world.ValidBlockCoordinates(blockX, blockY+1, blockZ) || e.World[(world.BlockPos{X: blockX, Y: blockY, Z: blockZ}).ToChunkPos()] == nil {
		return false
	}
	if IsSolidBlock(e.getBlockLocked(blockX, blockY, blockZ)) || IsSolidBlock(e.getBlockLocked(blockX, blockY+1, blockZ)) {
		return false
	}
	mob, valid := sulfurCubeFromBucket(*selected, pos)
	if !valid {
		return false
	}
	spawned := e.spawnMobLocked(MobSulfurCube, pos)
	if spawned == nil {
		return false
	}
	spawned.SulfurCubeSize = mob.SulfurCubeSize
	spawned.Health = mob.Health
	spawned.MaxHealth = mob.MaxHealth
	spawned.Velocity = mob.Velocity
	spawned.AgeTicks = mob.AgeTicks
	if player.GameMode != 1 {
		*selected = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
	}
	return true
}
