package sim

import (
	"math"
	"time"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world"
)

// MobType categorizes Minecraft entities.
type MobType int

type RabbitVariant uint8

const (
	RabbitBrown RabbitVariant = iota
	RabbitWhite
	RabbitBlack
	RabbitGold
	RabbitSalt
	RabbitWhiteSplotched
	RabbitToast
	rabbitVariantCount
)

const rabbitNaturalVariantCount = int(RabbitToast)

const (
	MobZombie MobType = iota
	MobSkeleton
	MobCreeper
	MobCow
	MobPig
	MobSheep
	MobChicken
	MobEnderman
	MobSpider
	MobRabbit
	MobBat
	MobTurtle
	MobSilverfish
	MobStray
	MobHusk
	MobZombieVillager
	MobCaveSpider
	MobMooshroom
	MobSlime
	MobBee
	MobArmorStand
	MobFrostbite
	MobSulfurCube
)

func (m MobType) String() string {
	switch m {
	case MobZombie:
		return "Zombie"
	case MobSkeleton:
		return "Skeleton"
	case MobCreeper:
		return "Creeper"
	case MobCow:
		return "Cow"
	case MobPig:
		return "Pig"
	case MobSheep:
		return "Sheep"
	case MobChicken:
		return "Chicken"
	case MobEnderman:
		return "Enderman"
	case MobSpider:
		return "Spider"
	case MobRabbit:
		return "Rabbit"
	case MobBat:
		return "Bat"
	case MobTurtle:
		return "Turtle"
	case MobSilverfish:
		return "Silverfish"
	case MobStray:
		return "Stray"
	case MobHusk:
		return "Husk"
	case MobZombieVillager:
		return "Zombie Villager"
	case MobCaveSpider:
		return "Cave Spider"
	case MobMooshroom:
		return "Mooshroom"
	case MobSlime:
		return "Slime"
	case MobBee:
		return "Bee"
	case MobArmorStand:
		return "Armor Stand"
	case MobFrostbite:
		return "Frostbite"
	case MobSulfurCube:
		return "Sulfur Cube"
	default:
		return "Unknown"
	}
}

func validMobEffects(mob *MobEntity) bool {
	if mob == nil || mob.EffectCount < 0 || mob.EffectCount > len(mob.ActiveEffects) {
		return false
	}
	seen := make(map[string]struct{}, mob.EffectCount)
	for i := 0; i < mob.EffectCount; i++ {
		effect := mob.ActiveEffects[i]
		if effect.ID == "" || effect.DurationTicks <= 0 || effect.DurationTicks > 96000 || effect.Amplifier < 0 || effect.Amplifier > 255 {
			return false
		}
		if _, ok := seen[effect.ID]; ok {
			return false
		}
		seen[effect.ID] = struct{}{}
	}
	for i := mob.EffectCount; i < len(mob.ActiveEffects); i++ {
		if mob.ActiveEffects[i] != (world.PlayerStatusEffect{}) {
			return false
		}
	}
	return true
}

func mobEffectIndex(mob *MobEntity, id string) int {
	if mob == nil || id == "" {
		return -1
	}
	for index := 0; index < mob.EffectCount && index < len(mob.ActiveEffects); index++ {
		if effect := mob.ActiveEffects[index]; effect.ID == id && effect.DurationTicks > 0 {
			return index
		}
	}
	return -1
}

func (m *MobEntity) addStatusEffect(effect inventory.FoodStatusEffect) {
	if m == nil || effect.ID == "" || effect.DurationTicks <= 0 || effect.DurationTicks > 96000 || effect.Amplifier < 0 || effect.Amplifier > 255 {
		return
	}
	for i := 0; i < m.EffectCount; i++ {
		current := m.ActiveEffects[i]
		if current.ID != effect.ID {
			continue
		}
		if effect.Amplifier > current.Amplifier || (effect.Amplifier == current.Amplifier && effect.DurationTicks > current.DurationTicks) {
			m.ActiveEffects[i] = world.PlayerStatusEffect{ID: effect.ID, DurationTicks: effect.DurationTicks, Amplifier: effect.Amplifier}
		}
		return
	}
	if m.EffectCount < len(m.ActiveEffects) {
		m.ActiveEffects[m.EffectCount] = world.PlayerStatusEffect{ID: effect.ID, DurationTicks: effect.DurationTicks, Amplifier: effect.Amplifier}
		m.EffectCount++
	}
}

func (m *MobEntity) tickStatusEffects(engine *Engine) bool {
	for i := 0; i < m.EffectCount; {
		effect := &m.ActiveEffects[i]
		effect.DurationTicks--
		interval := 0
		switch effect.ID {
		case inventory.EffectPoison:
			interval = max(1, 25>>min(8, effect.Amplifier))
			if effect.DurationTicks > 0 && effect.DurationTicks%interval == 0 && m.Health > 1 {
				if engine.damageMobDuringTick(m, min(float32(1), m.Health-1)) {
					return true
				}
			}
		case inventory.EffectWither:
			interval = max(1, 40>>min(8, effect.Amplifier))
			if effect.DurationTicks > 0 && effect.DurationTicks%interval == 0 && engine.damageMobDuringTick(m, 1) {
				return true
			}
		case inventory.EffectRegeneration:
			interval = max(1, 50>>min(8, effect.Amplifier))
			if effect.DurationTicks > 0 && effect.DurationTicks%interval == 0 && m.Health < m.MaxHealth {
				m.Health = min(m.MaxHealth, m.Health+1)
			}
		}
		if effect.DurationTicks <= 0 {
			copy(m.ActiveEffects[i:], m.ActiveEffects[i+1:m.EffectCount])
			m.EffectCount--
			m.ActiveEffects[m.EffectCount] = world.PlayerStatusEffect{}
			continue
		}
		i++
	}
	return false
}

func mobIsUndead(mobType MobType) bool {
	switch mobType {
	case MobZombie, MobSkeleton, MobStray, MobHusk, MobZombieVillager:
		return true
	default:
		return false
	}
}

// MobEntity represents an active biological entity in the simulation.
type MobEntity struct {
	ID             int32
	Dimension      int
	Type           MobType
	RabbitVariant  RabbitVariant
	Position       Vec3
	Velocity       Vec3
	Yaw            float32
	Pitch          float32
	Health         float32
	MaxHealth      float32
	ActiveEffects  [world.MaxActiveStatusEffects]world.PlayerStatusEffect
	EffectCount    int
	TargetPlayerID int32
	AttackCooldown int
	HopCooldown    int
	IsHanging      bool
	BatTargetY     float64
	FuseTicks      int // Creeper ignition timer
	IsAlive        bool

	// Dynamic authentic AI & Animation states
	WalkDistance           float64 // Continuous walking distance for leg-swing animations
	IsMoving               bool
	WanderTicks            int       // Countdown for current wander or idle action
	IsIdle                 bool      // Idle/grazing vs active walking
	TargetYaw              float32   // Target heading towards which animal smoothly steers
	HurtTime               int       // Authentic Minecraft hurt flash timer in ticks (10 ticks = 0.5s)
	LastHurtTime           time.Time // Real-time timestamp of damage to guarantee flash duration resets
	BurningTicks           int       // Daylight / fire burning tick counter
	IsAggro                bool      // Hostile aggro state (e.g. Enderman stared at)
	TeleportTimer          int       // Enderman teleport cooldown
	WitherEffectTicks      int       // Remaining ticks for wither-rose contact damage
	GlowingTicks           int       // Remaining spectral-arrow glowing effect ticks
	FreezingEffectTicks    int
	FreezingTicks          int
	FreezingDamageTicks    int
	IsBaby                 bool
	AgeTicks               int32 // Negative ticks remaining before an ageable baby becomes an adult
	AgeLocked              bool  // Golden dandelion prevents AgeTicks from advancing
	LoveTicks              int32 // Ticks remaining in the breeding-ready state
	LovePlayerID           int32 // Player who last fed this mob
	BreedingCooldown       int32 // Ticks until this adult may breed again
	EggLayTicks            int32 // Ticks until an adult chicken lays its next egg
	Sheared                bool  // Whether a sheep has been shorn and needs to eat grass
	SlimeSize              int32 // Slime edge length in vanilla entity size units
	SulfurCubeSize         int32 // Sulfur Cube size: one small unit or two for the default large cube.
	IceBallAmmo            int32 // Ice balls currently carried by a Frostbite.
	UnderwaterTicks        int32 // Consecutive head-underwater ticks before zombification begins.
	WaterConversionTicks   int32 // Elapsed ticks after underwater conversion has begun.
	WaterConversionStarted bool
	BeeHasNectar           bool
	BeeAngry               bool
	BeeNectarTicks         int32
	BeeStingDeathTicks     int32 // Ticks remaining before a bee dies after stinging.
	BeeGoalKind            uint8 // 0 none, 1 flower, 2 bee nest/beehive
	BeeGoalX               int32
	BeeGoalY               int32
	BeeGoalZ               int32
}

// IsHurt returns whether the mob is currently in the authentic 0.5s hurt flash window.
// Guaranteed to return false and reset HurtTime once 500ms has elapsed.
func (m *MobEntity) IsHurt() bool {
	if m.HurtTime <= 0 {
		return false
	}
	if !m.LastHurtTime.IsZero() && time.Since(m.LastHurtTime) > 500*time.Millisecond {
		m.HurtTime = 0
		return false
	}
	return true
}

