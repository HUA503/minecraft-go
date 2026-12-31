package sim

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func (e *Engine) dispenserPoweredLocked(pos world.BlockPos) bool {
	for _, offset := range pistonFacingOffsets {
		source := world.BlockPos{X: pos.X + offset.X, Y: pos.Y + offset.Y, Z: pos.Z + offset.Z}
		state := e.getBlockLocked(source.X, source.Y, source.Z)
		if wirePower, _, isWire := inventory.RedstoneWireStateProperties(state); isWire && wirePower > 0 {
			return true
		}
		if e.redstonePowerToLocked(state, source, pos) > 0 {
			return true
		}
	}
	return false
}

// tickDispensersLocked dispenses once on a powered rising edge. The base item
// ejection path applies to ordinary items; projectile, bucket, spawn-egg and
// block-placement behaviors are tracked as separate parity work.
func (e *Engine) tickDispensersLocked() {
	dimension := e.CurrentDimension
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	for key, container := range e.chests {
		if key.Dimension != dimension || e.World[key.Position.ToChunkPos()] == nil || container == nil {
			continue
		}
		state := e.getBlockLocked(key.Position.X, key.Position.Y, key.Position.Z)
		facing, triggered, ok := inventory.DispenserStateProperties(state)
		if !ok {
			continue
		}
		powered := e.dispenserPoweredLocked(key.Position)
		if !powered && triggered {
			e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.DispenserBlockState(facing, false))
			continue
		}
		if !powered || triggered {
			continue
		}
		e.setBlockLocked(key.Position.X, key.Position.Y, key.Position.Z, inventory.DispenserBlockState(facing, true))
		selectedSlot := -1
		nonEmpty := 0
		for slot := 0; slot < 9 && slot < len(container.Slots); slot++ {
			if !container.Slots[slot].IsEmpty() {
				nonEmpty++
				if e.nextRandomTickValueLocked()%uint64(nonEmpty) == 0 {
					selectedSlot = slot
				}
			}
		}
		if selectedSlot < 0 {
			continue
		}
		stack := container.Slots[selectedSlot]
		stack.Count = 1
		offset := pistonFacingOffsets[facing]
		output := Vec3{
			X: float64(key.Position.X+offset.X) + .5,
			Y: float64(key.Position.Y+offset.Y) + .5,
			Z: float64(key.Position.Z+offset.Z) + .5,
		}
		velocity := Vec3{X: float64(offset.X) * .2, Y: float64(offset.Y)*.2 + .1, Z: float64(offset.Z) * .2}
		spawned := false
		if stack.ItemID == inventory.ItemArrow || stack.ItemID == inventory.ItemSpectralArrow || stack.ItemID == inventory.ItemTippedArrow {
			arrowVelocity := Vec3{X: float64(offset.X) * 1.1, Y: float64(offset.Y)*1.1 + .1, Z: float64(offset.Z) * 1.1}
			spawned = e.spawnArrowProjectileStackLocked(0, stack, output, arrowVelocity, false, ArrowProjectileOptions{}) != nil
		} else if stack.ItemID == inventory.ItemWindCharge {
			windVelocity := Vec3{X: float64(offset.X) * 1.1, Y: float64(offset.Y)*1.1 + .15, Z: float64(offset.Z) * 1.1}
			spawned = e.spawnWindChargeProjectileLocked(0, output, windVelocity) != nil
		} else if stack.ItemID == inventory.ItemSplashPotion || stack.ItemID == inventory.ItemLingeringPotion {
			potionVelocity := Vec3{X: float64(offset.X) * .65, Y: float64(offset.Y)*.65 + .1, Z: float64(offset.Z) * .65}
			spawned = e.spawnBottlePotionProjectileLocked(0, stack.ItemID, stack, output, potionVelocity) != nil
		} else if stack.ItemID == inventory.ItemBucket {
			target := world.BlockPos{X: key.Position.X + offset.X, Y: key.Position.Y + offset.Y, Z: key.Position.Z + offset.Z}
			if e.World[target.ToChunkPos()] != nil {
				state := e.getBlockLocked(target.X, target.Y, target.Z)
				if next, filledBucket, ok := dispenserCauldronBucketUse(inventory.ItemBucket, state); ok {
					e.setBlockLocked(target.X, target.Y, target.Z, next)
					container.Slots[selectedSlot] = inventory.ItemStack{ItemID: filledBucket, Count: 1}
					e.markChunkDirtyLocked(key.Dimension, key.Position)
				} else if state == inventory.ItemPowderSnow {
					e.setBlockLocked(target.X, target.Y, target.Z, inventory.ItemAir)
					if e.getBlockLocked(target.X, target.Y, target.Z) == inventory.ItemAir {
						container.Slots[selectedSlot] = inventory.ItemStack{ItemID: inventory.ItemPowderSnowBucket, Count: 1}
						e.markChunkDirtyLocked(key.Dimension, key.Position)
					}
				} else {
					lava, level, isFluid := inventory.FluidStateProperties(state)
					if isFluid && level == 0 {
						filledBucket := inventory.ItemWaterBucket
						if lava {
							filledBucket = inventory.ItemLavaBucket
						}
						e.setBlockLocked(target.X, target.Y, target.Z, inventory.ItemAir)
						if e.getBlockLocked(target.X, target.Y, target.Z) == inventory.ItemAir {
							container.Slots[selectedSlot] = inventory.ItemStack{ItemID: filledBucket, Count: 1}
							e.markChunkDirtyLocked(key.Dimension, key.Position)
						}
					}
				}
			}
			continue
		} else if emptyBucket, fluidState, ok := dispenserBucketPlacement(stack.ItemID); ok {
			target := world.BlockPos{X: key.Position.X + offset.X, Y: key.Position.Y + offset.Y, Z: key.Position.Z + offset.Z}
			if e.World[target.ToChunkPos()] != nil {
				state := e.getBlockLocked(target.X, target.Y, target.Z)
				if next, remainder, used := dispenserCauldronBucketUse(stack.ItemID, state); used {
					e.setBlockLocked(target.X, target.Y, target.Z, next)
					container.Slots[selectedSlot] = inventory.ItemStack{ItemID: remainder, Count: 1}
					e.markChunkDirtyLocked(key.Dimension, key.Position)
				} else if inventory.IsReplaceableBlock(state) {
					e.setBlockLocked(target.X, target.Y, target.Z, fluidState)
					if e.getBlockLocked(target.X, target.Y, target.Z) != inventory.ItemAir {
						container.Slots[selectedSlot] = inventory.ItemStack{ItemID: emptyBucket, Count: 1}
						e.markChunkDirtyLocked(key.Dimension, key.Position)
					}
				}
			}
			continue
		} else if stack.ItemID == inventory.ItemPowderSnowBucket {
			target := world.BlockPos{X: key.Position.X + offset.X, Y: key.Position.Y + offset.Y, Z: key.Position.Z + offset.Z}
			if e.World[target.ToChunkPos()] != nil {
				state := e.getBlockLocked(target.X, target.Y, target.Z)
				if next, remainder, used := dispenserCauldronBucketUse(stack.ItemID, state); used {
					e.setBlockLocked(target.X, target.Y, target.Z, next)
					container.Slots[selectedSlot] = inventory.ItemStack{ItemID: remainder, Count: 1}
					e.markChunkDirtyLocked(key.Dimension, key.Position)
				} else if inventory.IsReplaceableBlock(state) {
					e.setBlockLocked(target.X, target.Y, target.Z, inventory.ItemPowderSnow)
					if e.getBlockLocked(target.X, target.Y, target.Z) == inventory.ItemPowderSnow {
						container.Slots[selectedSlot] = inventory.ItemStack{ItemID: inventory.ItemBucket, Count: 1}
						e.markChunkDirtyLocked(key.Dimension, key.Position)
					}
				}
			}
			continue
		} else if mobType, ok := dispenserSpawnEggMobType(stack.ItemID); ok {
			spawned = e.spawnMobLocked(mobType, output) != nil
		} else {
			spawned = e.spawnItemDropStackLocked(stack, output, velocity, .1) != nil
		}
		if spawned {
			container.Slots[selectedSlot].Count--
			if container.Slots[selectedSlot].Count <= 0 {
				container.Slots[selectedSlot] = inventory.ItemStack{}
			}
			e.markChunkDirtyLocked(key.Dimension, key.Position)
		}
	}
}

