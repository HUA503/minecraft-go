package inventory

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/nbt"
)

func init() {
	extendedBlockDisplayNames["minecraft:loom"] = "织布机"
}

const (
	ItemLoom      int32 = 16624
	LoomStateBase int32 = 67500
)

const (
	LoomFacingNorth = iota
	LoomFacingEast
	LoomFacingSouth
	LoomFacingWest
)

func LoomBlockState(facing int) int32 {
	if facing < LoomFacingNorth || facing > LoomFacingWest {
		return 0
	}
	return LoomStateBase + int32(facing)
}

func LoomStateProperties(state int32) (facing int, ok bool) {
	offset := state - LoomStateBase
	if offset < 0 || offset > LoomFacingWest {
		return 0, false
	}
	return int(offset), true
}

// LoomPlacementState points the loom's front face toward the player.
func LoomPlacementState(yaw float64) int32 {
	angle := math.Mod(yaw, 360)
	if angle < 0 {
		angle += 360
	}
	yawQuarter := int(math.Floor((angle+45)/90)) % 4
	return LoomBlockState((4 - yawQuarter) % 4)
}

func loomBlockDefinition() ExtendedBlockDefinition {
	return ExtendedBlockDefinition{
		RuntimeID: ItemLoom, Name: "minecraft:loom",
		TextureTop: "loom_top", TextureBottom: "loom_bottom", TextureSide: "loom_side", TextureItem: "loom_front",
		Category: CreativeFunctional, Hardness: 2.5, HarvestTool: ToolAxe, DropRuntimeID: ItemLoom,
	}
}

type loomBannerPatternItem struct {
	itemID  int32
	pattern string
}

var loomBannerPatternItems = [...]loomBannerPatternItem{
	{16129, "field_masoned"}, {16130, "bordure_indented"}, {16131, "flower"},
	{16132, "creeper"}, {16133, "skull"}, {16134, "mojang"}, {16135, "globe"},
	{16136, "piglin"}, {16137, "flow"}, {16138, "guster"},
}

var loomDyes = [...]struct {
	itemID int32
	color  string
}{
	{ItemWhiteDye, "white"}, {ItemOrangeDye, "orange"}, {ItemMagentaDye, "magenta"},
	{ItemLightBlueDye, "light_blue"}, {ItemYellowDye, "yellow"}, {ItemLimeDye, "lime"},
	{ItemPinkDye, "pink"}, {ItemGrayDye, "gray"}, {ItemLightGrayDye, "light_gray"},
	{ItemCyanDye, "cyan"}, {ItemPurpleDye, "purple"}, {ItemBlueDye, "blue"},
	{ItemBrownDye, "brown"}, {ItemGreenDye, "green"}, {ItemRedDye, "red"},
	{ItemBlackDye, "black"},
}

var loomRegularPatterns = [...]string{
	"stripe_bottom", "stripe_top", "stripe_left", "stripe_right", "stripe_center", "stripe_middle",
	"stripe_downright", "stripe_downleft", "small_stripes", "cross", "straight_cross",
	"triangle_bottom", "triangle_top", "triangles_bottom", "triangles_top", "diagonal_left",
	"diagonal_up_right", "diagonal_up_left", "diagonal_right", "circle", "rhombus",
	"half_vertical", "half_horizontal", "half_vertical_right", "half_horizontal_bottom",
	"border", "curly_border", "gradient", "gradient_up", "bricks",
}

const MaxLoomBannerPatterns = 6

func IsLoomBannerPatternItem(itemID int32) bool {
	for _, entry := range loomBannerPatternItems {
		if itemID == entry.itemID {
			return true
		}
	}
	return false
}

func IsLoomDyeItem(itemID int32) bool {
	for _, dye := range loomDyes {
		if itemID == dye.itemID {
			return true
		}
	}
	return false
}

// LoomPatternOptions returns the selectable Java pattern IDs for the current
// template slot. An empty template exposes the regular dye-only patterns.
func LoomPatternOptions(templateItemID int32) []string {
	if templateItemID == ItemAir || templateItemID == 0 {
		return append([]string(nil), loomRegularPatterns[:]...)
	}
	for _, entry := range loomBannerPatternItems {
		if entry.itemID == templateItemID {
			return []string{entry.pattern}
		}
	}
	return nil
}

// LoomApplyPattern creates the output stack using Java's banner_patterns item
// component. Inputs are treated as immutable, including their component tags.
func LoomApplyPattern(banner ItemStack, dyeItemID, templateItemID int32, pattern string) (ItemStack, bool) {
	if !IsColoredBannerItem(banner.ItemID) || banner.Count < 1 || pattern == "" {
		return ItemStack{}, false
	}
	color := ""
	for _, dye := range loomDyes {
		if dye.itemID == dyeItemID {
			color = dye.color
			break
		}
	}
	if color == "" {
		return ItemStack{}, false
	}
	allowed := false
	for _, option := range LoomPatternOptions(templateItemID) {
		if option == pattern {
			allowed = true
			break
		}
	}
	if !allowed {
		return ItemStack{}, false
	}

	patterns := make([]nbt.Tag, 0, MaxLoomBannerPatterns)
	if banner.Components != nil {
		if existingTag := banner.Components.Get("minecraft:banner_patterns"); existingTag != nil {
			list, ok := existingTag.(*nbt.ListTag)
			if !ok || list.ElementType != nbt.TagCompound || len(list.Elements) >= MaxLoomBannerPatterns {
				return ItemStack{}, false
			}
			for _, element := range list.Elements {
				if _, ok := element.(*nbt.CompoundTag); !ok {
					return ItemStack{}, false
				}
				patterns = append(patterns, element)
			}
		}
	}
	patternTag := nbt.NewCompound()
	patternTag.Put("pattern", &nbt.StringTag{Value: "minecraft:" + pattern})
	patternTag.Put("color", &nbt.StringTag{Value: color})
	patterns = append(patterns, patternTag)

	components := nbt.NewCompound()
	if banner.Components != nil {
		for key, value := range banner.Components.Value {
			if key != "minecraft:banner_patterns" {
				components.Put(key, value)
			}
		}
	}
	components.Put("minecraft:banner_patterns", &nbt.ListTag{ElementType: nbt.TagCompound, Elements: patterns})
	output := banner
	output.Count = 1
	output.Components = components
	return output, true
}