// mobDamageAfterResistance applies the vanilla 20% damage reduction per
// Resistance level. Damage-over-time effects such as poison and wither do not
// use this helper because those damage types bypass Resistance.
func mobDamageAfterResistance(mob *MobEntity, damage float32) float32 {
	if mob == nil || damage <= 0 {
		return damage
	}
	for i := 0; i < mob.EffectCount && i < len(mob.ActiveEffects); i++ {
		effect := mob.ActiveEffects[i]
		if effect.ID != inventory.EffectResistance || effect.DurationTicks <= 0 || effect.Amplifier < 0 {
			continue
		}
		reduction := min(1.0, 0.2*float64(effect.Amplifier+1))
		return damage * float32(1-reduction)
	}
	return damage
}

func mobHasFireResistance(mob *MobEntity) bool {
	if mob == nil {
		return false
	}
	for i := 0; i < mob.EffectCount && i < len(mob.ActiveEffects); i++ {
		effect := mob.ActiveEffects[i]
		if effect.ID == inventory.EffectFireResistance && effect.DurationTicks > 0 {
			return true
		}
	}
	return false
}

// NewMobEntity creates an initialized mob.
func NewMobEntity(id int32, mobType MobType, pos Vec3) *MobEntity {
	maxHP := float32(20.0)
	if mobType == MobCow || mobType == MobPig || mobType == MobMooshroom {
		maxHP = 10.0
	} else if mobType == MobSheep {
		maxHP = 8.0
	} else if mobType == MobChicken {
		maxHP = 4.0
	} else if mobType == MobEnderman {
		maxHP = 40.0
	} else if mobType == MobSpider {
		maxHP = 16.0
	} else if mobType == MobCaveSpider {
		maxHP = 12.0
	} else if mobType == MobSlime {
		maxHP = 16.0
	} else if mobType == MobSulfurCube {
		maxHP = 8.0
	} else if mobType == MobBee {
		maxHP = 10.0
	} else if mobType == MobRabbit {
		maxHP = 3.0
	} else if mobType == MobBat {
		maxHP = 6.0
	} else if mobType == MobTurtle {
		maxHP = 30.0
	} else if mobType == MobSilverfish {
		maxHP = 8.0
	}
	variant := RabbitBrown
	if mobType == MobRabbit {
		variant = rabbitVariantForID(id)
	}
	var slimeSize int32
	var sulfurCubeSize int32
	wanderTicks := 20 + int(id*11)%40
	if mobType == MobSlime {
		slimeSize = 4
		wanderTicks = 0
	}
	if mobType == MobSulfurCube {
		sulfurCubeSize = 2
		wanderTicks = 0
	}
	var eggLayTicks int32
	if mobType == MobChicken {
		eggLayTicks = chickenEggLayInterval(id)
	}
	return &MobEntity{
		ID:             id,
		Type:           mobType,
		RabbitVariant:  variant,
		Position:       pos,
		Health:         maxHP,
		MaxHealth:      maxHP,
		IsAlive:        true,
		IsIdle:         true,
		WanderTicks:    wanderTicks,
		BatTargetY:     pos.Y + 1.5,
		EggLayTicks:    eggLayTicks,
		SlimeSize:      slimeSize,
		SulfurCubeSize: sulfurCubeSize,
	}
}

// chickenEggLayInterval returns a stable per-chicken starting interval in the
// vanilla 5-10 minute range (20 ticks per second). Stable initialization keeps
// entity creation deterministic while allowing chickens to have staggered timers.
func chickenEggLayInterval(id int32) int32 {
	if id <= 0 {
		return 6000
	}
	return chickenEggLayIntervalFromSeed(uint32(id))
}

func chickenEggLayIntervalFromSeed(seed uint32) int32 {
	value := seed + 0x9e3779b9
	value ^= value >> 16
	value *= 0x7feb352d
	value ^= value >> 15
	value *= 0x846ca68b
	value ^= value >> 16
	return 6000 + int32(value%6001)
}

func rabbitVariantForID(id int32) RabbitVariant {
	value := uint32(id) + 0x9e3779b9
	value ^= value >> 16
	value *= 0x7feb352d
	value ^= value >> 15
	value *= 0x846ca68b
	value ^= value >> 16
	return RabbitVariant(value % uint32(rabbitNaturalVariantCount))
}

// horizontalDirection returns a unit X/Z vector, or zero when two entities
// have the same horizontal position. Mob AI can legitimately observe an exact
// overlap (for example after a spawn egg is used against a player); dividing
// by the 3D distance in that case used to inject NaNs into velocity and make
// the entity get discarded by the simulation state validator.
func horizontalDirection(dx, dz float64) (float64, float64) {
	length := math.Hypot(dx, dz)
	if length < 1e-9 || math.IsNaN(length) || math.IsInf(length, 0) {
		return 0, 0
	}
	return dx / length, dz / length
}

// TickMob processes one simulation tick (20 TPS) for mob AI and movement.
func (m *MobEntity) TickMob(engine *Engine) {
	m.tickMobWithBlockReader(engine, engine.GetBlock)
}

func (m *MobEntity) tickMobWithBlockReader(engine *Engine, getBlock func(int32, int32, int32) int32) {
	m.tickMobWithBreedingTarget(engine, getBlock, nil)
}

