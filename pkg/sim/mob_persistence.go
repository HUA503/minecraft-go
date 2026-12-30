package sim

import (
	"fmt"
	"math"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/nbt"
	"github.com/HUA503/minecraft-go/pkg/world"
)

func mobRegistryName(kind MobType) (string, bool) {
	switch kind {
	case MobZombie:
		return "minecraft:zombie", true
	case MobSkeleton:
		return "minecraft:skeleton", true
	case MobCreeper:
		return "minecraft:creeper", true
	case MobCow:
		return "minecraft:cow", true
	case MobPig:
		return "minecraft:pig", true
	case MobSheep:
		return "minecraft:sheep", true
	case MobChicken:
		return "minecraft:chicken", true
	case MobEnderman:
		return "minecraft:enderman", true
	case MobSpider:
		return "minecraft:spider", true
	case MobRabbit:
		return "minecraft:rabbit", true
	case MobBat:
		return "minecraft:bat", true
	case MobTurtle:
		return "minecraft:turtle", true
	case MobSilverfish:
		return "minecraft:silverfish", true
	case MobStray:
		return "minecraft:stray", true
	case MobHusk:
		return "minecraft:husk", true
	case MobZombieVillager:
		return "minecraft:zombie_villager", true
	case MobCaveSpider:
		return "minecraft:cave_spider", true
	case MobMooshroom:
		return "minecraft:mooshroom", true
	case MobSlime:
		return "minecraft:slime", true
	case MobBee:
		return "minecraft:bee", true
	case MobArmorStand:
		return "minecraft:armor_stand", true
	case MobFrostbite:
		return "minecraft:frostbite", true
	case MobSulfurCube:
		return "minecraft:sulfur_cube", true
	default:
		return "", false
	}
}