func dispenserCauldronBucketUse(itemID, state int32) (nextState, replacementItem int32, used bool) {
	if state == inventory.ItemCauldron {
		switch itemID {
		case inventory.ItemWaterBucket:
			return inventory.CauldronBlockState(inventory.CauldronWater, 3), inventory.ItemBucket, true
		case inventory.ItemLavaBucket:
			return inventory.CauldronBlockState(inventory.CauldronLava, 0), inventory.ItemBucket, true
		case inventory.ItemPowderSnowBucket:
			return inventory.CauldronBlockState(inventory.CauldronPowderSnow, 3), inventory.ItemBucket, true
		default:
			return 0, 0, false
		}
	}
	kind, level, filled := inventory.CauldronStateProperties(state)
	if !filled || itemID != inventory.ItemBucket {
		return 0, 0, false
	}
	switch kind {
	case inventory.CauldronWater:
		if level == 3 {
			return inventory.ItemCauldron, inventory.ItemWaterBucket, true
		}
	case inventory.CauldronLava:
		return inventory.ItemCauldron, inventory.ItemLavaBucket, true
	case inventory.CauldronPowderSnow:
		if level == 3 {
			return inventory.ItemCauldron, inventory.ItemPowderSnowBucket, true
		}
	}
	return 0, 0, false
}

func dispenserBucketPlacement(itemID int32) (emptyBucket int32, fluidState int32, ok bool) {
	switch itemID {
	case inventory.ItemWaterBucket:
		return inventory.ItemBucket, inventory.FluidBlockState(false, 0), true
	case inventory.ItemLavaBucket:
		return inventory.ItemBucket, inventory.FluidBlockState(true, 0), true
	default:
		return 0, 0, false
	}
}

func dispenserSpawnEggMobType(itemID int32) (MobType, bool) {
	egg, ok := inventory.SpawnEggByID(itemID)
	if !ok {
		return 0, false
	}
	switch egg.EntityName {
	case "zombie":
		return MobZombie, true
	case "skeleton":
		return MobSkeleton, true
	case "creeper":
		return MobCreeper, true
	case "cow":
		return MobCow, true
	case "pig":
		return MobPig, true
	case "sheep":
		return MobSheep, true
	case "chicken":
		return MobChicken, true
	case "enderman":
		return MobEnderman, true
	case "spider":
		return MobSpider, true
	case "rabbit":
		return MobRabbit, true
	case "bat":
		return MobBat, true
	case "turtle":
		return MobTurtle, true
	case "silverfish":
		return MobSilverfish, true
	case "stray":
		return MobStray, true
	case "husk":
		return MobHusk, true
	case "zombie_villager":
		return MobZombieVillager, true
	case "cave_spider":
		return MobCaveSpider, true
	case "mooshroom":
		return MobMooshroom, true
	case "slime":
		return MobSlime, true
	case "bee":
		return MobBee, true
	case "frostbite":
		return MobFrostbite, true
	case "sulfur_cube":
		return MobSulfurCube, true
	default:
		return 0, false
	}
}