func (m *MobEntity) tickMobWithBreedingTarget(engine *Engine, getBlock func(int32, int32, int32) int32, breedingTarget *Vec3) {
	if !m.IsAlive {
		return
	}
	if m.GlowingTicks > 0 {
		m.GlowingTicks--
	}
	if m.tickStatusEffects(engine) {
		return
	}
	if m.Type == MobArmorStand {
		m.Velocity = Vec3{}
		m.IsMoving = false
		return
	}
	if !mobImmuneToFreezing(m.Type) && entityTouchesPowderSnow(m.Position, 0.6, 1.8, getBlock) {
		m.FreezingEffectTicks = max(m.FreezingEffectTicks, 2)
	}
	if m.tickFreezingEffect(engine, getBlock) {
		return
	}
	if m.IsBaby && mobCanAge(m.Type) && !m.AgeLocked {
		if m.AgeTicks < 0 {
			m.AgeTicks++
		}
		if m.AgeTicks >= 0 {
			m.AgeTicks = 0
			m.IsBaby = false
			if m.Type == MobChicken {
				m.EggLayTicks = chickenEggLayInterval(m.ID)
			}
		}
	}
	if m.Type == MobChicken && !m.IsBaby {
		if m.EggLayTicks > 0 {
			m.EggLayTicks--
		}
		if m.EggLayTicks == 0 {
			if engine.SpawnItemDropWithDelay(inventory.ItemEgg, 1, m.Position.Add(Vec3{Y: 0.35}), Vec3{Y: 0.12}, 0.3) != nil {
				m.EggLayTicks = chickenEggLayIntervalFromSeed(uint32(m.ID) ^ uint32(engine.TickCount) ^ uint32(uint64(engine.TickCount)>>32))
			} else {
				// Preserve the egg if the world cannot accept the drop this tick.
				m.EggLayTicks = 1
			}
		}
	}

	if m.AttackCooldown > 0 {
		m.AttackCooldown--
	}
	if m.HurtTime > 0 {
		m.HurtTime--
	}
	if m.TeleportTimer > 0 {
		m.TeleportTimer--
	}
	if m.Type == MobFrostbite && tickFrostbiteWaterConversion(m, getBlock) {
		return
	}
	if m.HopCooldown > 0 {
		m.HopCooldown--
	}
	if m.LoveTicks > 0 {
		m.LoveTicks--
		if m.LoveTicks == 0 {
			m.LovePlayerID = 0
		}
	}
	if m.BreedingCooldown > 0 {
		m.BreedingCooldown--
	}
	if m.Type != MobZombie && m.Type != MobHusk && m.Type != MobZombieVillager && m.Type != MobSkeleton && m.Type != MobStray {
		if m.WitherEffectTicks == 0 && mobTouchesWitherRose(engine, m, getBlock) {
			m.WitherEffectTicks = 41
		}
		if m.WitherEffectTicks > 0 {
			m.WitherEffectTicks--
			if m.WitherEffectTicks == 40 && engine.damageMobDuringTick(m, 1) {
				return
			}
		}
	}

	// Daylight burning for undead (Zombie, Skeleton and Stray).
	if (m.Type == MobZombie || m.Type == MobSkeleton || m.Type == MobStray || m.Type == MobZombieVillager || m.Type == MobFrostbite) && engine.WorldTime >= 0 && engine.WorldTime <= 12000 {
		footX := int32(math.Floor(m.Position.X))
		footY := int32(math.Floor(m.Position.Y))
		footZ := int32(math.Floor(m.Position.Z))
		underSky := true
		for y := footY + 2; y <= footY+30; y++ {
			if IsSolidBlock(getBlock(footX, y, footZ)) {
				underSky = false
				break
			}
		}
		inLiquid := inventory.IsWaterBlock(getBlock(footX, footY, footZ))
		if underSky && !inLiquid && !mobHasFireResistance(m) {
			m.BurningTicks = 20
			if engine.TickCount%20 == 0 {
				m.Health -= 1.0
				if m.Health <= 0 {
					m.Health = 0
					m.IsAlive = false
					drops := engine.mobDeathDrops(m)
					for _, stack := range drops {
						engine.SpawnItemDropWithDelay(stack.ItemID, stack.Count, m.Position.Add(Vec3{X: 0, Y: 0.5, Z: 0}), Vec3{X: 0, Y: 0.15, Z: 0}, 0.2)
					}
					return
				}
			}
		}
	}

	// Bats control vertical velocity directly; applying ground gravity makes
	// them fall before their flight AI can keep them airborne.
	if m.Type != MobBat && m.Type != MobBee {
		footX := int32(math.Floor(m.Position.X))
		footY := int32(math.Floor(m.Position.Y - 0.1))
		footZ := int32(math.Floor(m.Position.Z))
		onGround := getBlock(footX, footY, footZ) != 0 || m.Position.Y <= 64.0
		if !onGround {
			m.Velocity.Y -= 0.08 // Minecraft gravity
			if m.Velocity.Y < -3.92 {
				m.Velocity.Y = -3.92
			}
		} else if m.Velocity.Y < 0 {
			m.Velocity.Y = 0
		}
	}

	// 2. AI Target Acquisition (Find closest player within 16 blocks)
	var closestPlayer *PlayerEntity
	closestDistSq := 16.0 * 16.0

	players := engine.GetPlayerList()
	foodTarget := passiveFoodTarget(m, players)
	rememberedTargetFound := false
	for i := range players {
		p := &players[i]
		if !p.IsAlive || p.GameMode == 1 || p.GameMode == 3 {
			continue
		}
		if engine.Difficulty == 0 && (m.Type == MobZombie || m.Type == MobHusk || m.Type == MobZombieVillager || m.Type == MobFrostbite || m.Type == MobSkeleton || m.Type == MobStray || m.Type == MobCreeper || m.Type == MobEnderman || m.Type == MobSpider || m.Type == MobCaveSpider || m.Type == MobSilverfish || m.Type == MobSlime) {
			continue
		}
		dx := p.Position.X - m.Position.X
		dy := p.Position.Y - m.Position.Y
		dz := p.Position.Z - m.Position.Z
		distSq := dx*dx + dy*dy + dz*dz
		invisible := activeEffectIndex(p, inventory.EffectInvisibility) >= 0
		maxRange := 16.0
		if invisible {
			if m.TargetPlayerID == p.ID {
				// Once detected, mobs keep following an invisible player until
				// that player leaves the ordinary follow range.
			} else {
				armorPieces := 0
				if p.Inventory != nil {
					for _, armor := range p.Inventory.Armor {
						if !armor.IsEmpty() {
							armorPieces++
						}
					}
				}
				detectionFactor := 0.07
				if armorPieces > 0 {
					detectionFactor = 0.175 * float64(armorPieces)
				}
				if p.Sneaking {
					detectionFactor *= 0.8
				}
				maxRange = math.Max(2, 16*detectionFactor)
			}
		}
		if m.TargetPlayerID == p.ID && distSq <= 16.0*16.0 {
			rememberedTargetFound = true
		}
		if distSq <= maxRange*maxRange && distSq < closestDistSq {
			closestDistSq = distSq
			closestPlayer = p
			if invisible {
				m.TargetPlayerID = p.ID
				rememberedTargetFound = true
			}
		}
	}
	if m.TargetPlayerID != 0 && !rememberedTargetFound {
		m.TargetPlayerID = 0
	}

	// 3. AI Behavior Dispatch
	switch m.Type {
	case MobZombie, MobHusk, MobZombieVillager, MobFrostbite:
		m.tickZombieAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock)
	case MobSkeleton, MobStray:
		m.tickSkeletonAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock)
	case MobCreeper:
		m.tickCreeperAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock)
	case MobSlime, MobSulfurCube:
		m.tickSlimeAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock)
	case MobEnderman:
		m.tickEndermanAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock)
	case MobSpider, MobCaveSpider:
		m.tickSpiderAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock)
	case MobSilverfish:
		if m.tickSilverfishAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock) {
			return
		}
	case MobBat:
		m.tickBatAI(engine, getBlock)
	case MobBee:
		m.tickBeeAI(engine, closestPlayer, math.Sqrt(closestDistSq), getBlock, breedingTarget)
	case MobCow, MobPig, MobMooshroom, MobSheep, MobChicken, MobRabbit, MobTurtle:
		m.tickPassiveAI(engine, getBlock, breedingTarget, foodTarget)
	}
	if m.FreezingEffectTicks > 0 && !mobImmuneToFreezing(m.Type) {
		freezeScale := 1 - .5*float64(min(140, max(0, m.FreezingTicks)))/140
		m.Velocity.X *= freezeScale
		m.Velocity.Z *= freezeScale
	}

	// 4. Apply velocity with voxel collision resolution so mobs don't clip into terrain or freeze
	radius, height := mobMovementDimensionsForMob(m)
	if m.IsBaby {
		radius *= 0.5
		height *= 0.5
	}
	webScale := 0.25
	verticalWebScale := 0.05
	if mobEffectIndex(m, inventory.EffectWeaving) >= 0 {
		webScale = 0.5
		verticalWebScale = 0.5
	}
	m.Velocity, _ = movementThroughCobwebWithScale(m.Position, m.Velocity, radius, height, getBlock, webScale, verticalWebScale)
	m.Velocity, _ = movementOnHoneyBlock(m.Position, m.Velocity, radius, height, getBlock)
	footX := int32(math.Floor(m.Position.X))
	footY := int32(math.Floor(m.Position.Y - 0.1))
	footZ := int32(math.Floor(m.Position.Z))
	wasOnGround := getBlock(footX, footY, footZ) != 0 || m.Position.Y <= 64.0
	movingDown := m.Velocity.Y < 0
	previousPosition := m.Position
	resPos, ground, _ := ResolveMovementCollisionForBlocks(m.Position, m.Velocity, getBlock)
	m.Position = resPos
	if ground && resPos != previousPosition {
		engine.tiltBigDripleafForEntityMove(previousPosition, resPos, radius)
	}
	if m.Type == MobBat && m.IsHanging {
		m.Velocity = Vec3{}
		return
	}
	if ground {
		m.Velocity.Y = 0
	}
	if (ground || wasOnGround) && m.Type != MobTurtle {
		trampleChance := uint64(100)
		if !wasOnGround && movingDown && ground {
			trampleChance = 3
		}
		engine.trampleTurtleEggsAt(m.Position, radius, trampleChance)
	}
	m.Velocity.X *= 0.546 // Air / ground drag
	m.Velocity.Z *= 0.546
}

func tickFrostbiteWaterConversion(m *MobEntity, getBlock func(int32, int32, int32) int32) bool {
	if m == nil || m.Type != MobFrostbite || getBlock == nil {
		return false
	}
	if m.WaterConversionStarted {
		m.WaterConversionTicks++
		if m.WaterConversionTicks >= 300 {
			m.Type = MobZombie
			m.IceBallAmmo = 0
			m.UnderwaterTicks = 0
			m.WaterConversionTicks = 0
			m.WaterConversionStarted = false
			m.AttackCooldown = 0
			return true
		}
		return false
	}
	headX := int32(math.Floor(m.Position.X))
	headY := int32(math.Floor(m.Position.Y + 1.5))
	headZ := int32(math.Floor(m.Position.Z))
	if inventory.IsWaterBlock(getBlock(headX, headY, headZ)) {
		if m.UnderwaterTicks < 1200 {
			m.UnderwaterTicks++
			if m.UnderwaterTicks >= 1200 {
				m.WaterConversionStarted = true
				m.WaterConversionTicks = 0
			}
		}
	} else {
		m.UnderwaterTicks = 0
	}
	return false
}

func mobImmuneToFreezing(mobType MobType) bool {
	switch mobType {
	case MobZombie, MobHusk, MobSkeleton, MobStray, MobArmorStand, MobFrostbite:
		return true
	default:
		return false
	}
}

// tickFreezingEffect advances the mob freeze meter and periodic damage. It
// returns true when the mob dies and should stop its normal AI update.
func (m *MobEntity) tickFreezingEffect(engine *Engine, getBlock func(int32, int32, int32) int32) bool {
	if m == nil || engine == nil || mobImmuneToFreezing(m.Type) {
		return false
	}
	if m.FreezingEffectTicks > 0 {
		m.FreezingEffectTicks--
		if entityTouchesLava(m.Position, 0.6, 1.8, getBlock) {
			m.FreezingTicks = max(0, m.FreezingTicks-2)
			m.FreezingDamageTicks = 0
		} else if m.FreezingTicks < 140 {
			m.FreezingTicks++
			m.FreezingDamageTicks = 0
		} else {
			m.FreezingDamageTicks++
			if m.FreezingDamageTicks >= 40 {
				m.FreezingDamageTicks = 0
				if engine.damageMobDuringTickWithResistance(m, 1.5, true) {
					return true
				}
			}
		}
	} else {
		m.FreezingTicks = max(0, m.FreezingTicks-2)
		m.FreezingDamageTicks = 0
	}
	return false
}