func mobEntityNBT(mob *MobEntity) (*nbt.CompoundTag, error) {
	if !validMobState(mob) || mob.Dimension < 0 || mob.Dimension > 2 {
		return nil, fmt.Errorf("invalid mob state")
	}
	registryName, ok := mobRegistryName(mob.Type)
	if !ok {
		return nil, fmt.Errorf("unsupported mob type %d", mob.Type)
	}
	entity := nbt.NewCompound()
	entity.Put("id", &nbt.StringTag{Value: registryName})
	entity.Put("Pos", floatList(mob.Position.X, mob.Position.Y, mob.Position.Z))
	entity.Put("Motion", floatList(mob.Velocity.X, mob.Velocity.Y, mob.Velocity.Z))
	entity.Put("Rotation", &nbt.ListTag{ElementType: nbt.TagFloat, Elements: []nbt.Tag{
		&nbt.FloatTag{Value: mob.Yaw}, &nbt.FloatTag{Value: mob.Pitch},
	}})
	entity.Put("Health", &nbt.FloatTag{Value: mob.Health})
	entity.Put("MinecraftGoMobID", &nbt.IntTag{Value: mob.ID})
	entity.Put("MinecraftGoMobType", &nbt.IntTag{Value: int32(mob.Type)})
	entity.Put("MinecraftGoMobDimension", &nbt.IntTag{Value: int32(mob.Dimension)})
	entity.Put("MinecraftGoMobMaxHealth", &nbt.FloatTag{Value: mob.MaxHealth})
	entity.Put("MinecraftGoMobGlowingTicks", &nbt.IntTag{Value: int32(mob.GlowingTicks)})
	if mob.EffectCount > 0 {
		effects := &nbt.ListTag{ElementType: nbt.TagCompound, Elements: make([]nbt.Tag, 0, mob.EffectCount)}
		for index := 0; index < mob.EffectCount; index++ {
			effect := mob.ActiveEffects[index]
			entry := nbt.NewCompound()
			entry.Put("id", &nbt.StringTag{Value: effect.ID})
			entry.Put("duration", &nbt.IntTag{Value: int32(effect.DurationTicks)})
			entry.Put("amplifier", &nbt.IntTag{Value: int32(effect.Amplifier)})
			effects.Elements = append(effects.Elements, entry)
		}
		entity.Put("MinecraftGoMobActiveEffects", effects)
	}
	baby := int8(0)
	if mob.IsBaby {
		baby = 1
	}
	entity.Put("MinecraftGoMobIsBaby", &nbt.ByteTag{Value: baby})
	ageTicks := mob.AgeTicks
	if mob.IsBaby && ageTicks == 0 {
		ageTicks = -24000
	}
	entity.Put("MinecraftGoMobAgeTicks", &nbt.IntTag{Value: ageTicks})
	locked := int8(0)
	if mob.AgeLocked {
		locked = 1
	}
	entity.Put("MinecraftGoMobAgeLocked", &nbt.ByteTag{Value: locked})
	entity.Put("MinecraftGoMobLoveTicks", &nbt.IntTag{Value: mob.LoveTicks})
	entity.Put("MinecraftGoMobLovePlayerID", &nbt.IntTag{Value: mob.LovePlayerID})
	entity.Put("MinecraftGoMobBreedingCooldown", &nbt.IntTag{Value: mob.BreedingCooldown})
	if mob.Type == MobSheep {
		sheared := int8(0)
		if mob.Sheared {
			sheared = 1
		}
		entity.Put("MinecraftGoMobSheared", &nbt.ByteTag{Value: sheared})
	}
	if mob.Type == MobChicken {
		entity.Put("MinecraftGoChickenEggLayTicks", &nbt.IntTag{Value: mob.EggLayTicks})
	}
	if mob.Type == MobSlime {
		entity.Put("MinecraftGoMobSize", &nbt.IntTag{Value: mob.SlimeSize})
	}
	if mob.Type == MobSulfurCube {
		entity.Put("MinecraftGoSulfurCubeSize", &nbt.IntTag{Value: mob.SulfurCubeSize})
	}
	if mob.Type == MobFrostbite {
		entity.Put("MinecraftGoFrostbiteIceBallAmmo", &nbt.IntTag{Value: mob.IceBallAmmo})
		entity.Put("MinecraftGoFrostbiteUnderwaterTicks", &nbt.IntTag{Value: mob.UnderwaterTicks})
		entity.Put("MinecraftGoFrostbiteWaterConversionTicks", &nbt.IntTag{Value: mob.WaterConversionTicks})
		conversionStarted := int8(0)
		if mob.WaterConversionStarted {
			conversionStarted = 1
		}
		entity.Put("MinecraftGoFrostbiteWaterConversionStarted", &nbt.ByteTag{Value: conversionStarted})
	}
	if mob.Type == MobBee {
		nectar, angry := int8(0), int8(0)
		if mob.BeeHasNectar {
			nectar = 1
		}
		if mob.BeeAngry {
			angry = 1
		}
		entity.Put("MinecraftGoBeeHasNectar", &nbt.ByteTag{Value: nectar})
		entity.Put("MinecraftGoBeeAngry", &nbt.ByteTag{Value: angry})
		entity.Put("MinecraftGoBeeNectarTicks", &nbt.IntTag{Value: mob.BeeNectarTicks})
		entity.Put("MinecraftGoBeeStingDeathTicks", &nbt.IntTag{Value: mob.BeeStingDeathTicks})
		entity.Put("MinecraftGoBeeGoalKind", &nbt.ByteTag{Value: int8(mob.BeeGoalKind)})
		entity.Put("MinecraftGoBeeGoalX", &nbt.IntTag{Value: mob.BeeGoalX})
		entity.Put("MinecraftGoBeeGoalY", &nbt.IntTag{Value: mob.BeeGoalY})
		entity.Put("MinecraftGoBeeGoalZ", &nbt.IntTag{Value: mob.BeeGoalZ})
	}
	if mob.Type == MobRabbit {
		entity.Put("MinecraftGoRabbitVariant", &nbt.ByteTag{Value: int8(mob.RabbitVariant)})
	}
	return entity, nil
}

func mobBlockPos(position Vec3) world.BlockPos {
	return world.BlockPos{X: int32(math.Floor(position.X)), Y: int32(math.Floor(position.Y)), Z: int32(math.Floor(position.Z))}
}

