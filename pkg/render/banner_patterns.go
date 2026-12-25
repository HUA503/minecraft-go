package render

import (
	"math"
	"strings"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

const BannerPatternTextureBase int32 = 55120

var bannerDyeColorOrder = [...]string{
	"white", "orange", "magenta", "light_blue", "yellow", "lime", "pink", "gray",
	"light_gray", "cyan", "purple", "blue", "brown", "green", "red", "black",
}

var bannerDyeColors = map[string]uint32{
	"white": 0xFFF9FFFE, "orange": 0xFFF9801D, "magenta": 0xFFC74EBD, "light_blue": 0xFF3AB3DA,
	"yellow": 0xFFFED83D, "lime": 0xFF80C71F, "pink": 0xFFF38BAA, "gray": 0xFF474F52,
	"light_gray": 0xFF9D9D97, "cyan": 0xFF169C9C, "purple": 0xFF8932B8, "blue": 0xFF3C44AA,
	"brown": 0xFF835432, "green": 0xFF5E7C16, "red": 0xFFB02E26, "black": 0xFF1D1D21,
}

func bannerPatternTextureID(color string) (int32, bool) {
	for index, candidate := range bannerDyeColorOrder {
		if candidate == color {
			return BannerPatternTextureBase + int32(index), true
		}
	}
	return 0, false
}

func initBannerPatternTextures() {
	for index, color := range bannerDyeColorOrder {
		pixel := bannerDyeColors[color]
		var texture BlockTexture
		for y := range texture {
			for x := range texture[y] {
				texture[y][x] = pixel
			}
		}
		Textures[BannerPatternTextureBase+int32(index)] = &BlockFaceTextures{Top: texture, Bottom: texture, Side: texture}
	}
}

// GetItemStackSprite16x16 applies item components that alter the icon while
// keeping GetItemSprite16x16 as the data-free fallback for registry icons.
func GetItemStackSprite16x16(stack inventory.ItemStack) [16][16]uint32 {
	sprite := GetItemSprite16x16(stack.ItemID)
	if inventory.IsPotionItem(stack.ItemID) && inventory.PotionType(stack) != "" {
		if potionSprite, ok := renderPotionIcon(stack.ItemID, inventory.PotionType(stack)); ok {
			return potionSprite
		}
	}
	if !inventory.IsColoredBannerItem(stack.ItemID) || stack.Components == nil {
		return sprite
	}
	list, ok := stack.Components.Get("minecraft:banner_patterns").(*nbt.ListTag)
	if !ok || list.ElementType != nbt.TagCompound {
		return sprite
	}
	for _, entry := range list.Elements {
		pattern, ok := entry.(*nbt.CompoundTag)
		if !ok {
			continue
		}
		color, ok := bannerDyeColors[pattern.GetString("color")]
		if !ok {
			continue
		}
		name := strings.TrimPrefix(pattern.GetString("pattern"), "minecraft:")
		for y := 1; y <= 10; y++ {
			for x := 3; x <= 10; x++ {
				if bannerPatternPixel(name, (float64(x)-3)/8, (float64(y)-1)/10) {
					sprite[y][x] = color
				}
			}
		}
	}
	return sprite
}

func bannerPatternPixel(pattern string, x, y float64) bool {
	abs := math.Abs
	switch pattern {
	case "stripe_bottom":
		return y >= .75
	case "stripe_top":
		return y <= .25
	case "stripe_left":
		return x <= .25
	case "stripe_right":
		return x >= .75
	case "stripe_center":
		return abs(x-.5) <= .17
	case "stripe_middle":
		return abs(y-.5) <= .17
	case "stripe_downright":
		return abs(y-x) <= .20
	case "stripe_downleft":
		return abs(y-(1-x)) <= .20
	case "small_stripes":
		return int(x*8)%2 == 0
	case "cross":
		return abs(y-x) <= .13 || abs(y-(1-x)) <= .13
	case "straight_cross":
		return abs(y-.5) <= .12 || abs(x-.5) <= .12
	case "triangle_bottom":
		return y >= 1-abs(x-.5)*1.8
	case "triangle_top":
		return y <= abs(x-.5)*1.8
	case "triangles_bottom":
		return y >= .76 && int(x*8)%2 == 0
	case "triangles_top":
		return y <= .24 && int(x*8)%2 == 0
	case "diagonal_left":
		return x+y <= .58
	case "diagonal_right":
		return x+y >= 1.42
	case "diagonal_up_right":
		return y-x >= .42
	case "diagonal_up_left":
		return x-y >= .42
	case "circle":
		d := math.Hypot(x-.5, y-.5)
		return d >= .23 && d <= .48
	case "rhombus":
		return abs(x-.5)+abs(y-.5) <= .49
	case "half_vertical":
		return x <= .5
	case "half_horizontal":
		return y <= .5
	case "half_vertical_right":
		return x >= .5
	case "half_horizontal_bottom":
		return y >= .5
	case "border":
		return x <= .13 || x >= .87 || y <= .12 || y >= .88
	case "curly_border":
		return x <= .13+math.Sin(y*math.Pi*4)*.035 || x >= .87-math.Sin(y*math.Pi*4)*.035 || y <= .12+math.Sin(x*math.Pi*4)*.035 || y >= .88-math.Sin(x*math.Pi*4)*.035
	case "bordure_indented":
		leftEdge := .14 + math.Sin(y*math.Pi*4)*.08
		rightEdge := .86 - math.Sin(y*math.Pi*4)*.08
		return x <= leftEdge || x >= rightEdge || y <= .14+math.Sin(x*math.Pi*4)*.07 || y >= .86-math.Sin(x*math.Pi*4)*.07
	case "gradient":
		return y >= 1-x*.7
	case "gradient_up":
		return y <= x*.7
	case "bricks":
		row, col := int(y*5), int(x*4)
		return int(y*10)%2 == 0 || row%2 == 1 && col%2 == 0
	case "field_masoned":
		return int(x*4)%2 == int(y*5)%2
	case "flower":
		dx, dy := abs(x-.5), abs(y-.5)
		return dx < .14 && dy < .39 || dy < .14 && dx < .39 || math.Hypot(dx, dy) < .15
	case "creeper":
		return (y > .25 && y < .42 && (x > .18 && x < .4 || x > .6 && x < .82)) || (y > .42 && y < .72 && x > .37 && x < .63) || (y > .68 && y < .86 && x > .19 && x < .81 && (x < .39 || x > .61))
	case "skull":
		d := math.Hypot((x-.5)*.85, y-.45)
		return d < .34 && !(y > .62 && (x < .38 || x > .62)) || y >= .68 && y <= .82 && x >= .36 && x <= .64
	case "mojang":
		dx, dy := abs(x-.5), abs(y-.5)
		return dx < .36 && dy < .32 && (dx > .22 || dy > .2 || dx < .08)
	case "globe":
		return math.Hypot(x-.5, (y-.5)*1.25) < .43 && (abs(x-.5) < .12 || abs(y-.5) < .12 || int((x+y)*12)%5 == 0)
	case "piglin":
		return y > .3 && y < .75 && (x > .2 && x < .8 || y > .42 && y < .6 && (x < .08 || x > .92))
	case "flow":
		return abs(x-.5) < .08+(.35*y) && y > .12 && y < .9 && (int(y*12)%3 != 0 || abs(x-.5) < .1)
	case "guster":
		d := math.Hypot(x-.5, y-.5)
		return d < .4 && (abs(x-.5) < .1 || abs(y-.5) < .1 || abs(d-.25) < .09)
	default:
		return false
	}
}