func mobCanAge(mobType MobType) bool {
	switch mobType {
	case MobCow, MobPig, MobMooshroom, MobSheep, MobChicken, MobRabbit, MobTurtle, MobBee:
		return true
	default:
		return false
	}
}

// tickBeeAI handles bee flight, nearby flower visits, nectar returns to nests,
// and neutral-mob retaliation after the player harvests without smoke.
func (m *MobEntity) tickBeeAI(engine *Engine, player *PlayerEntity, distance float64, getBlock func(int32, int32, int32) int32, breedingTarget ...*Vec3) {
	if m.BeeStingDeathTicks > 0 {
		m.BeeStingDeathTicks--
		if m.BeeStingDeathTicks == 0 {
			m.Health = 0
			m.IsAlive = false
			if engine != nil {
				engine.applyMobDeathWorldEffects(m)
			}
			return
		}
	}
	if m.BeeAngry && player != nil && distance <= 16 {
		dx, dz := player.Position.X-m.Position.X, player.Position.Z-m.Position.Z
		dirX, dirZ := horizontalDirection(dx, dz)
		m.Yaw = float32(math.Atan2(-dx, dz) * 180 / math.Pi)
		m.Velocity.X, m.Velocity.Z = dirX*0.11, dirZ*0.11
		targetY := player.Position.Y + 0.8
		m.Velocity.Y = (targetY - m.Position.Y) * 0.08
		if m.Velocity.Y > 0.08 {
			m.Velocity.Y = 0.08
		}
		if m.Velocity.Y < -0.08 {
			m.Velocity.Y = -0.08
		}
		m.IsMoving = true
		m.IsIdle = false
		m.WalkDistance += 0.11
		if distance <= 1.25 && m.AttackCooldown <= 0 {
			var poison *inventory.FoodStatusEffect
			if engine != nil && engine.Difficulty >= 1 {
				duration := 200
				if engine.Difficulty == 3 {
					duration = 400
				}
				poison = &inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: duration}
			}
			if engine != nil {
				engine.DamagePlayerFromWithEffect(player.ID, 2, "bee", m.Position, poison)
			}
			m.BeeAngry = false
			m.BeeHasNectar = false
			m.BeeNectarTicks = 0
			m.BeeStingDeathTicks = 1200 // Bees die 60 seconds after stinging (20 ticks/second).
			m.clearBeeGoal()
			m.AttackCooldown = 40
		}
		return
	}
	if m.BeeNectarTicks > 0 {
		m.BeeNectarTicks--
	}
	if m.BeeHasNectar && engine != nil && engine.TickCount%10 == int64(uint32(m.ID)%10) {
		engine.pollinateCropNearBee(m.Position)
	}
	if m.BeeGoalKind != 0 {
		goalBlock := getBlock(m.BeeGoalX, m.BeeGoalY, m.BeeGoalZ)
		validGoal := m.BeeGoalKind == 1 && isBeeFlower(goalBlock)
		if m.BeeGoalKind == 2 {
			_, _, honey, isHive := inventory.BeeHiveStateProperties(goalBlock)
			validGoal = isHive && honey < 5
		}
		if !validGoal {
			m.clearBeeGoal()
		}
	}
	if m.LoveTicks > 0 && len(breedingTarget) > 0 && breedingTarget[0] != nil {
		target := *breedingTarget[0]
		dx, dy, dz := target.X-m.Position.X, target.Y-m.Position.Y, target.Z-m.Position.Z
		m.TargetYaw = float32(math.Atan2(dx, dz) * 180 / math.Pi)
		dirX, dirZ := horizontalDirection(dx, dz)
		m.Yaw = m.TargetYaw
		m.Velocity.X, m.Velocity.Z = dirX*0.06, dirZ*0.06
		m.Velocity.Y = math.Max(-0.08, math.Min(0.08, dy*0.08))
		m.IsIdle = false
		m.IsMoving = true
		m.WalkDistance += 0.06
		return
	}
	if m.BeeGoalKind == 0 && engine != nil && m.BeeNectarTicks == 0 && engine.TickCount%20 == int64(uint32(m.ID)%20) {
		m.findBeeForageGoal(getBlock)
	}
	if m.BeeGoalKind != 0 {
		goal := Vec3{X: float64(m.BeeGoalX) + 0.5, Y: float64(m.BeeGoalY) + 0.5, Z: float64(m.BeeGoalZ) + 0.5}
		dx, dy, dz := goal.X-m.Position.X, goal.Y-m.Position.Y, goal.Z-m.Position.Z
		goalDistance := math.Sqrt(dx*dx + dy*dy + dz*dz)
		if goalDistance <= 1.35 {
			if m.BeeGoalKind == 1 {
				m.BeeHasNectar = true
				m.BeeNectarTicks = 200
			} else if m.BeeGoalKind == 2 && engine != nil {
				itemID, facing, honey, ok := inventory.BeeHiveStateProperties(getBlock(m.BeeGoalX, m.BeeGoalY, m.BeeGoalZ))
				if ok && honey < 5 {
					if engine.SetBlockChecked(m.BeeGoalX, m.BeeGoalY, m.BeeGoalZ, inventory.BeeHiveBlockState(itemID, facing, honey+1)) {
						m.BeeHasNectar = false
						m.BeeNectarTicks = 0
					} else {
						return
					}
				}
			}
			m.clearBeeGoal()
			m.IsIdle = true
			m.IsMoving = false
			m.Velocity = Vec3{}
			return
		}
		m.TargetYaw = float32(math.Atan2(dx, dz) * 180 / math.Pi)
		dirX, dirZ := horizontalDirection(dx, dz)
		m.Yaw = m.TargetYaw
		m.Velocity.X, m.Velocity.Z = dirX*0.06, dirZ*0.06
		m.Velocity.Y = math.Max(-0.08, math.Min(0.08, dy*0.08))
		m.IsIdle = false
		m.IsMoving = true
		m.WalkDistance += 0.06
		return
	}
	if m.WanderTicks <= 0 {
		m.IsIdle = !m.IsIdle
		if m.IsIdle {
			m.WanderTicks = 30 + int(m.ID*17)%50
			m.IsMoving = false
			m.Velocity.X, m.Velocity.Z = 0, 0
		} else {
			m.WanderTicks = 45 + int(m.ID*31)%65
			m.IsMoving = true
			m.TargetYaw = float32((int(m.ID*47) + int(time.Now().UnixNano()%360)) % 360)
			m.BatTargetY = m.Position.Y + float64(int(m.ID%5)-2)*0.35
		}
	} else {
		m.WanderTicks--
	}
	if m.IsIdle {
		m.Velocity.X *= 0.8
		m.Velocity.Z *= 0.8
		m.Velocity.Y = (m.BatTargetY - m.Position.Y) * 0.08
		if m.Velocity.Y > 0.08 {
			m.Velocity.Y = 0.08
		}
		if m.Velocity.Y < -0.08 {
			m.Velocity.Y = -0.08
		}
		return
	}
	diffYaw := m.TargetYaw - m.Yaw
	for diffYaw < -180 {
		diffYaw += 360
	}
	for diffYaw > 180 {
		diffYaw -= 360
	}
	if diffYaw > 8 {
		m.Yaw += 8
	} else if diffYaw < -8 {
		m.Yaw -= 8
	} else {
		m.Yaw = m.TargetYaw
	}
	rad := float64(m.Yaw) * math.Pi / 180
	m.Velocity.X = math.Sin(rad) * 0.035
	m.Velocity.Z = math.Cos(rad) * 0.035
	m.Velocity.Y = (m.BatTargetY - m.Position.Y) * 0.08
	if m.Velocity.Y > 0.08 {
		m.Velocity.Y = 0.08
	}
	if m.Velocity.Y < -0.08 {
		m.Velocity.Y = -0.08
	}
	m.WalkDistance += 0.035
	m.IsMoving = true
	if getBlock != nil {
		frontX := int32(math.Floor(m.Position.X + m.Velocity.X*8))
		frontZ := int32(math.Floor(m.Position.Z + m.Velocity.Z*8))
		feetY := int32(math.Floor(m.Position.Y))
		if IsSolidBlock(getBlock(frontX, feetY, frontZ)) || IsSolidBlock(getBlock(frontX, feetY+1, frontZ)) {
			m.TargetYaw = float32(math.Mod(float64(m.TargetYaw)+150, 360))
			m.BatTargetY = m.Position.Y + 1.0
		}
	}
}

func (m *MobEntity) clearBeeGoal() {
	m.BeeGoalKind = 0
	m.BeeGoalX, m.BeeGoalY, m.BeeGoalZ = 0, 0, 0
}

func isBeeFlower(state int32) bool {
	return state == inventory.ItemCactusFlower || state == inventory.ItemDandelion || state == inventory.ItemPoppy ||
		state == inventory.ItemWitherRose || state == inventory.ItemTorchflower || state == inventory.ItemClosedEyeblossom ||
		state == inventory.ItemOpenEyeblossom || state == inventory.ItemPinkPetals || state == inventory.ItemWildflowers ||
		state >= inventory.FirstSmallFlower && state <= inventory.LastSmallFlower ||
		state >= inventory.FirstTallFlower && state <= inventory.LastTallFlower
}