func parseMobEntity(entity *nbt.CompoundTag, dimension int) (*MobEntity, bool, error) {
	if entity == nil {
		return nil, false, fmt.Errorf("nil mob entity")
	}
	rawType := entity.Get("MinecraftGoMobType")
	if rawType == nil {
		return nil, false, nil
	}
	typeTag, ok := rawType.(*nbt.IntTag)
	if !ok || !validMobType(MobType(typeTag.Value)) {
		return nil, true, fmt.Errorf("invalid saved mob type")
	}
	kind := MobType(typeTag.Value)
	registryName, _ := mobRegistryName(kind)
	if entity.GetString("id") != registryName {
		return nil, true, fmt.Errorf("saved mob type does not match entity id")
	}
	position, ok := readEntityVec3(entity, "Pos")
	if !ok {
		return nil, true, fmt.Errorf("invalid saved mob position")
	}
	velocity, ok := readEntityVec3(entity, "Motion")
	if !ok {
		return nil, true, fmt.Errorf("invalid saved mob motion")
	}
	rotation, ok := entity.Get("Rotation").(*nbt.ListTag)
	if !ok || rotation.ElementType != nbt.TagFloat || len(rotation.Elements) != 2 {
		return nil, true, fmt.Errorf("invalid saved mob rotation")
	}
	yawTag, yawOK := rotation.Elements[0].(*nbt.FloatTag)
	pitchTag, pitchOK := rotation.Elements[1].(*nbt.FloatTag)
	healthTag, healthOK := entity.Get("Health").(*nbt.FloatTag)
	maxHealthTag, maxHealthOK := entity.Get("MinecraftGoMobMaxHealth").(*nbt.FloatTag)
	idTag, idOK := entity.Get("MinecraftGoMobID").(*nbt.IntTag)
	dimensionTag, dimensionOK := entity.Get("MinecraftGoMobDimension").(*nbt.IntTag)
	if !yawOK || yawTag == nil || !pitchOK || pitchTag == nil || !healthOK || healthTag == nil ||
		!maxHealthOK || maxHealthTag == nil || !idOK || idTag == nil || idTag.Value <= 0 ||
		!dimensionOK || dimensionTag == nil || int(dimensionTag.Value) != dimension {
		return nil, true, fmt.Errorf("invalid saved mob attributes")
	}
	mob := NewMobEntity(idTag.Value, kind, position)
	mob.Dimension = dimension
	mob.Velocity = velocity
	mob.Yaw = yawTag.Value
	mob.Pitch = pitchTag.Value
	mob.Health = healthTag.Value
	mob.MaxHealth = maxHealthTag.Value
	if rawGlowing := entity.Get("MinecraftGoMobGlowingTicks"); rawGlowing != nil {
		glowingTag, ok := rawGlowing.(*nbt.IntTag)
		if !ok || glowingTag == nil || glowingTag.Value < 0 || glowingTag.Value > 9600 {
			return nil, true, fmt.Errorf("invalid saved mob glowing timer")
		}
		mob.GlowingTicks = int(glowingTag.Value)
	}
	if rawEffects := entity.Get("MinecraftGoMobActiveEffects"); rawEffects != nil {
		list, ok := rawEffects.(*nbt.ListTag)
		if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) > len(mob.ActiveEffects) {
			return nil, true, fmt.Errorf("invalid saved mob effects")
		}
		for _, raw := range list.Elements {
			entry, ok := raw.(*nbt.CompoundTag)
			if !ok {
				return nil, true, fmt.Errorf("invalid saved mob effect entry")
			}
			id := entry.GetString("id")
			duration := int(entry.GetInt("duration"))
			amplifier := int(entry.GetInt("amplifier"))
			if id == "" || duration <= 0 || duration > 96000 || amplifier < 0 || amplifier > 255 {
				return nil, true, fmt.Errorf("invalid saved mob effect values")
			}
			mob.ActiveEffects[mob.EffectCount] = world.PlayerStatusEffect{ID: id, DurationTicks: duration, Amplifier: amplifier}
			mob.EffectCount++
		}
	}
	if rawBaby := entity.Get("MinecraftGoMobIsBaby"); rawBaby != nil {
		babyTag, ok := rawBaby.(*nbt.ByteTag)
		if !ok || babyTag == nil || (babyTag.Value != 0 && babyTag.Value != 1) {
			return nil, true, fmt.Errorf("invalid saved mob age state")
		}
		mob.IsBaby = babyTag.Value == 1
		if mob.IsBaby {
			mob.AgeTicks = -24000 // Older minecraft-go saves stored only the baby flag.
		}
	}
	if rawAge := entity.Get("MinecraftGoMobAgeTicks"); rawAge != nil {
		ageTag, ok := rawAge.(*nbt.IntTag)
		if !ok || ageTag == nil || ageTag.Value > 0 || ageTag.Value < -24000 || (!mob.IsBaby && ageTag.Value != 0) {
			return nil, true, fmt.Errorf("invalid saved mob age timer")
		}
		mob.AgeTicks = ageTag.Value
	}
	if rawLocked := entity.Get("MinecraftGoMobAgeLocked"); rawLocked != nil {
		lockedTag, ok := rawLocked.(*nbt.ByteTag)
		if !ok || lockedTag == nil || (lockedTag.Value != 0 && lockedTag.Value != 1) || (lockedTag.Value == 1 && !mob.IsBaby) {
			return nil, true, fmt.Errorf("invalid saved mob age lock")
		}
		mob.AgeLocked = lockedTag.Value == 1
	}
	if rawLove := entity.Get("MinecraftGoMobLoveTicks"); rawLove != nil {
		loveTag, ok := rawLove.(*nbt.IntTag)
		if !ok || loveTag == nil || loveTag.Value < 0 || loveTag.Value > 600 {
			return nil, true, fmt.Errorf("invalid saved mob love timer")
		}
		mob.LoveTicks = loveTag.Value
	}
	if rawLovePlayer := entity.Get("MinecraftGoMobLovePlayerID"); rawLovePlayer != nil {
		playerTag, ok := rawLovePlayer.(*nbt.IntTag)
		if !ok || playerTag == nil || playerTag.Value < 0 || (mob.LoveTicks == 0 && playerTag.Value != 0) {
			return nil, true, fmt.Errorf("invalid saved mob love player")
		}
		mob.LovePlayerID = playerTag.Value
	}
	if rawCooldown := entity.Get("MinecraftGoMobBreedingCooldown"); rawCooldown != nil {
		cooldownTag, ok := rawCooldown.(*nbt.IntTag)
		if !ok || cooldownTag == nil || cooldownTag.Value < 0 || cooldownTag.Value > 6000 {
			return nil, true, fmt.Errorf("invalid saved mob breeding cooldown")
		}
		mob.BreedingCooldown = cooldownTag.Value
	}
	if rawEggLay := entity.Get("MinecraftGoChickenEggLayTicks"); rawEggLay != nil {
		eggLayTag, ok := rawEggLay.(*nbt.IntTag)
		if !ok || eggLayTag == nil || kind != MobChicken || eggLayTag.Value < 0 || eggLayTag.Value > 12000 {
			return nil, true, fmt.Errorf("invalid saved chicken egg timer")
		}
		mob.EggLayTicks = eggLayTag.Value
	}
	if rawSize := entity.Get("MinecraftGoMobSize"); rawSize != nil {
		sizeTag, ok := rawSize.(*nbt.IntTag)
		if !ok || sizeTag == nil || kind != MobSlime || sizeTag.Value < 1 || sizeTag.Value > 4 {
			return nil, true, fmt.Errorf("invalid saved slime size")
		}
		mob.SlimeSize = sizeTag.Value
		mob.MaxHealth = float32(sizeTag.Value * sizeTag.Value)
		if mob.Health > mob.MaxHealth {
			return nil, true, fmt.Errorf("saved slime health exceeds size maximum")
		}
	}
	if rawSize := entity.Get("MinecraftGoSulfurCubeSize"); rawSize != nil {
		sizeTag, ok := rawSize.(*nbt.IntTag)
		if !ok || sizeTag == nil || kind != MobSulfurCube || sizeTag.Value < 1 || sizeTag.Value > 2 {
			return nil, true, fmt.Errorf("invalid saved sulfur cube size")
		}
		mob.SulfurCubeSize = sizeTag.Value
		mob.MaxHealth = float32(4 * sizeTag.Value)
		if mob.Health > mob.MaxHealth {
			return nil, true, fmt.Errorf("saved sulfur cube health exceeds size maximum")
		}
	}
	if rawAmmo := entity.Get("MinecraftGoFrostbiteIceBallAmmo"); rawAmmo != nil {
		ammoTag, ok := rawAmmo.(*nbt.IntTag)
		if !ok || ammoTag == nil || kind != MobFrostbite || ammoTag.Value < 0 || ammoTag.Value > 3 {
			return nil, true, fmt.Errorf("invalid saved frostbite ice ball ammo")
		}
		mob.IceBallAmmo = ammoTag.Value
	}
	if rawUnderwater := entity.Get("MinecraftGoFrostbiteUnderwaterTicks"); rawUnderwater != nil {
		underwaterTag, ok := rawUnderwater.(*nbt.IntTag)
		if !ok || underwaterTag == nil || kind != MobFrostbite || underwaterTag.Value < 0 || underwaterTag.Value > 1200 {
			return nil, true, fmt.Errorf("invalid saved frostbite underwater timer")
		}
		mob.UnderwaterTicks = underwaterTag.Value
	}
	if rawConversion := entity.Get("MinecraftGoFrostbiteWaterConversionTicks"); rawConversion != nil {
		conversionTag, ok := rawConversion.(*nbt.IntTag)
		if !ok || conversionTag == nil || kind != MobFrostbite || conversionTag.Value < 0 || conversionTag.Value >= 300 {
			return nil, true, fmt.Errorf("invalid saved frostbite conversion timer")
		}
		mob.WaterConversionTicks = conversionTag.Value
	}
	if rawStarted := entity.Get("MinecraftGoFrostbiteWaterConversionStarted"); rawStarted != nil {
		startedTag, ok := rawStarted.(*nbt.ByteTag)
		if !ok || startedTag == nil || kind != MobFrostbite || (startedTag.Value != 0 && startedTag.Value != 1) {
			return nil, true, fmt.Errorf("invalid saved frostbite conversion state")
		}
		mob.WaterConversionStarted = startedTag.Value == 1
	}
	if rawSheared := entity.Get("MinecraftGoMobSheared"); rawSheared != nil {
		shearedTag, ok := rawSheared.(*nbt.ByteTag)
		if !ok || shearedTag == nil || kind != MobSheep || (shearedTag.Value != 0 && shearedTag.Value != 1) {
			return nil, true, fmt.Errorf("invalid saved sheep sheared state")
		}
		mob.Sheared = shearedTag.Value == 1
	}
	for _, state := range []struct {
		key    string
		target *bool
	}{
		{"MinecraftGoBeeHasNectar", &mob.BeeHasNectar},
		{"MinecraftGoBeeAngry", &mob.BeeAngry},
	} {
		if raw := entity.Get(state.key); raw != nil {
			tag, ok := raw.(*nbt.ByteTag)
			if !ok || tag == nil || kind != MobBee || (tag.Value != 0 && tag.Value != 1) {
				return nil, true, fmt.Errorf("invalid saved bee state %s", state.key)
			}
			*state.target = tag.Value == 1
		}
	}
	if kind == MobBee {
		if raw := entity.Get("MinecraftGoBeeStingDeathTicks"); raw != nil {
			tag, ok := raw.(*nbt.IntTag)
			if !ok || tag == nil || tag.Value < 0 || tag.Value > 1200 {
				return nil, true, fmt.Errorf("invalid saved bee sting death timer")
			}
			mob.BeeStingDeathTicks = tag.Value
		}
		if raw := entity.Get("MinecraftGoBeeNectarTicks"); raw != nil {
			tag, ok := raw.(*nbt.IntTag)
			if !ok || tag == nil || tag.Value < 0 || tag.Value > 1200 {
				return nil, true, fmt.Errorf("invalid saved bee nectar timer")
			}
			mob.BeeNectarTicks = tag.Value
		}
		if raw := entity.Get("MinecraftGoBeeGoalKind"); raw != nil {
			tag, ok := raw.(*nbt.ByteTag)
			if !ok || tag == nil || tag.Value < 0 || tag.Value > 2 {
				return nil, true, fmt.Errorf("invalid saved bee goal kind")
			}
			mob.BeeGoalKind = uint8(tag.Value)
		}
		for _, coordinate := range []struct {
			key    string
			target *int32
		}{
			{"MinecraftGoBeeGoalX", &mob.BeeGoalX},
			{"MinecraftGoBeeGoalY", &mob.BeeGoalY},
			{"MinecraftGoBeeGoalZ", &mob.BeeGoalZ},
		} {
			if raw := entity.Get(coordinate.key); raw != nil {
				tag, ok := raw.(*nbt.IntTag)
				if !ok || tag == nil {
					return nil, true, fmt.Errorf("invalid saved bee goal coordinate %s", coordinate.key)
				}
				*coordinate.target = tag.Value
			}
		}
	}
	if kind == MobRabbit {
		variant, ok := entity.Get("MinecraftGoRabbitVariant").(*nbt.ByteTag)
		if !ok || variant == nil || variant.Value < 0 || RabbitVariant(variant.Value) >= rabbitVariantCount {
			return nil, true, fmt.Errorf("invalid saved rabbit variant")
		}
		mob.RabbitVariant = RabbitVariant(variant.Value)
	}
	if !validMobState(mob) || !finiteMovementDelta(mob.Velocity) || !validPlayerKinematics(mob.Position, mob.Yaw, mob.Pitch) {
		return nil, true, fmt.Errorf("invalid saved mob state")
	}
	return mob, true, nil
}

