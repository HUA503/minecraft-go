package inventory

import "strings"

// SpawnEggDefinition describes a vanilla creative spawn egg. Runtime IDs are
// project-local and are not Mojang registry IDs. Some corresponding entities
// are catalogued before their simulation is implemented.
type SpawnEggDefinition struct {
	RuntimeID   int32
	EntityName  string
	Texture     string
	DisplayName string
}

var spawnEggDefinitions = buildSpawnEggDefinitions()

func buildSpawnEggDefinitions() []SpawnEggDefinition {
	definitions := []SpawnEggDefinition{
		{11000, "zombie", "zombie_spawn_egg", "僵尸刷怪蛋"},
		{11001, "skeleton", "skeleton_spawn_egg", "骷髅刷怪蛋"},
		{11002, "creeper", "creeper_spawn_egg", "苦力怕刷怪蛋"},
		{11003, "cow", "cow_spawn_egg", "牛刷怪蛋"},
		{11004, "pig", "pig_spawn_egg", "猪刷怪蛋"},
		{11005, "sheep", "sheep_spawn_egg", "绵羊刷怪蛋"},
		{11006, "chicken", "chicken_spawn_egg", "鸡刷怪蛋"},
		{11007, "enderman", "enderman_spawn_egg", "末影人刷怪蛋"},
		{11008, "spider", "spider_spawn_egg", "蜘蛛刷怪蛋"},
	}
	existing := make(map[string]bool, len(definitions))
	for _, definition := range definitions {
		existing[definition.EntityName] = true
	}
	localizedNames := map[string]string{
		"allay": "悦灵", "armadillo": "犰狳", "axolotl": "美西螈", "bat": "蝙蝠", "bee": "蜜蜂", "blaze": "烈焰人", "bogged": "沼骸", "breeze": "旋风人", "camel": "骆驼", "camel_husk": "骆驼尸壳", "cat": "猫", "cave_spider": "洞穴蜘蛛", "chicken": "鸡", "cod": "鳕鱼", "copper_golem": "铜傀儡", "cow": "牛", "creaking": "嘎枝", "creeper": "苦力怕", "dolphin": "海豚", "donkey": "驴", "drowned": "溺尸", "elder_guardian": "远古守卫者", "enderman": "末影人", "endermite": "末影螨", "evoker": "唤魔者", "fox": "狐狸", "frostbite": "冻尸", "frog": "青蛙", "ghast": "恶魂", "glow_squid": "发光鱿鱼", "goat": "山羊", "guardian": "守卫者", "happy_ghast": "开心恶魂", "hoglin": "疣猪兽", "horse": "马", "husk": "尸壳", "iron_golem": "铁傀儡", "llama": "羊驼", "magma_cube": "岩浆怪", "mooshroom": "哞菇", "mule": "骡", "nautilus": "鹦鹉螺", "ocelot": "豹猫", "panda": "熊猫", "parched": "干尸", "parrot": "鹦鹉", "phantom": "幻翼", "pig": "猪", "piglin": "猪灵", "piglin_brute": "猪灵蛮兵", "pillager": "掠夺者", "polar_bear": "北极熊", "pufferfish": "河豚", "rabbit": "兔子", "ravager": "劫掠兽", "salmon": "鲑鱼", "shulker": "潜影贝", "silverfish": "蠹虫", "skeleton_horse": "骷髅马", "slime": "史莱姆", "sniffer": "嗅探兽", "snow_golem": "雪傀儡", "squid": "鱿鱼", "stray": "流浪者", "strider": "炽足兽", "sulfur_cube": "硫磺方块", "tadpole": "蝌蚪", "trader_llama": "行商羊驼", "tropical_fish": "热带鱼", "turtle": "海龟", "vex": "恼鬼", "villager": "村民", "vindicator": "卫道士", "wandering_trader": "流浪商人", "warden": "监守者", "witch": "女巫", "wither_skeleton": "凋灵骷髅", "wolf": "狼", "zoglin": "僵尸疣猪兽", "zombie_horse": "僵尸马", "zombie_nautilus": "僵尸鹦鹉螺", "zombie_villager": "僵尸村民", "zombified_piglin": "僵尸猪灵",
	}
	for _, name := range vanillaCreativeTabOrder[CreativeSpawnEggs] {
		if !strings.HasPrefix(name, "minecraft:") || !strings.HasSuffix(name, "_spawn_egg") {
			continue
		}
		entity := strings.TrimSuffix(strings.TrimPrefix(name, "minecraft:"), "_spawn_egg")
		if existing[entity] {
			continue
		}
		display, ok := localizedNames[entity]
		if !ok {
			display = entity
		}
		definitions = append(definitions, SpawnEggDefinition{
			RuntimeID: 11000 + int32(len(definitions)), EntityName: entity,
			Texture: entity + "_spawn_egg", DisplayName: display + "刷怪蛋",
		})
		existing[entity] = true
	}
	return definitions
}

var spawnEggByID = func() map[int32]SpawnEggDefinition {
	definitions := make(map[int32]SpawnEggDefinition, len(spawnEggDefinitions))
	for _, definition := range spawnEggDefinitions {
		definitions[definition.RuntimeID] = definition
	}
	return definitions
}()

// SpawnEggDefinitions returns the supported spawn eggs in stable display order.
func SpawnEggDefinitions() []SpawnEggDefinition {
	return append([]SpawnEggDefinition(nil), spawnEggDefinitions...)
}

// SpawnEggByID resolves an internal item runtime ID.
func SpawnEggByID(runtimeID int32) (SpawnEggDefinition, bool) {
	definition, ok := spawnEggByID[runtimeID]
	return definition, ok
}

// SpawnEggTextureName returns the official resource name for a supported egg.
func SpawnEggTextureName(runtimeID int32) string {
	if definition, ok := SpawnEggByID(runtimeID); ok {
		return definition.Texture
	}
	return ""
}