func (m *MobEntity) findBeeForageGoal(getBlock func(int32, int32, int32) int32) {
	if m == nil || getBlock == nil {
		return
	}
	centerX, centerY, centerZ := int32(math.Floor(m.Position.X)), int32(math.Floor(m.Position.Y)), int32(math.Floor(m.Position.Z))
	bestDistance := math.MaxFloat64
	for y := centerY - 3; y <= centerY+3; y++ {
		for z := centerZ - 8; z <= centerZ+8; z++ {
			for x := centerX - 8; x <= centerX+8; x++ {
				state := getBlock(x, y, z)
				kind := uint8(0)
				if m.BeeHasNectar && m.BeeNectarTicks == 0 {
					_, _, honey, ok := inventory.BeeHiveStateProperties(state)
					if ok && honey < 5 {
						kind = 2
					}
				} else if !m.BeeHasNectar && isBeeFlower(state) {
					kind = 1
				}
				if kind == 0 {
					continue
				}
				dx, dy, dz := float64(x)+0.5-m.Position.X, float64(y)+0.5-m.Position.Y, float64(z)+0.5-m.Position.Z
				distance := dx*dx + dy*dy + dz*dz
				if distance < bestDistance {
					bestDistance = distance
					m.BeeGoalKind, m.BeeGoalX, m.BeeGoalY, m.BeeGoalZ = kind, x, y, z
				}
			}
		}
	}
}

func mobTouchesWitherRose(engine *Engine, mob *MobEntity, getBlock func(int32, int32, int32) int32) bool {
	if engine == nil || mob == nil || getBlock == nil {
		return false
	}
	radius, height := mobMovementDimensionsForMob(mob)
	minX, minY, minZ := int32(math.Floor(mob.Position.X-radius)), int32(math.Floor(mob.Position.Y)), int32(math.Floor(mob.Position.Z-radius))
	maxX, maxY, maxZ := int32(math.Ceil(mob.Position.X+radius)), int32(math.Ceil(mob.Position.Y+height)), int32(math.Ceil(mob.Position.Z+radius))
	for y := minY; y < maxY; y++ {
		for z := minZ; z < maxZ; z++ {
			for x := minX; x < maxX; x++ {
				if getBlock(x, y, z) == inventory.ItemWitherRose {
					return true
				}
			}
		}
	}
	return false
}

func mobMovementDimensions(mobType MobType) (radius, height float64) {
	switch mobType {
	case MobArmorStand:
		return .25, 1.975
	case MobCow, MobMooshroom, MobPig, MobSheep:
		return 0.45, 1.4
	case MobChicken:
		return 0.2, 0.7
	case MobRabbit:
		return 0.25, 0.5
	case MobBat:
		return 0.25, 0.9
	case MobBee:
		return 0.35, 0.6
	case MobTurtle:
		return 0.6, 0.4
	case MobSpider:
		return 0.7, 0.9
	case MobCaveSpider:
		return 0.35, 0.5
	case MobSlime:
		return 1.02, 1.02 // Size four is the spawn egg's default size.
	case MobSulfurCube:
		return .49, .98 // The default large sulfur cube is about one block wide and tall.
	case MobSilverfish:
		return 0.2, 0.3
	case MobEnderman:
		return 0.3, 2.9
	default:
		return 0.3, 1.8
	}
}

func mobMovementDimensionsForMob(mob *MobEntity) (radius, height float64) {
	if mob != nil && mob.Type == MobSlime {
		size := float64(mobSlimeSize(mob))
		return 0.255 * size, 0.255 * size
	}
	if mob != nil && mob.Type == MobSulfurCube {
		size := float64(mobSulfurCubeSize(mob))
		return 0.245 * size, 0.49 * size
	}
	if mob == nil {
		return 0.3, 1.8
	}
	return mobMovementDimensions(mob.Type)
}

func mobSlimeSize(mob *MobEntity) int32 {
	if mob == nil || mob.SlimeSize < 1 || mob.SlimeSize > 4 {
		return 4
	}
	return mob.SlimeSize
}

func mobSulfurCubeSize(mob *MobEntity) int32 {
	if mob == nil || mob.SulfurCubeSize < 1 || mob.SulfurCubeSize > 2 {
		return 2
	}
	return mob.SulfurCubeSize
}

func (m *MobEntity) tickSilverfishAI(engine *Engine, player *PlayerEntity, dist float64, getBlock func(int32, int32, int32) int32) bool {
	if player == nil || dist > 16 {
		m.IsMoving = false
		if player == nil && engine.MobGriefing && m.HurtTime == 0 {
			m.WanderTicks--
			if m.WanderTicks <= 0 {
				m.WanderTicks = 20 + int(m.ID%40)
				if engine.hideSilverfishInHostBlockDuringTick(m, getBlock) {
					return true
				}
			}
		}
		return false
	}
	dx, dz := player.Position.X-m.Position.X, player.Position.Z-m.Position.Z
	dirX, dirZ := horizontalDirection(dx, dz)
	m.Yaw = float32(math.Atan2(-dx, dz) * 180 / math.Pi)
	const speed = 0.18
	m.Velocity.X, m.Velocity.Z = dirX*speed, dirZ*speed
	m.WalkDistance += speed
	m.IsMoving = true
	aheadX := int32(math.Floor(m.Position.X + dirX*0.45))
	footY := int32(math.Floor(m.Position.Y + 0.05))
	aheadZ := int32(math.Floor(m.Position.Z + dirZ*0.45))
	if IsSolidBlock(getBlock(aheadX, footY, aheadZ)) && !IsSolidBlock(getBlock(aheadX, footY+1, aheadZ)) && m.Velocity.Y <= 0 {
		m.Velocity.Y = 0.32
	}
	if dist <= 1.0 && m.AttackCooldown <= 0 && hasLineOfSight(getBlock, m.Position.Add(Vec3{Y: 0.2}), player.Position.Add(Vec3{Y: 0.8})) {
		engine.DamagePlayerFrom(player.ID, 1, "silverfish", m.Position)
		m.AttackCooldown = 20
	}
	return false
}

func (m *MobEntity) tickSlimeAI(engine *Engine, player *PlayerEntity, dist float64, getBlock func(int32, int32, int32) int32) {
	size := mobSlimeSize(m)
	if m != nil && m.Type == MobSulfurCube {
		size = mobSulfurCubeSize(m)
	}
	if m.WanderTicks > 0 {
		m.WanderTicks--
	}
	if player != nil && dist <= 16 {
		dx, dz := player.Position.X-m.Position.X, player.Position.Z-m.Position.Z
		dirX, dirZ := horizontalDirection(dx, dz)
		m.TargetYaw = float32(math.Atan2(-dx, dz) * 180 / math.Pi)
		m.Yaw = m.TargetYaw
		m.Velocity.X = dirX * 0.12
		m.Velocity.Z = dirZ * 0.12
		m.IsMoving = dirX != 0 || dirZ != 0
	} else {
		m.Velocity.X *= 0.5
		m.Velocity.Z *= 0.5
		m.IsMoving = false
	}
	footX, footY, footZ := int32(math.Floor(m.Position.X)), int32(math.Floor(m.Position.Y-0.1)), int32(math.Floor(m.Position.Z))
	onGround := getBlock(footX, footY, footZ) != 0 || m.Position.Y <= 64
	if onGround && m.WanderTicks == 0 {
		m.Velocity.Y = 0.42 + 0.08*float64(size)
		m.WanderTicks = 20 + int(m.ID%20)
	}
	if m.Type == MobSlime && player != nil && dist <= 1.2+float64(size)*0.2 && m.AttackCooldown <= 0 {
		_, height := mobMovementDimensionsForMob(m)
		mobChest := m.Position.Add(Vec3{Y: height * 0.7})
		playerChest := player.Position.Add(Vec3{Y: 0.9})
		if hasLineOfSight(getBlock, mobChest, playerChest) {
			engine.DamagePlayerFrom(player.ID, float32(size), "slime", m.Position)
			m.AttackCooldown = 20
		}
	}
}

// hasLineOfSight tests if an unobstructed direct ray exists between two 3D points.
// Prevents hostile mobs (skeletons, zombies, creepers) from seeing, shooting, or damaging players through solid voxel blocks.
func hasLineOfSight(getBlock func(int32, int32, int32) int32, from, to Vec3) bool {
	dir := to.Sub(from)
	dist := dir.Length()
	if dist < 0.2 {
		return true
	}
	steps := int(dist * 5.0) // Sample every 0.2 blocks along the ray
	if steps < 1 {
		steps = 1
	}
	stepVec := dir.Scale(1.0 / float64(steps))
	curr := from
	for i := 0; i < steps; i++ {
		curr = curr.Add(stepVec)
		bx := int32(math.Floor(curr.X))
		by := int32(math.Floor(curr.Y))
		bz := int32(math.Floor(curr.Z))
		if IsSolidBlock(getBlock(bx, by, bz)) {
			return false
		}
	}
	return true
}