func (e *Engine) syncMobEntitiesLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.Entities()
	if err != nil {
		return err
	}
	mobs := make([]*MobEntity, 0)
	for _, mob := range e.Mobs {
		if mob != nil && mob.Dimension == dimension && mobBlockPos(mob.Position).ToChunkPos() == chunk.Pos {
			mobs = append(mobs, mob)
		}
	}
	sort.Slice(mobs, func(i, j int) bool { return mobs[i].ID < mobs[j].ID })
	merged := make([]*nbt.CompoundTag, 0, len(entities)+len(mobs))
	for _, entity := range entities {
		if entity.Get("MinecraftGoMobType") == nil {
			merged = append(merged, entity)
		}
	}
	for _, mob := range mobs {
		encoded, err := mobEntityNBT(mob)
		if err != nil {
			return fmt.Errorf("encode mob %d: %w", mob.ID, err)
		}
		merged = append(merged, encoded)
	}
	return chunk.SetEntities(merged)
}

func (e *Engine) restoreMobsFromChunkLocked(dimension int, chunk *world.Chunk) error {
	if chunk == nil {
		return nil
	}
	entities, err := chunk.Entities()
	if err != nil {
		return err
	}
	var restored []*MobEntity
	seen := make(map[int32]struct{})
	nextID := e.nextMobID
	for _, entity := range entities {
		mob, isMob, err := parseMobEntity(entity, dimension)
		if err != nil {
			return fmt.Errorf("invalid mob entity in chunk %v: %w", chunk.Pos, err)
		}
		if !isMob {
			continue
		}
		if mobBlockPos(mob.Position).ToChunkPos() != chunk.Pos {
			return fmt.Errorf("mob %d position is outside chunk %v", mob.ID, chunk.Pos)
		}
		if _, duplicate := seen[mob.ID]; duplicate || e.Mobs[mob.ID] != nil {
			return fmt.Errorf("duplicate mob runtime ID %d", mob.ID)
		}
		seen[mob.ID] = struct{}{}
		if mob.ID >= nextID {
			if mob.ID == math.MaxInt32 {
				return fmt.Errorf("mob runtime ID space exhausted")
			}
			nextID = mob.ID + 1
		}
		restored = append(restored, mob)
	}
	for _, mob := range restored {
		e.Mobs[mob.ID] = mob
	}
	e.nextMobID = nextID
	return nil
}

func (e *Engine) markMobChunksDirtyLocked() {
	for _, mob := range e.Mobs {
		if mob != nil {
			e.markMobChunkDirtyLocked(mob.Dimension, mob.Position)
		}
	}
}

func (e *Engine) markMobChunkDirtyLocked(dimension int, position Vec3) {
	if dimension < 0 || dimension >= len(e.DimensionWorlds) {
		return
	}
	if !validPlayerKinematics(position, 0, 0) {
		return
	}
	block := mobBlockPos(position)
	if chunk := e.DimensionWorlds[dimension][block.ToChunkPos()]; chunk != nil {
		chunk.IsDirty = true
		chunk.Revision++
	}
}