func (m *MobEntity) tickZombieAI(engine *Engine, player *PlayerEntity, dist float64, getBlock func(int32, int32, int32) int32) {
	if player == nil || dist > 16.0 {
		return
	}

	// Face player
	dx := player.Position.X - m.Position.X
	dz := player.Position.Z - m.Position.Z
	dirX, dirZ := horizontalDirection(dx, dz)
	m.Yaw = float32(math.Atan2(-dx, dz) * 180.0 / math.Pi)

	// Frostbites prefer throwing ice balls at range and switch to melee nearby.
	speed := 0.12
	if m.Type == MobFrostbite && m.IceBallAmmo > 0 && dist >= 5 && dist <= 10 {
		m.Velocity.X = 0
		m.Velocity.Z = 0
		m.IsMoving = false
	} else {
		if m.Type == MobFrostbite && m.IceBallAmmo > 0 && dist < 5 {
			speed = -speed
		}
		m.Velocity.X = dirX * speed
		m.Velocity.Z = dirZ * speed
		m.WalkDistance += math.Abs(speed)
		m.IsMoving = true
	}

	// Hill climbing / 1-block step jump AI
	aheadX := int32(math.Floor(m.Position.X + dirX*0.6))
	footY := int32(math.Floor(m.Position.Y + 0.1))
	aheadZ := int32(math.Floor(m.Position.Z + dirZ*0.6))
	blockAhead := getBlock(aheadX, footY, aheadZ)
	blockAbove1 := getBlock(aheadX, footY+1, aheadZ)
	if IsSolidBlock(blockAhead) && !IsSolidBlock(blockAbove1) && m.Velocity.Y <= 0 {
		m.Velocity.Y = 0.38
	}

	if m.Type == MobFrostbite && m.IceBallAmmo > 0 && dist > 4.0 && m.AttackCooldown <= 0 {
		mobEye := m.Position.Add(Vec3{Y: 1.45})
		playerEye := player.Position.Add(Vec3{Y: 1.62})
		if hasLineOfSight(getBlock, mobEye, playerEye) {
			aim := playerEye.Add(Vec3{Y: math.Min(dist*0.025, 0.5)}).Sub(mobEye).Normalize()
			if engine.SpawnIceBallProjectile(-m.ID, mobEye, aim.Scale(1.25)) != nil {
				m.IceBallAmmo--
				m.AttackCooldown = 40
			}
		}
		if m.IceBallAmmo > 0 {
			return
		}
	}

	// Melee attack: within 1.5 blocks and line of sight
	if dist <= 1.5 && m.AttackCooldown <= 0 {
		mobChest := m.Position.Add(Vec3{Y: 1.2})
		playerChest := player.Position.Add(Vec3{Y: 1.0})
		if hasLineOfSight(getBlock, mobChest, playerChest) {
			if m.Type == MobFrostbite {
				freezeDuration := 200
				if engine.Difficulty == 1 {
					freezeDuration = 100
				}
				engine.DamagePlayerFromWithEffect(player.ID, 3.0, "zombie", m.Position, &inventory.FoodStatusEffect{ID: inventory.EffectFreezing, DurationTicks: freezeDuration})
			} else {
				engine.DamagePlayerFrom(player.ID, 3.0, "zombie", m.Position)
			}
			m.AttackCooldown = 20 // 1 attack per second
		}
	}
}

func (m *MobEntity) tickSkeletonAI(engine *Engine, player *PlayerEntity, dist float64, getBlock func(int32, int32, int32) int32) {
	if player == nil || dist > 16.0 {
		m.IsMoving = false
		return
	}

	dx := player.Position.X - m.Position.X
	dz := player.Position.Z - m.Position.Z
	dirX, dirZ := horizontalDirection(dx, dz)
	m.Yaw = float32(math.Atan2(-dx, dz) * 180.0 / math.Pi)

	// Skeletons strafe and maintain ~8 blocks range
	if dist < 6.0 {
		// Back up
		m.Velocity.X = -dirX * 0.1
		m.Velocity.Z = -dirZ * 0.1
		m.WalkDistance += 0.1
		m.IsMoving = true
	} else if dist > 10.0 {
		// Approach
		m.Velocity.X = dirX * 0.1
		m.Velocity.Z = dirZ * 0.1
		m.WalkDistance += 0.1
		m.IsMoving = true
	} else {
		m.IsMoving = false
	}

	// Hill climbing / 1-block step jump AI
	aheadX := int32(math.Floor(m.Position.X + m.Velocity.X*3.0))
	footY := int32(math.Floor(m.Position.Y + 0.1))
	aheadZ := int32(math.Floor(m.Position.Z + m.Velocity.Z*3.0))
	blockAhead := getBlock(aheadX, footY, aheadZ)
	blockAbove1 := getBlock(aheadX, footY+1, aheadZ)
	if IsSolidBlock(blockAhead) && !IsSolidBlock(blockAbove1) && m.Velocity.Y <= 0 {
		m.Velocity.Y = 0.38
	}

	// Shoot arrow every 30 ticks (1.5 seconds) - ONLY if line of sight is unobstructed!
	if m.AttackCooldown <= 0 {
		mobEye := m.Position.Add(Vec3{Y: 1.6})
		playerEye := player.Position.Add(Vec3{Y: 1.62})
		if hasLineOfSight(getBlock, mobEye, playerEye) {
			engine.DamagePlayerFrom(player.ID, 4.0, "skeleton_arrow", m.Position)
			m.AttackCooldown = 30
		}
	}
}

func (m *MobEntity) tickCreeperAI(engine *Engine, player *PlayerEntity, dist float64, getBlock func(int32, int32, int32) int32) {
	if player == nil || dist > 16.0 {
		m.FuseTicks = 0
		m.IsMoving = false
		return
	}

	dx := player.Position.X - m.Position.X
	dz := player.Position.Z - m.Position.Z
	dirX, dirZ := horizontalDirection(dx, dz)
	m.Yaw = float32(math.Atan2(-dx, dz) * 180.0 / math.Pi)

	mobChest := m.Position.Add(Vec3{Y: 1.4})
	playerChest := player.Position.Add(Vec3{Y: 1.0})
	hasLOS := hasLineOfSight(getBlock, mobChest, playerChest)

	if dist > 3.0 || !hasLOS {
		if m.FuseTicks > 0 {
			m.FuseTicks--
		}
		if !hasLOS {
			m.IsMoving = false
			return
		}

		// Approach player
		m.Velocity.X = dirX * 0.14
		m.Velocity.Z = dirZ * 0.14
		m.WalkDistance += 0.14
		m.IsMoving = true

		// Hill climbing / 1-block step jump AI
		aheadX := int32(math.Floor(m.Position.X + dirX*0.6))
		footY := int32(math.Floor(m.Position.Y + 0.1))
		aheadZ := int32(math.Floor(m.Position.Z + dirZ*0.6))
		blockAhead := getBlock(aheadX, footY, aheadZ)
		blockAbove1 := getBlock(aheadX, footY+1, aheadZ)
		if IsSolidBlock(blockAhead) && !IsSolidBlock(blockAbove1) && m.Velocity.Y <= 0 {
			m.Velocity.Y = 0.38
		}
	} else {
		// Stop and charge fuse! (30 ticks = 1.5s countdown)
		m.Velocity.X = 0
		m.Velocity.Z = 0
		m.IsMoving = false
		m.FuseTicks++
		if m.FuseTicks >= 30 {
			// BOOM! Explode
			m.IsAlive = false
			m.Health = 0
			// Explode in 3.0 block radius, dealing damage and breaking blocks
			engine.DamagePlayerFrom(player.ID, 20.0, "explosion", m.Position)
			cx := int32(math.Floor(m.Position.X))
			cy := int32(math.Floor(m.Position.Y))
			cz := int32(math.Floor(m.Position.Z))
			for ex := int32(-2); ex <= 2; ex++ {
				for ey := int32(-1); ey <= 2; ey++ {
					for ez := int32(-2); ez <= 2; ez++ {
						if ex*ex+ey*ey+ez*ez <= 5 {
							engine.SetBlock(cx+ex, cy+ey, cz+ez, 0)
						}
					}
				}
			}
			engine.applyMobDeathWorldEffects(m)
		}
	}
}

func (m *MobEntity) tickPassiveAI(engine *Engine, getBlock func(int32, int32, int32) int32, targets ...*Vec3) {
	// If recently damaged (hurt), PANIC and flee!
	if m.HurtTime > 0 {
		m.IsIdle = false
		panicSpeed := 0.14
		rad := float64(m.Yaw) * math.Pi / 180.0
		fwdX := math.Sin(rad)
		fwdZ := math.Cos(rad)
		m.Velocity.X = fwdX * panicSpeed
		m.Velocity.Z = fwdZ * panicSpeed
		m.WalkDistance += panicSpeed
		m.IsMoving = true
		m.rabbitHop()
		// 1-block step jump
		aheadX := int32(math.Floor(m.Position.X + fwdX*0.6))
		footY := int32(math.Floor(m.Position.Y + 0.1))
		aheadZ := int32(math.Floor(m.Position.Z + fwdZ*0.6))
		if IsSolidBlock(getBlock(aheadX, footY, aheadZ)) && !IsSolidBlock(getBlock(aheadX, footY+1, aheadZ)) && m.Velocity.Y <= 0 {
			m.Velocity.Y = 0.38
		}
		return
	}

	var mateTarget *Vec3
	var foodTarget *Vec3
	if len(targets) > 0 {
		mateTarget = targets[0]
	}
	if len(targets) > 1 {
		foodTarget = targets[1]
	}
	seekingMate := mateTarget != nil && m.LoveTicks > 0 && !m.IsBaby && m.BreedingCooldown == 0
	seekingFood := !seekingMate && m.LoveTicks == 0 && foodTarget != nil
	if seekingMate || seekingFood {
		target := mateTarget
		stopDistance := 1.8
		if seekingFood {
			target = foodTarget
			stopDistance = 2.5
		}
		dx, dz := target.X-m.Position.X, target.Z-m.Position.Z
		if dx*dx+dz*dz <= stopDistance*stopDistance {
			m.IsIdle = true
			m.IsMoving = false
			m.Velocity.X, m.Velocity.Z = 0, 0
			return
		}
		m.IsIdle = false
		m.Pitch = 0
		m.WanderTicks = 2
		m.TargetYaw = float32(math.Atan2(dx, dz) * 180 / math.Pi)
	} else if m.WanderTicks <= 0 {
		// Switch between Idle (40-90 ticks) and Walking (50-120 ticks)
		m.IsIdle = !m.IsIdle
		if m.IsIdle {
			m.WanderTicks = 40 + int(m.ID*17)%50
			m.IsMoving = false
			m.Velocity.X = 0
			m.Velocity.Z = 0
			if m.Type == MobCow || m.Type == MobSheep {
				m.Pitch = 25.0 // Head down to graze grass
			}
		} else {
			m.WanderTicks = 50 + int(m.ID*31)%70
			m.IsMoving = true
			m.Pitch = 0
			// Pick a new random wandering target angle
			m.TargetYaw = float32((int(m.ID*47) + int(time.Now().UnixNano()%360)) % 360)
		}
	} else {
		m.WanderTicks--
	}

	if m.IsIdle {
		m.Velocity.X = 0
		m.Velocity.Z = 0
		if m.Type == MobSheep && engine != nil && engine.TickCount >= 0 && engine.TickCount%100 == int64(uint32(m.ID)%100) {
			groundX := int32(math.Floor(m.Position.X))
			groundY := int32(math.Floor(m.Position.Y - 0.1))
			groundZ := int32(math.Floor(m.Position.Z))
			if getBlock(groundX, groundY, groundZ) == inventory.ItemGrass {
				engine.SetBlock(groundX, groundY, groundZ, inventory.ItemDirt)
				m.Sheared = false
			}
		}
		return
	}

	// Active wandering: smoothly interpolate Yaw towards TargetYaw
	diffYaw := m.TargetYaw - m.Yaw
	for diffYaw < -180 {
		diffYaw += 360
	}
	for diffYaw > 180 {
		diffYaw -= 360
	}
	if diffYaw > 8.0 {
		m.Yaw += 8.0
	} else if diffYaw < -8.0 {
		m.Yaw -= 8.0
	} else {
		m.Yaw = m.TargetYaw
	}

	rad := float64(m.Yaw) * math.Pi / 180.0
	fwdX := math.Sin(rad)
	fwdZ := math.Cos(rad)

	speed := 0.05
	if seekingMate {
		speed = 0.1
	}
	if m.Type == MobChicken {
		speed = 0.04
	}
	m.Velocity.X = fwdX * speed
	m.Velocity.Z = fwdZ * speed
	m.WalkDistance += speed
	m.rabbitHop()

	// Hill climbing / 1-block step jump AI
	aheadX := int32(math.Floor(m.Position.X + fwdX*0.8))
	footY := int32(math.Floor(m.Position.Y + 0.1))
	aheadZ := int32(math.Floor(m.Position.Z + fwdZ*0.8))

	blockAhead := getBlock(aheadX, footY, aheadZ)
	blockAbove1 := getBlock(aheadX, footY+1, aheadZ)
	blockAbove2 := getBlock(aheadX, footY+2, aheadZ)

	// If block ahead is solid and above is open air: jump up the 1-block hill!
	if IsSolidBlock(blockAhead) && !IsSolidBlock(blockAbove1) && !IsSolidBlock(blockAbove2) {
		if m.Velocity.Y <= 0 {
			m.Velocity.Y = 0.38 // Standard 1-block jump
		}
	} else if IsSolidBlock(blockAhead) && IsSolidBlock(blockAbove1) {
		// Blocked by tall wall: turn away
		m.TargetYaw = float32((int(m.Yaw) + 120 + int(m.ID*23)%90) % 360)
	} else if IsSolidBlock(blockAhead) && IsSolidBlock(blockAbove1) {
		// Blocked by a high wall: turn around!
		m.TargetYaw = float32(int(m.Yaw+120+float32(m.ID%60)) % 360)
		m.WanderTicks = 40
	}
}

func (m *MobEntity) rabbitHop() {
	if m.Type == MobRabbit && m.HopCooldown == 0 && m.Velocity.Y <= 0.01 {
		m.Velocity.Y = 0.42
		m.HopCooldown = 12
	}
}

func (m *MobEntity) tickBatAI(engine *Engine, getBlock func(int32, int32, int32) int32) {
	footX := int32(math.Floor(m.Position.X))
	footY := int32(math.Floor(m.Position.Y))
	footZ := int32(math.Floor(m.Position.Z))
	timeOfDay := engine.WorldTime % 24000
	if timeOfDay < 0 {
		timeOfDay += 24000
	}
	isNight := timeOfDay >= 13000 && timeOfDay <= 23000
	underCeiling := IsSolidBlock(getBlock(footX, footY+1, footZ)) ||
		IsSolidBlock(getBlock(footX, footY+2, footZ))

	if m.IsHanging && isNight {
		m.IsHanging = false
		m.BatTargetY = m.Position.Y + 1.5
		m.WanderTicks = 0
	}
	if !isNight && underCeiling && m.HurtTime == 0 {
		m.IsHanging = true
		m.IsMoving = false
		m.Velocity = Vec3{}
		m.Pitch = 180
		return
	}
	m.IsHanging = false
	m.Pitch = 0

	if m.WanderTicks <= 0 {
		m.TargetYaw = float32((int(m.ID*53) + int(engine.TickCount*7)) % 360)
		verticalStep := float64((int(m.ID+int32(engine.TickCount/20))%3)-1) * 1.25
		m.BatTargetY = math.Max(-60, math.Min(240, m.Position.Y+verticalStep))
		m.WanderTicks = 20 + int((uint32(m.ID)*29+uint32(engine.TickCount))%40)
	} else {
		m.WanderTicks--
	}

	diffYaw := m.TargetYaw - m.Yaw
	for diffYaw < -180 {
		diffYaw += 360
	}
	for diffYaw > 180 {
		diffYaw -= 360
	}
	if diffYaw > 12 {
		m.Yaw += 12
	} else if diffYaw < -12 {
		m.Yaw -= 12
	} else {
		m.Yaw = m.TargetYaw
	}
	rad := float64(m.Yaw) * math.Pi / 180
	m.Velocity.X = math.Sin(rad) * 0.08
	m.Velocity.Z = math.Cos(rad) * 0.08
	m.Velocity.Y = math.Max(-0.08, math.Min(0.08, (m.BatTargetY-m.Position.Y)*0.08))
	m.WalkDistance += 0.08
	m.IsMoving = true
}

func (m *MobEntity) tickEndermanAI(engine *Engine, player *PlayerEntity, dist float64, getBlock func(int32, int32, int32) int32) {
	// Water damage & panic teleport
	footX := int32(math.Floor(m.Position.X))
	footY := int32(math.Floor(m.Position.Y))
	footZ := int32(math.Floor(m.Position.Z))
	b := getBlock(footX, footY, footZ)
	if inventory.IsWaterBlock(b) {
		damage := mobDamageAfterResistance(m, 2)
		if damage > 0 {
			m.Health -= damage
			m.HurtTime = 10
			m.LastHurtTime = time.Now()
		}
		m.teleportRandomly(engine, getBlock)
		return
	}

	if player == nil || dist > 48.0 {
		m.IsAggro = false
		m.tickPassiveAI(engine, getBlock)
		return
	}

	// Stare aggro check: is player looking directly at Enderman?
	if !m.IsAggro {
		radYaw := float64(player.Yaw) * math.Pi / 180.0
		radPitch := float64(player.Pitch) * math.Pi / 180.0
		pLook := Vec3{
			X: -math.Sin(radYaw) * math.Cos(radPitch),
			Y: -math.Sin(radPitch),
			Z: math.Cos(radYaw) * math.Cos(radPitch),
		}
		toMob := m.Position.Add(Vec3{Y: 2.2}).Sub(player.Position.Add(Vec3{Y: 1.62})).Normalize()
		dot := pLook.X*toMob.X + pLook.Y*toMob.Y + pLook.Z*toMob.Z
		if dot > 0.985 {
			m.IsAggro = true
		}
	}

	if !m.IsAggro {
		m.tickPassiveAI(engine, getBlock)
		return
	}

	// Aggro pursuit
	dx := player.Position.X - m.Position.X
	dz := player.Position.Z - m.Position.Z
	dirX, dirZ := horizontalDirection(dx, dz)
	m.Yaw = float32(math.Atan2(-dx, dz) * 180.0 / math.Pi)

	speed := 0.22
	m.Velocity.X = dirX * speed
	m.Velocity.Z = dirZ * speed
	m.WalkDistance += speed
	m.IsMoving = true

	// Step-climb
	aheadX := int32(math.Floor(m.Position.X + dirX*0.6))
	aheadZ := int32(math.Floor(m.Position.Z + dirZ*0.6))
	if IsSolidBlock(getBlock(aheadX, footY, aheadZ)) && !IsSolidBlock(getBlock(aheadX, footY+1, aheadZ)) && m.Velocity.Y <= 0 {
		m.Velocity.Y = 0.38
	}

	// Attack within 2.0 blocks
	if dist <= 2.0 && m.AttackCooldown <= 0 {
		mobEye := m.Position.Add(Vec3{Y: 2.4})
		playerChest := player.Position.Add(Vec3{Y: 1.0})
		if hasLineOfSight(getBlock, mobEye, playerChest) {
			engine.DamagePlayerFrom(player.ID, 6.0, "enderman", m.Position)
			m.AttackCooldown = 20
		}
	}

	// Combat teleport when hurt or at random interval
	if m.HurtTime == 9 && m.TeleportTimer <= 0 {
		m.teleportRandomly(engine, getBlock)
		m.TeleportTimer = 40
	}
}

func (m *MobEntity) teleportRandomly(engine *Engine, getBlock func(int32, int32, int32) int32) {
	// Attempt random teleport within 16 blocks
	for attempt := 0; attempt < 16; attempt++ {
		ox := float64((int(m.ID*17)+attempt*13)%32 - 16)
		oz := float64((int(m.ID*31)+attempt*19)%32 - 16)
		targetX := m.Position.X + ox
		targetZ := m.Position.Z + oz

		bx := int32(math.Floor(targetX))
		bz := int32(math.Floor(targetZ))

		for by := int32(math.Floor(m.Position.Y)) + 4; by >= int32(math.Floor(m.Position.Y))-6; by-- {
			floor := getBlock(bx, by-1, bz)
			body := getBlock(bx, by, bz)
			head1 := getBlock(bx, by+1, bz)
			head2 := getBlock(bx, by+2, bz)

			if IsSolidBlock(floor) && !IsSolidBlock(body) && !IsSolidBlock(head1) && !IsSolidBlock(head2) &&
				body != 8 && body != 9 && body != 10 && body != 11 {
				m.Position = Vec3{X: targetX, Y: float64(by), Z: targetZ}
				m.Velocity = Vec3{}
				return
			}
		}
	}
}

func (m *MobEntity) tickSpiderAI(engine *Engine, player *PlayerEntity, dist float64, getBlock func(int32, int32, int32) int32) {
	// Spider neutral in bright daylight unless provoked
	isDay := engine.WorldTime >= 0 && engine.WorldTime <= 12000
	isHostile := m.Type == MobCaveSpider || !isDay || m.HurtTime > 0

	if player == nil || dist > 16.0 || !isHostile {
		m.tickPassiveAI(engine, getBlock)
		return
	}

	dx := player.Position.X - m.Position.X
	dz := player.Position.Z - m.Position.Z
	dirX, dirZ := horizontalDirection(dx, dz)
	m.Yaw = float32(math.Atan2(-dx, dz) * 180.0 / math.Pi)

	speed := 0.16
	m.Velocity.X = dirX * speed
	m.Velocity.Z = dirZ * speed
	m.WalkDistance += speed
	m.IsMoving = true

	footY := int32(math.Floor(m.Position.Y))

	// Wall climbing: vertical climb if blocked by a solid wall
	aheadX := int32(math.Floor(m.Position.X + dirX*0.6))
	aheadZ := int32(math.Floor(m.Position.Z + dirZ*0.6))
	if IsSolidBlock(getBlock(aheadX, footY, aheadZ)) || IsSolidBlock(getBlock(aheadX, footY+1, aheadZ)) {
		m.Velocity.Y = 0.22 // Wall climb
	}

	// Pounce leap within 4.5 blocks
	if dist <= 4.5 && dist >= 2.0 && m.Velocity.Y <= 0 {
		m.Velocity.Y = 0.32
		m.Velocity.X *= 1.4
		m.Velocity.Z *= 1.4
	}

	// Bite attack
	if dist <= 1.5 && m.AttackCooldown <= 0 {
		mobChest := m.Position.Add(Vec3{Y: 0.5})
		playerChest := player.Position.Add(Vec3{Y: 1.0})
		if hasLineOfSight(getBlock, mobChest, playerChest) {
			if m.Type == MobCaveSpider {
				damage := float32(2)
				var poison *inventory.FoodStatusEffect
				if engine.Difficulty == 3 {
					damage = 3
				}
				if engine.Difficulty == 2 {
					poison = &inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: 140}
				} else if engine.Difficulty == 3 {
					poison = &inventory.FoodStatusEffect{ID: inventory.EffectPoison, DurationTicks: 300}
				}
				engine.DamagePlayerFromWithEffect(player.ID, damage, "spider", m.Position, poison)
			} else {
				engine.DamagePlayerFrom(player.ID, 3.0, "spider", m.Position)
			}
			m.AttackCooldown = 20
		}
	}
}

// DeathDrops generates loot for direct callers using a stable per-entity seed.
func (m *MobEntity) DeathDrops() []inventory.ItemStack {
	seed := uint64(uint32(m.ID))*0x9e3779b97f4a7c15 + 0xbf58476d1ce4e5b9
	return m.DeathDropsWithSeed(seed)
}

// DeathDropsWithSeed generates mob loot. Rabbit meat and hide each roll 0–1;
// rabbit foot uses the Java base 10% drop chance before any Looting bonus.
func (m *MobEntity) DeathDropsWithSeed(seed uint64) []inventory.ItemStack {
	switch m.Type {
	case MobArmorStand:
		return []inventory.ItemStack{{ItemID: inventory.ItemArmorStand, Count: 1}}
	case MobZombie, MobHusk, MobZombieVillager:
		return []inventory.ItemStack{
			{ItemID: 367, Count: 1}, // Rotten Flesh
		}
	case MobFrostbite:
		drops := make([]inventory.ItemStack, 0, 2)
		if count := int(seed % 3); count > 0 {
			drops = append(drops, inventory.ItemStack{ItemID: inventory.ItemRottenFlesh, Count: count})
		}
		if count := int((seed >> 2) % 4); count > 0 {
			drops = append(drops, inventory.ItemStack{ItemID: inventory.ItemIceBall, Count: count})
		}
		return drops
	case MobSkeleton, MobStray:
		return []inventory.ItemStack{
			{ItemID: 352, Count: 2}, // Bones
			{ItemID: 262, Count: 2}, // Arrows
		}
	case MobCreeper:
		return []inventory.ItemStack{
			{ItemID: 289, Count: 1}, // Gunpowder
		}
	case MobEnderman:
		return []inventory.ItemStack{
			{ItemID: 368, Count: 1}, // Ender Pearl
		}
	case MobSpider, MobCaveSpider:
		return []inventory.ItemStack{
			{ItemID: 287, Count: 2}, // String
			{ItemID: 375, Count: 1}, // Spider Eye
		}
	case MobSilverfish:
		return nil
	case MobSlime:
		if mobSlimeSize(m) == 1 {
			if count := int(seed % 3); count > 0 {
				return []inventory.ItemStack{{ItemID: inventory.ItemSlimeBall, Count: count}}
			}
		}
		return nil
	case MobMooshroom:
		drops := []inventory.ItemStack{
			{ItemID: 363, Count: 2}, // Raw Beef
			{ItemID: 334, Count: 1}, // Leather
		}
		if count := int(seed % 3); count > 0 {
			drops = append(drops, inventory.ItemStack{ItemID: inventory.ItemRedMushroom, Count: count})
		}
		return drops
	case MobCow:
		return []inventory.ItemStack{
			{ItemID: 363, Count: 2}, // Raw Beef
			{ItemID: 334, Count: 1}, // Leather
		}
	case MobPig:
		return []inventory.ItemStack{
			{ItemID: 319, Count: 2}, // Raw Porkchop
		}
	case MobSheep:
		drops := []inventory.ItemStack{{ItemID: 423, Count: 2}} // Raw Mutton
		if !m.Sheared {
			drops = append(drops, inventory.ItemStack{ItemID: 35, Count: 1}) // White Wool
		}
		return drops
	case MobChicken:
		return []inventory.ItemStack{
			{ItemID: 288, Count: 2}, // Feathers
			{ItemID: 365, Count: 1}, // Raw Chicken
		}
	case MobRabbit:
		drops := make([]inventory.ItemStack, 0, 3)
		if count := int(seed & 1); count > 0 {
			drops = append(drops, inventory.ItemStack{ItemID: inventory.ItemRabbit, Count: count})
		}
		if count := int((seed >> 1) & 1); count > 0 {
			drops = append(drops, inventory.ItemStack{ItemID: inventory.ItemRabbitHide, Count: count})
		}
		if (seed>>2)%10 == 0 {
			drops = append(drops, inventory.ItemStack{ItemID: inventory.ItemRabbitFoot, Count: 1})
		}
		return drops
	case MobTurtle:
		if count := int(seed % 3); count > 0 {
			return []inventory.ItemStack{{ItemID: inventory.ItemSeagrass, Count: count}}
		}
		return nil
	default:
		return nil
	}
}
