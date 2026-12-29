package render

import (
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// BlockTexture is a 16x16 RGBA pixel buffer.
type BlockTexture [16][16]uint32

// Face textures for standard Minecraft blocks.
type BlockFaceTextures struct {
	Top    BlockTexture
	Bottom BlockTexture
	Side   BlockTexture
	// SideFaces overrides the generic side texture for directional models.
	// Nil entries fall back to Side.
	SideFaces [6]*BlockTexture
}

// Global texture registry for voxel rendering.
var Textures = make(map[int32]*BlockFaceTextures)

// Grass block tops are biome tinted. These IDs are render-only texture keys;
// the block and item registry continues to use the ordinary grass block ID.
const grassBiomeTextureBase int32 = 2_000_000_000
const waterBiomeTextureBase int32 = 2_000_001_000
const leafBiomeTextureBase int32 = 2_000_002_000
const crossBiomeTextureBase int32 = 2_000_003_000

func grassBiomeTextureID(biome int32) int32 {
	if biome < 0 || biome >= 12 {
		biome = 0
	}
	return grassBiomeTextureBase + biome
}

func waterBiomeTextureID(biome int32) int32 {
	if biome < 0 || biome >= 12 {
		biome = 0
	}
	return waterBiomeTextureBase + biome
}

var biomeTintedLeafTextures = [...]int32{
	18,                                  // oak
	inventory.FirstAdditionalLeaves,     // jungle
	inventory.FirstAdditionalLeaves + 1, // acacia
	inventory.FirstAdditionalLeaves + 2, // dark oak
	inventory.FirstAdditionalLeaves + 3, // mangrove
	inventory.FirstAdditionalLeaves + 6, // azalea
	inventory.FirstAdditionalLeaves + 7, // flowering azalea
}

func leafBiomeTextureID(textureID, biome int32) int32 {
	if biome < 0 || biome >= 12 {
		biome = 0
	}
	for index, candidate := range biomeTintedLeafTextures {
		if candidate == textureID {
			return leafBiomeTextureBase + int32(index*12) + biome
		}
	}
	return textureID
}

func leafTextureBaseID(textureID int32) (int32, bool) {
	for _, baseID := range biomeTintedLeafTextures {
		if textureID == baseID {
			return baseID, true
		}
	}
	return 0, false
}

// These Java plants use the biome foliage color map on their crossed sprites.
// Render-only IDs keep the source textures immutable and retain cutout alpha.
var biomeTintedCrossTextures = [...]int32{
	31, // short grass
	33, // fern
	inventory.ItemTallGrass,
	inventory.ItemLargeFern,
	inventory.TallFlowerStateBase + 4, // upper tall grass
	inventory.TallFlowerStateBase + 5, // upper large fern
}

func crossBiomeTextureID(textureID, biome int32) int32 {
	if biome < 0 || biome >= 12 {
		biome = 0
	}
	for index, candidate := range biomeTintedCrossTextures {
		if candidate == textureID {
			return crossBiomeTextureBase + int32(index*12) + biome
		}
	}
	return textureID
}

func crossTextureBaseID(textureID int32) (int32, bool) {
	for _, candidate := range biomeTintedCrossTextures {
		if candidate == textureID {
			return candidate, true
		}
	}
	return 0, false
}

type fluidAnimationTextures struct {
	still              []BlockTexture
	flow               []BlockTexture
	stillFrameOrder    []int
	flowFrameOrder     []int
	stillFrameDuration int64
	flowFrameDuration  int64
}

var (
	fluidAnimations    = make(map[int32]fluidAnimationTextures)
	fluidAnimationTick atomic.Int64
)

// SetFluidAnimationTick advances the deterministic vanilla fluid texture clock.
// Call it once per rendered frame with the world's game tick.
func SetFluidAnimationTick(tick int64) { fluidAnimationTick.Store(tick) }

func renderTextureID(blockID int32) int32 {
	if _, _, ok := inventory.EnderChestStateProperties(blockID); ok {
		return inventory.ItemEnderChest
	}
	if inventory.IsVaultBlock(blockID) {
		return blockID
	}
	if _, _, ok := inventory.CrafterStateProperties(blockID); ok {
		return blockID
	}
	if _, _, ok := inventory.DispenserStateProperties(blockID); ok {
		return blockID
	}
	if _, _, ok := inventory.ObserverStateProperties(blockID); ok {
		return blockID
	}
	if _, ok := inventory.RespawnAnchorStateProperties(blockID); ok {
		return blockID
	}
	return inventory.BlockTextureForState(blockID)
}

func init() {
	initDefaultTextures()
	initOfficialBlockTextures()
	initCrossBiomeTextures()
	initBannerPatternTextures()
	initSkullTextures()
	initCopperGolemStatueTextures()
	initEnderChestModelTextures()
	initCopperChestModelTextures()
}

// initSkullTextures extracts the six face UVs from each vanilla 64x64 head
// skin. The geometry remains a small 8x8x8 cuboid and keeps transparent pixels.
func initSkullTextures() {
	for _, skull := range inventory.SkullDefinitions() {
		image, ok := GetOfficialImage(skull.Texture)
		if !ok || image.Width < 32 || image.Height < 16 {
			continue
		}
		crop := func(x0, y0 int) *BlockTexture {
			var texture BlockTexture
			for y := 0; y < 16; y++ {
				for x := 0; x < 16; x++ {
					sx := x0 + x*8/16
					sy := y0 + y*8/16
					texture[y][x] = image.Pixels[sy*image.Width+sx]
				}
			}
			return &texture
		}
		// Java head UV rectangles: top (8,0), bottom (16,0), right (0,8),
		// front (8,8), left (16,8), back (24,8), each 8 by 8 pixels.
		top, bottom := crop(8, 0), crop(16, 0)
		right, front, left, back := crop(0, 8), crop(8, 8), crop(16, 8), crop(24, 8)
		textures := &BlockFaceTextures{Top: *top, Bottom: *bottom, Side: *front}
		textures.SideFaces = [6]*BlockTexture{right, left, front, back, front, back}
		Textures[skull.ItemID] = textures
	}
}

// bedModelWorldFace rotates a face from the north-facing vanilla bed model to
// the world face selected by the block state's facing property.
func bedModelWorldFace(modelFace, facing int) int {
	// Face order around the block clockwise from north: north, east, south, west.
	clockwiseFaces := [...]int{5, 0, 4, 1}
	modelDirection := -1
	for index, face := range clockwiseFaces {
		if face == modelFace {
			modelDirection = index
			break
		}
	}
	if modelDirection < 0 || facing < 0 || facing > 3 {
		return modelFace
	}
	// Bed facing IDs are south, west, north, east. The vanilla blockstate
	// rotates the north-facing model by 180, 270, 0, and 90 degrees.
	modelTurns := [...]int{2, 3, 0, 1}[facing]
	return clockwiseFaces[(modelDirection+modelTurns)%len(clockwiseFaces)]
}

// texHash produces a fast, deterministic pseudo-random hash for organic texture dithering.
func texHash(x, y, seed int) int {
	h := (x*374761393 + y*668265263 + seed*374761393) ^ 0x5DEECE66D
	h = (h ^ (h >> 13)) * 1274126177
	return (h ^ (h >> 16)) & 0x7FFFFFFF
}

func initDefaultTextures() {
	// 1. Dirt Texture (rich warm organic earth brown)
	dirtPalette := [4]uint32{0xFF866043, 0xFF775438, 0xFF966C4D, 0xFF65472E}
	var dirtTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 101) % 100
			c := dirtPalette[0]
			if h < 48 {
				c = dirtPalette[0]
			} else if h < 78 {
				c = dirtPalette[1]
			} else if h < 92 {
				c = dirtPalette[2]
			} else {
				c = dirtPalette[3]
			}
			dirtTex[y][x] = c
		}
	}

	// 2. Grass Top Texture (authentic Minecraft meadow green with natural pixel clustering)
	grassPalette := [4]uint32{0xFF5AA53C, 0xFF4E9333, 0xFF69BD46, 0xFF43812A}
	var grassTopTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 202) % 100
			c := grassPalette[0]
			if h < 52 {
				c = grassPalette[0]
			} else if h < 80 {
				c = grassPalette[1]
			} else if h < 93 {
				c = grassPalette[2]
			} else {
				c = grassPalette[3]
			}
			grassTopTex[y][x] = c
		}
	}

	// 3. Grass Side Texture (Top 3-4 pixels irregular grass fringe, bottom dirt)
	var grassSideTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			fringeStart := 13 - (texHash(x, 0, 303) % 3)
			if y >= fringeStart {
				h := texHash(x, y, 202) % 100
				if h < 65 {
					grassSideTex[y][x] = grassPalette[0]
				} else {
					grassSideTex[y][x] = grassPalette[1]
				}
			} else {
				grassSideTex[y][x] = dirtTex[y][x]
			}
		}
	}

	// Register Grass Block (ID 2)
	Textures[2] = &BlockFaceTextures{
		Top:    grassTopTex,
		Bottom: dirtTex,
		Side:   grassSideTex,
	}

	// Register Dirt Block (ID 3)
	Textures[3] = &BlockFaceTextures{
		Top:    dirtTex,
		Bottom: dirtTex,
		Side:   dirtTex,
	}

	// 4. Stone Texture (ID 1)
	stonePalette := [4]uint32{0xFF7D7D7D, 0xFF696969, 0xFF8D8D8D, 0xFF5C5C5C}
	var stoneTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 404) % 100
			c := stonePalette[0]
			if h < 48 {
				c = stonePalette[0]
			} else if h < 78 {
				c = stonePalette[1]
			} else if h < 92 {
				c = stonePalette[2]
			} else {
				c = stonePalette[3]
			}
			stoneTex[y][x] = c
		}
	}
	Textures[1] = &BlockFaceTextures{
		Top:    stoneTex,
		Bottom: stoneTex,
		Side:   stoneTex,
	}

	// 5. Cobblestone Texture (ID 4)
	var cobbleTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			isBorder := (x%4 == 0 && (y+x/4)%4 != 2) || (y%4 == 0 && (x+y/4)%4 != 2)
			if isBorder {
				cobbleTex[y][x] = 0xFF444444
			} else {
				h := texHash(x, y, 505) % 100
				if h < 55 {
					cobbleTex[y][x] = 0xFF7D7D7D
				} else if h < 85 {
					cobbleTex[y][x] = 0xFF666666
				} else {
					cobbleTex[y][x] = 0xFF929292
				}
			}
		}
	}
	Textures[4] = &BlockFaceTextures{
		Top:    cobbleTex,
		Bottom: cobbleTex,
		Side:   cobbleTex,
	}

	// 6. Oak Log (ID 17)
	var barkSideTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y/2, 707) % 100
			if x%4 == 0 || h < 25 {
				barkSideTex[y][x] = 0xFF4D3B26
			} else if h < 70 {
				barkSideTex[y][x] = 0xFF6B5336
			} else {
				barkSideTex[y][x] = 0xFF5C472E
			}
		}
	}
	var logRingsTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			dx := float64(x - 8)
			dy := float64(y - 8)
			dist := int(dx*dx + dy*dy)
			c := uint32(0xFFB8945F)
			if dist < 9 || (dist > 25 && dist < 36) || dist > 55 {
				c = 0xFF9E7C4D
			}
			logRingsTex[y][x] = c
		}
	}
	Textures[17] = &BlockFaceTextures{
		Top:    logRingsTex,
		Bottom: logRingsTex,
		Side:   barkSideTex,
	}

	// 7. Oak Planks (ID 5)
	var plankTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			boardIdx := y / 4
			isBoardLine := (y % 4) == 0
			joinX := ((boardIdx * 7) + 3) % 16
			isJoinLine := (x == joinX)
			if isBoardLine || isJoinLine {
				plankTex[y][x] = 0xFF7D582A
			} else {
				h := texHash(x, y, 606) % 100
				if h < 60 {
					plankTex[y][x] = 0xFFB8945F
				} else if h < 85 {
					plankTex[y][x] = 0xFFA5824E
				} else {
					plankTex[y][x] = 0xFFC9A66F
				}
			}
		}
	}
	Textures[5] = &BlockFaceTextures{
		Top:    plankTex,
		Bottom: plankTex,
		Side:   plankTex,
	}

	// 8. Oak Leaves (ID 18) - with authentic fast/fancy alpha cutouts
	var leavesTex BlockTexture
	leafDark := uint32(0xFF2E631E)
	leafMid := uint32(0xFF387B25)
	leafLight := uint32(0xFF45942E)
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 808) % 100
			if h < 25 {
				leavesTex[y][x] = 0x00000000 // Cutout transparency
			} else if h < 62 {
				leavesTex[y][x] = leafDark
			} else if h < 86 {
				leavesTex[y][x] = leafMid
			} else {
				leavesTex[y][x] = leafLight
			}
		}
	}
	Textures[18] = &BlockFaceTextures{
		Top:    leavesTex,
		Bottom: leavesTex,
		Side:   leavesTex,
	}

	// 9. Diamond Ore (ID 56)
	diamondCyan := uint32(0xFF4AEDD7)
	var diamondTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := stoneTex[y][x]
			if (x == 4 && y == 4) || (x == 5 && y == 4) || (x == 4 && y == 5) ||
				(x == 11 && y == 9) || (x == 12 && y == 9) || (x == 11 && y == 10) ||
				(x == 8 && y == 13) || (x == 9 && y == 13) {
				c = diamondCyan
			}
			diamondTex[y][x] = c
		}
	}
	Textures[56] = &BlockFaceTextures{Top: diamondTex, Bottom: diamondTex, Side: diamondTex}

	// 10. Coal Ore (ID 16)
	coalBlack := uint32(0xFF242424)
	var coalTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := stoneTex[y][x]
			if (x == 3 && y == 3) || (x == 4 && y == 3) || (x == 3 && y == 4) ||
				(x == 10 && y == 11) || (x == 11 && y == 11) || (x == 10 && y == 12) {
				c = coalBlack
			}
			coalTex[y][x] = c
		}
	}
	Textures[16] = &BlockFaceTextures{Top: coalTex, Bottom: coalTex, Side: coalTex}

	// 11. Iron Ore (ID 15)
	ironTan := uint32(0xFFD8AF93)
	var ironTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := stoneTex[y][x]
			if (x == 6 && y == 5) || (x == 7 && y == 5) || (x == 6 && y == 6) ||
				(x == 12 && y == 7) || (x == 13 && y == 7) || (x == 12 && y == 8) {
				c = ironTan
			}
			ironTex[y][x] = c
		}
	}
	Textures[15] = &BlockFaceTextures{Top: ironTex, Bottom: ironTex, Side: ironTex}

	// 11b. Gold Ore (ID 14)
	goldYellow := uint32(0xFFFCEE4B)
	var goldTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := stoneTex[y][x]
			if (x == 5 && y == 6) || (x == 6 && y == 6) || (x == 10 && y == 4) || (x == 9 && y == 12) {
				c = goldYellow
			}
			goldTex[y][x] = c
		}
	}
	Textures[14] = &BlockFaceTextures{Top: goldTex, Bottom: goldTex, Side: goldTex}

	// 12. Sand (ID 12)
	var sandTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 1010) % 100
			if h < 55 {
				sandTex[y][x] = 0xFFDBCFA3
			} else if h < 85 {
				sandTex[y][x] = 0xFFCEBF8A
			} else {
				sandTex[y][x] = 0xFFE6DDB5
			}
		}
	}
	Textures[12] = &BlockFaceTextures{Top: sandTex, Bottom: sandTex, Side: sandTex}

	// 13. Bedrock (ID 7)
	var bedrockTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 1212) % 100
			if h < 50 {
				bedrockTex[y][x] = 0xFF1E1E1E
			} else if h < 80 {
				bedrockTex[y][x] = 0xFF353535
			} else {
				bedrockTex[y][x] = 0xFF4A4A4A
			}
		}
	}
	Textures[7] = &BlockFaceTextures{Top: bedrockTex, Bottom: bedrockTex, Side: bedrockTex}

	// 14. Water (ID 9 & ID 8) - semi-transparent blue
	var waterTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 909) % 100
			if h < 70 {
				waterTex[y][x] = 0xAA3F76E4
			} else {
				waterTex[y][x] = 0xBB528BEE
			}
		}
	}
	Textures[8] = &BlockFaceTextures{Top: waterTex, Bottom: waterTex, Side: waterTex}
	Textures[9] = &BlockFaceTextures{Top: waterTex, Bottom: waterTex, Side: waterTex}

	// 14b. Glass (ID 20) - clear glass with thin frame and glint streaks
	var glassTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			isBorder := x == 0 || x == 15 || y == 0 || y == 15
			isStreak := (x == y && x >= 3 && x <= 6) || (x == y-7 && x >= 8 && x <= 11)
			if isBorder {
				glassTex[y][x] = 0xCCFFFFFF
			} else if isStreak {
				glassTex[y][x] = 0x88FFFFFF
			} else {
				glassTex[y][x] = 0x00000000
			}
		}
	}
	Textures[20] = &BlockFaceTextures{Top: glassTex, Bottom: glassTex, Side: glassTex}

	// 14c. Deepslate (ID 150)
	var deepslateTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 1111) % 100
			if (y/2)%2 == 0 {
				if h < 60 {
					deepslateTex[y][x] = 0xFF3D3D43
				} else {
					deepslateTex[y][x] = 0xFF2F2F35
				}
			} else {
				if h < 60 {
					deepslateTex[y][x] = 0xFF2B2B30
				} else {
					deepslateTex[y][x] = 0xFF35353B
				}
			}
		}
	}
	Textures[150] = &BlockFaceTextures{Top: deepslateTex, Bottom: deepslateTex, Side: deepslateTex}

	// 15. Lava (ID 11 & ID 10)
	var lavaTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 1313) % 100
			if h < 65 {
				lavaTex[y][x] = 0xFFFF5500
			} else {
				lavaTex[y][x] = 0xFFFF9900
			}
		}
	}
	Textures[10] = &BlockFaceTextures{Top: lavaTex, Bottom: lavaTex, Side: lavaTex}
	Textures[11] = &BlockFaceTextures{Top: lavaTex, Bottom: lavaTex, Side: lavaTex}

	// 16. Crafting Table (ID 58)
	var craftTopTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := uint32(0xFFB8945F)
			if x == 0 || x == 15 || y == 0 || y == 15 || x == 5 || x == 10 || y == 5 || y == 10 {
				c = uint32(0xFF7D582A)
			}
			craftTopTex[y][x] = c
		}
	}
	Textures[58] = &BlockFaceTextures{
		Top:    craftTopTex,
		Bottom: plankTex,
		Side:   plankTex,
	}

	// 17. Furnace (ID 61)
	var furnaceFrontTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := cobbleTex[y][x]
			if y >= 6 && y <= 11 && x >= 4 && x <= 11 {
				c = 0xFF151515
				if y >= 9 && (x == 7 || x == 8) {
					c = 0xFFFF5500
				}
			}
			furnaceFrontTex[y][x] = c
		}
	}
	Textures[61] = &BlockFaceTextures{
		Top:    cobbleTex,
		Bottom: cobbleTex,
		Side:   furnaceFrontTex,
	}

	// 18. Tall Grass (ID 31 - Alpha cutout crossed foliage)
	var tallGrassTex BlockTexture
	grassColors := [4]uint32{0xFF4E9333, 0xFF5AA53C, 0xFF69BD46, 0xFF3D7828}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			// Natural slender grass blades rising from bottom (y=0) to top (y=15)
			bladeWidth := 1 + (15-y)/3
			isBlade := false
			bladeCenters := [5]int{2, 5, 8, 11, 14}
			for _, bc := range bladeCenters {
				diff := x - bc
				if diff < 0 {
					diff = -diff
				}
				if diff*2 <= bladeWidth && y <= 14-(bc%3)*2 {
					isBlade = true
					break
				}
			}
			if isBlade {
				h := texHash(x, y, 3131) % 4
				tallGrassTex[y][x] = grassColors[h]
			} else {
				tallGrassTex[y][x] = 0 // Full transparent cutout
			}
		}
	}
	Textures[31] = &BlockFaceTextures{Top: tallGrassTex, Bottom: tallGrassTex, Side: tallGrassTex}

	// 19. Dandelion (ID 37 - Yellow Flower with Green Stem)
	var dandelionTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if y >= 7 && (x == 7 || x == 8) {
				// Green stem (bottom)
				dandelionTex[y][x] = 0xFF4E9333
			} else if y >= 1 && y <= 6 && x >= 5 && x <= 10 {
				// Yellow dandelion blossom (top)
				h := texHash(x, y, 3737) % 3
				switch h {
				case 0:
					dandelionTex[y][x] = 0xFFFFEE33
				case 1:
					dandelionTex[y][x] = 0xFFFFDD00
				default:
					dandelionTex[y][x] = 0xFFFFAA00
				}
			} else {
				dandelionTex[y][x] = 0 // Cutout
			}
		}
	}
	Textures[37] = &BlockFaceTextures{Top: dandelionTex, Bottom: dandelionTex, Side: dandelionTex}

	// 20. Poppy (ID 38 - Red Rose/Poppy)
	var poppyTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if y >= 7 && (x == 7 || x == 8) {
				// Green stem (bottom)
				poppyTex[y][x] = 0xFF3D7828
			} else if y >= 2 && y <= 6 && x >= 5 && x <= 10 {
				// Red petals (top)
				if x >= 7 && x <= 8 && y >= 4 && y <= 5 {
					poppyTex[y][x] = 0xFF221111 // Dark flower core
				} else {
					h := texHash(x, y, 3838) % 3
					if h == 0 {
						poppyTex[y][x] = 0xFFE52020
					} else if h == 1 {
						poppyTex[y][x] = 0xFFC01515
					} else {
						poppyTex[y][x] = 0xFF8A0808
					}
				}
			} else {
				poppyTex[y][x] = 0 // Cutout
			}
		}
	}
	Textures[38] = &BlockFaceTextures{Top: poppyTex, Bottom: poppyTex, Side: poppyTex}

	// 21. Torch (ID 50 - Slender wooden post with glowing flame head)
	var torchTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if x >= 7 && x <= 8 {
				if y <= 10 {
					// Wooden stick
					if (x+y)%2 == 0 {
						torchTex[y][x] = 0xFF6F4F37
					} else {
						torchTex[y][x] = 0xFF8F6849
					}
				} else {
					// Glowing flame
					if y >= 14 {
						torchTex[y][x] = 0xFFFF8800 // Orange tip
					} else {
						torchTex[y][x] = 0xFFFFEE55 // Yellow flame core
					}
				}
			} else if (x == 6 || x == 9) && y >= 11 && y <= 13 {
				torchTex[y][x] = 0xAAFF8800 // Flame outer glow
			} else {
				torchTex[y][x] = 0 // Cutout
			}
		}
	}
	Textures[50] = &BlockFaceTextures{Top: torchTex, Bottom: torchTex, Side: torchTex}

	// 22. Bricks (ID 45)
	var brickTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			// Mortar seams
			isMortar := (y%4 == 0) || ((y/4)%2 == 0 && x%8 == 0) || ((y/4)%2 == 1 && (x+4)%8 == 0)
			if isMortar {
				brickTex[y][x] = 0xFFD8D2CE // Mortar gray
			} else {
				h := texHash(x, y, 4545) % 3
				switch h {
				case 0:
					brickTex[y][x] = 0xFFB35238 // Rich clay red
				case 1:
					brickTex[y][x] = 0xFF9E432C
				default:
					brickTex[y][x] = 0xFFBD5E45
				}
			}
		}
	}
	Textures[45] = &BlockFaceTextures{Top: brickTex, Bottom: brickTex, Side: brickTex}

	// 23. Obsidian (ID 49)
	var obsidianTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 4949) % 100
			if h < 65 {
				obsidianTex[y][x] = 0xFF151020 // Deep dark purple-black
			} else if h < 90 {
				obsidianTex[y][x] = 0xFF241C35 // Lustrous sheen
			} else {
				obsidianTex[y][x] = 0xFF3D2E5C // Violet crystal highlight
			}
		}
	}
	Textures[49] = &BlockFaceTextures{Top: obsidianTex, Bottom: obsidianTex, Side: obsidianTex}

	// 24. Netherrack (ID 87)
	var netherrackTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 8787) % 100
			if h < 55 {
				netherrackTex[y][x] = 0xFF6B2424 // Crimson rock
			} else if h < 85 {
				netherrackTex[y][x] = 0xFF521818
			} else {
				netherrackTex[y][x] = 0xFF853030
			}
		}
	}
	Textures[87] = &BlockFaceTextures{Top: netherrackTex, Bottom: netherrackTex, Side: netherrackTex}

	// 25. Glowstone (ID 89)
	var glowstoneTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 8989) % 100
			if h < 50 {
				glowstoneTex[y][x] = 0xFFFFD466 // Golden luminous crystalline
			} else if h < 80 {
				glowstoneTex[y][x] = 0xFFECC04D
			} else {
				glowstoneTex[y][x] = 0xFFFFF099
			}
		}
	}
	Textures[89] = &BlockFaceTextures{Top: glowstoneTex, Bottom: glowstoneTex, Side: glowstoneTex}

	// 26. End Stone (ID 121)
	var endStoneTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 121121) % 100
			if h < 60 {
				endStoneTex[y][x] = 0xFFE2E4A6 // Pale yellow lunar rock
			} else if h < 85 {
				endStoneTex[y][x] = 0xFFD4D695
			} else {
				endStoneTex[y][x] = 0xFFEFF1BC
			}
		}
	}
	Textures[121] = &BlockFaceTextures{Top: endStoneTex, Bottom: endStoneTex, Side: endStoneTex}

	// 27. Birch Log (ID 19) & Birch Leaves (ID 21)
	var birchBarkTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 1919) % 100
			if (y%3 == 0 && (x+y)%5 == 0) || h < 12 {
				birchBarkTex[y][x] = 0xFF282828 // Black flecks
			} else if h < 60 {
				birchBarkTex[y][x] = 0xFFEBEBEB // Chalky white
			} else {
				birchBarkTex[y][x] = 0xFFD8D8D8
			}
		}
	}
	Textures[19] = &BlockFaceTextures{Top: logRingsTex, Bottom: logRingsTex, Side: birchBarkTex}

	var birchLeavesTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 2121) % 100
			if h < 24 {
				birchLeavesTex[y][x] = 0
			} else if h < 60 {
				birchLeavesTex[y][x] = 0xFF659832
			} else {
				birchLeavesTex[y][x] = 0xFF7BB33B
			}
		}
	}
	Textures[21] = &BlockFaceTextures{Top: birchLeavesTex, Bottom: birchLeavesTex, Side: birchLeavesTex}

	// 28. Spruce Log (ID 22) & Spruce Leaves (ID 23)
	var spruceBarkTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 2222) % 100
			if h < 40 {
				spruceBarkTex[y][x] = 0xFF3B2716
			} else if h < 75 {
				spruceBarkTex[y][x] = 0xFF2E1E11
			} else {
				spruceBarkTex[y][x] = 0xFF4A341E
			}
		}
	}
	Textures[22] = &BlockFaceTextures{Top: logRingsTex, Bottom: logRingsTex, Side: spruceBarkTex}

	var spruceLeavesTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 2323) % 100
			if h < 22 {
				spruceLeavesTex[y][x] = 0
			} else if h < 65 {
				spruceLeavesTex[y][x] = 0xFF2D502E
			} else {
				spruceLeavesTex[y][x] = 0xFF3B683C
			}
		}
	}
	Textures[23] = &BlockFaceTextures{Top: spruceLeavesTex, Bottom: spruceLeavesTex, Side: spruceLeavesTex}

	// 29. Cactus (ID 81)
	var cactusSideTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			isSpine := (x == 3 || x == 8 || x == 13) && (y%4 == 1)
			if isSpine {
				cactusSideTex[y][x] = 0xFFF0EBE0 // Pale spine
			} else if x%3 == 0 {
				cactusSideTex[y][x] = 0xFF35681E // Ridge shadow
			} else {
				cactusSideTex[y][x] = 0xFF558C2F // Cactus green
			}
		}
	}
	Textures[81] = &BlockFaceTextures{Top: cactusSideTex, Bottom: cactusSideTex, Side: cactusSideTex}

	// 30. Dead Bush (ID 32), Fern (ID 33), Lily Pad (ID 111)
	var deadBushTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			if y <= 12 && (x+y)%3 == 0 && (x >= 3 && x <= 12) {
				deadBushTex[y][x] = 0xFF886633
			} else {
				deadBushTex[y][x] = 0
			}
		}
	}
	Textures[32] = &BlockFaceTextures{Top: deadBushTex, Bottom: deadBushTex, Side: deadBushTex}

	var fernTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			diff := x - 8
			if diff < 0 {
				diff = -diff
			}
			if diff <= (14-y)/2 && y <= 14 {
				fernTex[y][x] = 0xFF3D7828
			} else {
				fernTex[y][x] = 0
			}
		}
	}
	Textures[33] = &BlockFaceTextures{Top: fernTex, Bottom: fernTex, Side: fernTex}

	var lilyPadTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			dx := x - 8
			dy := y - 8
			if dx*dx+dy*dy <= 45 && !(dx > 2 && dy == 0) {
				lilyPadTex[y][x] = 0xFF2A591E
			} else {
				lilyPadTex[y][x] = 0
			}
		}
	}
	Textures[111] = &BlockFaceTextures{Top: lilyPadTex, Bottom: lilyPadTex, Side: lilyPadTex}

	// 31. Ores: Redstone (ID 73), Lapis (ID 74), Copper (ID 153), Quartz (ID 154)
	var redstoneTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := stoneTex[y][x]
			if (x == 4 && y == 4) || (x == 5 && y == 4) || (x == 10 && y == 11) || (x == 11 && y == 11) || (x == 7 && y == 9) {
				c = 0xFFFF1818
			}
			redstoneTex[y][x] = c
		}
	}
	Textures[73] = &BlockFaceTextures{Top: redstoneTex, Bottom: redstoneTex, Side: redstoneTex}

	var lapisTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := stoneTex[y][x]
			if (x == 6 && y == 6) || (x == 7 && y == 6) || (x == 12 && y == 8) || (x == 3 && y == 11) {
				c = 0xFF1B4AB7
			}
			lapisTex[y][x] = c
		}
	}
	Textures[74] = &BlockFaceTextures{Top: lapisTex, Bottom: lapisTex, Side: lapisTex}

	var copperTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := stoneTex[y][x]
			if (x == 5 && y == 5) || (x == 6 && y == 5) || (x == 11 && y == 10) {
				c = 0xFFE0734A // Raw copper orange
			} else if (x == 6 && y == 6) || (x == 10 && y == 10) {
				c = 0xFF4EB890 // Verdigris patina green
			}
			copperTex[y][x] = c
		}
	}
	Textures[153] = &BlockFaceTextures{Top: copperTex, Bottom: copperTex, Side: copperTex}

	var quartzTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := netherrackTex[y][x]
			if (x == 4 && y == 4) || (x == 5 && y == 4) || (x == 10 && y == 11) || (x == 11 && y == 11) || (x == 8 && y == 7) {
				c = 0xFFEDE7DC // White quartz crystals
			}
			quartzTex[y][x] = c
		}
	}
	Textures[154] = &BlockFaceTextures{Top: quartzTex, Bottom: quartzTex, Side: quartzTex}

	// 32. Mossy Cobblestone (ID 48), Monster Spawner (ID 52), Chest (ID 54)
	var mossyCobbleTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := cobbleTex[y][x]
			if (x+y)%4 == 0 || (x*y)%7 == 0 {
				c = 0xFF4A7436 // Forest moss
			}
			mossyCobbleTex[y][x] = c
		}
	}
	Textures[48] = &BlockFaceTextures{Top: mossyCobbleTex, Bottom: mossyCobbleTex, Side: mossyCobbleTex}

	var spawnerTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			isBar := x == 0 || x == 15 || y == 0 || y == 15 || x == 5 || x == 10 || y == 5 || y == 10
			if isBar {
				spawnerTex[y][x] = 0xFF242630
			} else {
				spawnerTex[y][x] = 0 // Cage air openings
			}
		}
	}
	Textures[52] = &BlockFaceTextures{Top: spawnerTex, Bottom: spawnerTex, Side: spawnerTex}

	var chestSideTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			isBorder := x == 0 || x == 15 || y == 0 || y == 15 || y == 6
			isLatch := (x == 7 || x == 8) && (y >= 5 && y <= 8)
			if isLatch {
				chestSideTex[y][x] = 0xFFC0C0C0 // Silver latch
			} else if isBorder {
				chestSideTex[y][x] = 0xFF4D381F // Dark wooden band
			} else {
				chestSideTex[y][x] = 0xFF8A6538 // Chest wood
			}
		}
	}
	Textures[54] = &BlockFaceTextures{Top: plankTex, Bottom: plankTex, Side: chestSideTex}

	// 33. Soul Sand (ID 88)
	var soulSandTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 8888) % 100
			if h < 55 {
				soulSandTex[y][x] = 0xFF523D33
			} else if h < 85 {
				soulSandTex[y][x] = 0xFF433026
			} else {
				soulSandTex[y][x] = 0xFF35251D
			}
		}
	}
	Textures[88] = &BlockFaceTextures{Top: soulSandTex, Bottom: soulSandTex, Side: soulSandTex}

	// 34. Nether Portal (ID 90) - Swirling ethereal purple with alpha
	var portalTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 9090) % 100
			if h < 45 {
				portalTex[y][x] = 0xCC7F1ED6
			} else if h < 75 {
				portalTex[y][x] = 0xDDA53EFA
			} else {
				portalTex[y][x] = 0xEE4B0D80
			}
		}
	}
	Textures[90] = &BlockFaceTextures{Top: portalTex, Bottom: portalTex, Side: portalTex}

	// 35. End Portal Frame (ID 120) & End Portal (ID 119)
	var frameTopTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			isEye := x >= 5 && x <= 10 && y >= 5 && y <= 10
			if isEye {
				if (x == 7 || x == 8) && (y == 7 || y == 8) {
					frameTopTex[y][x] = 0xFF142B24 // Eye pupil
				} else {
					frameTopTex[y][x] = 0xFF2F8569 // Teal Eye of Ender
				}
			} else {
				frameTopTex[y][x] = 0xFF3E6958 // End Portal frame dark green rim
			}
		}
	}
	Textures[120] = &BlockFaceTextures{Top: frameTopTex, Bottom: endStoneTex, Side: endStoneTex}

	var endPortalTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 119119) % 100
			if h < 8 {
				endPortalTex[y][x] = 0xFF8AE8D0 // Twinkling cosmic cyan star
			} else if h < 14 {
				endPortalTex[y][x] = 0xFFFFFFFF // White star
			} else {
				endPortalTex[y][x] = 0xFF020712 // Deep space black
			}
		}
	}
	Textures[119] = &BlockFaceTextures{Top: endPortalTex, Bottom: endPortalTex, Side: endPortalTex}

	// 36. Dragon Egg (ID 122)
	var eggTex BlockTexture
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			h := texHash(x, y, 122122) % 100
			if h < 18 {
				eggTex[y][x] = 0xFF6D219C // Radiant dragon purple fleck
			} else if h < 60 {
				eggTex[y][x] = 0xFF0C0912 // Obsidian deep black
			} else {
				eggTex[y][x] = 0xFF1C1428
			}
		}
	}
	Textures[122] = &BlockFaceTextures{Top: eggTex, Bottom: eggTex, Side: eggTex}
}

func chiseledBookshelfFrontTexture(empty, occupied [16][16]uint32, mask uint8) BlockTexture {
	front := BlockTexture(empty)
	regions := [...][4]int{
		{1, 1, 5, 7}, {6, 1, 10, 7}, {11, 1, 15, 7},
		{1, 9, 5, 15}, {6, 9, 10, 15}, {11, 9, 15, 15},
	}
	for slot, region := range regions {
		if mask&(uint8(1)<<slot) == 0 {
			continue
		}
		for y := region[1]; y < region[3]; y++ {
			for x := region[0]; x < region[2]; x++ {
				front[y][x] = occupied[y][x]
			}
		}
	}
	// The two narrow divider columns also contain book-edge pixels when either
	// neighboring slot is occupied in the vanilla full-books texture.
	for row := 0; row < 2; row++ {
		base := row * 3
		y0, y1 := 1, 7
		if row == 1 {
			y0, y1 = 9, 15
		}
		for divider := 0; divider < 2; divider++ {
			if mask&(uint8(1)<<(base+divider)) == 0 && mask&(uint8(1)<<(base+divider+1)) == 0 {
				continue
			}
			x := 5 + divider*5
			for y := y0; y < y1; y++ {
				front[y][x] = occupied[y][x]
			}
		}
	}
	return front
}

// initOfficialBlockTextures loads authentic official textures from embedded Mojang vanilla assets.
func initOfficialBlockTextures() {
	loadBlock := func(id int32, top, bottom, side string) {
		topTex, topOk := GetOfficialTexture("block", top)
		bottomTex, botOk := GetOfficialTexture("block", bottom)
		sideTex, sideOk := GetOfficialTexture("block", side)
		if topOk && botOk && sideOk {
			if top == "grass_block_top" {
				// Vanilla stores a grayscale mask for grass tint. Keep the same
				// mask and make immutable per-biome texture variants at startup;
				// mesh workers only choose a texture ID and never mutate textures.
				palette := [12][3]uint32{
					{0x5A, 0xA5, 0x3C}, // plains
					{0x55, 0xA0, 0x38}, // forest
					{0x55, 0xA0, 0x38}, // birch forest
					{0x65, 0x8A, 0x58}, // taiga
					{0xB5, 0xA7, 0x4A}, // desert
					{0x4E, 0x70, 0x36}, // swamp
					{0x7D, 0x9A, 0x75}, // mountains
					{0x62, 0x91, 0x45}, // ocean shore
					{0x45, 0x9A, 0x35}, // jungle
					{0x5A, 0xA5, 0x3C}, // nether wastes fallback
					{0x5A, 0xA5, 0x3C}, // crimson forest fallback
					{0x5A, 0xA5, 0x3C}, // warped forest fallback
				}
				for biome, tint := range palette {
					tinted := topTex
					for y := 0; y < 16; y++ {
						for x := 0; x < 16; x++ {
							grey := (topTex[y][x] >> 16) & 0xFF
							r := (grey * tint[0]) / 255
							g := (grey * tint[1]) / 255
							b := (grey * tint[2]) / 255
							tinted[y][x] = 0xFF000000 | (r << 16) | (g << 8) | b
						}
					}
					Textures[grassBiomeTextureID(int32(biome))] = &BlockFaceTextures{Top: tinted, Bottom: bottomTex, Side: sideTex}
				}
				topTex = Textures[grassBiomeTextureID(0)].Top
			}
			Textures[id] = &BlockFaceTextures{
				Top:    topTex,
				Bottom: bottomTex,
				Side:   sideTex,
			}
		}
	}

	loadSingle := func(id int32, name string) {
		loadBlock(id, name, name, name)
	}
	loadAnimatedFireFirstFrame := func(id int32, name string) {
		if frame, ok := GetOfficialTextureFirstFrame("block", name); ok {
			Textures[id] = &BlockFaceTextures{Top: frame, Bottom: frame, Side: frame}
		}
	}
	loadAnimatedFireFirstFrame(inventory.CampfireFireTextureID, "campfire_fire")
	loadAnimatedFireFirstFrame(inventory.SoulCampfireFireTextureID, "soul_campfire_fire")
	loadSingle(inventory.CampfireUnlitTextureID, "campfire_log")
	loadSingle(inventory.SoulCampfireUnlitTextureID, "soul_campfire_log_lit")
	loadSingle(inventory.LightningRodPoweredTextureID, "lightning_rod_on")

	loadSingle(1, "stone")
	loadBlock(2, "grass_block_top", "dirt", "grass_block_side")
	loadSingle(3, "dirt")
	loadSingle(4, "cobblestone")
	loadSingle(5, "oak_planks")
	loadSingle(6, "oak_sapling")
	loadSingle(inventory.ItemCobweb, "cobweb")
	loadBlock(60, "farmland", "dirt", "dirt")
	for moisture := 0; moisture <= 7; moisture++ {
		state := inventory.FarmlandBlockState(moisture)
		texture := "farmland"
		if moisture > 0 {
			texture = "farmland_moist"
		}
		loadBlock(state, texture, "dirt", "dirt")
	}
	for age := 0; age <= 7; age++ {
		state := inventory.WheatCropBlockState(age)
		loadSingle(state, fmt.Sprintf("wheat_stage%d", age))
	}
	for _, crop := range []struct {
		kind    inventory.CropKind
		texture string
	}{
		{inventory.CropCarrot, "carrots_stage"},
		{inventory.CropPotato, "potatoes_stage"},
		{inventory.CropBeetroot, "beetroots_stage"},
		{inventory.CropPumpkinStem, "pumpkin_stem"},
		{inventory.CropMelonStem, "melon_stem"},
		{inventory.CropTorchflower, "torchflower_crop_stage"},
		{inventory.CropPitcher, "pitcher_crop_bottom"},
		{inventory.CropNetherWart, "nether_wart_stage"},
	} {
		for age := 0; age <= inventory.CropMaxAge(crop.kind); age++ {
			texture := fmt.Sprintf("%s%d", crop.texture, age)
			if crop.kind == inventory.CropPumpkinStem || crop.kind == inventory.CropMelonStem {
				texture = crop.texture
			}
			if crop.kind == inventory.CropPitcher {
				texture = crop.texture
				if age > 0 {
					texture = fmt.Sprintf("pitcher_crop_bottom_stage_%d", age)
				}
			}
			if crop.kind == inventory.CropNetherWart && age > 2 {
				texture = "nether_wart_stage2"
			}
			loadSingle(inventory.CropBlockState(crop.kind, age), texture)
		}
	}
	for facing := 0; facing < 4; facing++ {
		for age := 0; age <= 2; age++ {
			state := inventory.CocoaPodBlockState(facing, age)
			loadSingle(state, fmt.Sprintf("cocoa_stage%d", age))
		}
	}
	loadSingle(7, "bedrock")
	loadBlock(24, "sandstone_top", "sandstone_bottom", "sandstone")
	loadSingle(25, "note_block")
	loadSingle(inventory.ItemStonePressurePlate, "stone")
	loadSingle(inventory.ItemOakPressurePlate, "oak_planks")
	loadSingle(inventory.ItemStoneButton, "stone")
	loadSingle(inventory.ItemOakButton, "oak_planks")
	loadSingle(inventory.ItemLever, "lever")
	loadSingle(inventory.ItemRepeater, "repeater")
	loadBlock(inventory.ItemTarget, "target_top", "target_side", "target_side")
	loadSingle(inventory.ItemComparator, "comparator")
	loadSingle(inventory.RedstoneComparatorTextureOff, "comparator")
	loadSingle(inventory.RedstoneComparatorTextureOn, "comparator_on")
	for power := 0; power <= 15; power++ {
		state := inventory.TargetBlockState(power)
		loadBlock(state, "target_top", "target_side", "target_side")
	}
	loadSingle(inventory.RedstoneWireTextureOff, "redstone_dust_line0")
	loadSingle(inventory.RedstoneWireTextureOn, "redstone_dust_line1")
	loadSingle(inventory.RedstoneRepeaterTextureOff, "repeater")
	loadSingle(inventory.RedstoneRepeaterTextureOn, "repeater_on")
	for _, block := range inventory.ExtendedBlockDefinitions() {
		if inventory.IsCushionBlock(block.RuntimeID) {
			if texture, ok := GetOfficialTexture("entity/cushion", block.TextureTop); ok {
				Textures[block.RuntimeID] = &BlockFaceTextures{Top: texture, Bottom: texture, Side: texture}
			}
		} else {
			loadBlock(block.RuntimeID, block.TextureTop, block.TextureBottom, block.TextureSide)
		}
	}
	if grindstone, ok := inventory.ExtendedBlockByID(inventory.ItemGrindstone); ok {
		loadBlock(inventory.GrindstoneLegTextureID, "dark_oak_log_top", "dark_oak_log_top", "dark_oak_log")
		loadSingle(inventory.GrindstonePivotTextureID, "grindstone_pivot")
		for face := inventory.GrindstoneFaceFloor; face <= inventory.GrindstoneFaceCeiling; face++ {
			for facing := inventory.GrindstoneFacingNorth; facing <= inventory.GrindstoneFacingWest; facing++ {
				state := inventory.GrindstoneBlockState(face, facing)
				Textures[state] = Textures[grindstone.RuntimeID]
				wheelID := inventory.GrindstoneWheelTextureID + int32(face*4+facing)
				loadBlock(wheelID, "grindstone_round", "grindstone_round", "grindstone_side")
				if wheel := Textures[wheelID]; wheel != nil {
					if round, found := GetOfficialTexture("block", "grindstone_round"); found {
						roundTexture := BlockTexture(round)
						switch face {
						case inventory.GrindstoneFaceWall:
							wheel.Top, wheel.Bottom = roundTexture, roundTexture
						default:
							if facing == inventory.GrindstoneFacingNorth || facing == inventory.GrindstoneFacingSouth {
								wheel.SideFaces[4], wheel.SideFaces[5] = &roundTexture, &roundTexture
							} else {
								wheel.SideFaces[0], wheel.SideFaces[1] = &roundTexture, &roundTexture
							}
						}
					}
				}
			}
		}
	}
	loadSingle(inventory.CauldronOuterTextureID, "cauldron_side")
	loadSingle(inventory.CauldronInnerTextureID, "cauldron_inner")
	loadSingle(inventory.CauldronBottomTextureID, "cauldron_bottom")
	loadSingle(inventory.CauldronWaterTextureID, "water_still")
	loadSingle(inventory.CauldronLavaTextureID, "lava_still")
	loadSingle(inventory.CauldronSnowTextureID, "powder_snow")
	if detector, ok := inventory.ExtendedBlockByID(inventory.ItemDaylightDetector); ok {
		for inverted := false; ; inverted = true {
			for power := 0; power <= 15; power++ {
				state := inventory.DaylightDetectorBlockState(power, inverted)
				top := detector.TextureTop
				if inverted {
					top = "daylight_detector_inverted_top"
				}
				loadBlock(state, top, detector.TextureBottom, detector.TextureSide)
			}
			if inverted {
				break
			}
		}
	}
	if loom, ok := inventory.ExtendedBlockByID(inventory.ItemLoom); ok {
		front, frontOK := GetOfficialTexture("block", loom.TextureItem)
		frontFaces := [...]int{5, 0, 4, 1} // north, east, south, west
		for facing := inventory.LoomFacingNorth; facing <= inventory.LoomFacingWest; facing++ {
			state := inventory.LoomBlockState(facing)
			loadBlock(state, loom.TextureTop, loom.TextureBottom, loom.TextureSide)
			if faces := Textures[state]; frontOK && faces != nil {
				frontTexture := BlockTexture(front)
				faces.SideFaces[frontFaces[facing]] = &frontTexture
			}
		}
	}
	if bookshelf, ok := inventory.ExtendedBlockByID(inventory.ItemChiseledBookshelf); ok {
		if empty, emptyOK := GetOfficialTexture("block", "chiseled_bookshelf_empty"); emptyOK {
			if occupied, occupiedOK := GetOfficialTexture("block", "chiseled_bookshelf_occupied"); occupiedOK {
				if top, topOK := GetOfficialTexture("block", bookshelf.TextureTop); topOK {
					if bottom, bottomOK := GetOfficialTexture("block", bookshelf.TextureBottom); bottomOK {
						if side, sideOK := GetOfficialTexture("block", bookshelf.TextureSide); sideOK {
							frontFaces := [...]int{5, 0, 4, 1} // north, east, south, west
							for facing := 0; facing < 4; facing++ {
								for mask := uint8(0); mask < 1<<inventory.ChiseledBookshelfSlotCount; mask++ {
									state := inventory.ChiseledBookshelfBlockState(facing, mask)
									textures := &BlockFaceTextures{Top: top, Bottom: bottom, Side: side}
									frontTexture := chiseledBookshelfFrontTexture(empty, occupied, mask)
									textures.SideFaces[frontFaces[facing]] = &frontTexture
									Textures[state] = textures
								}
							}
						}
					}
				}
			}
		}
	}
	for index := 0; index < 13; index++ {
		itemID := inventory.FirstSignItem + int32(index*2)
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			continue
		}
		for rotation := 0; rotation < 16; rotation++ {
			for _, wet := range []bool{false, true} {
				state := inventory.SignBlockState(itemID, rotation, 0, false, wet)
				loadBlock(state, definition.TextureTop, definition.TextureBottom, definition.TextureSide)
			}
		}
		for facing := inventory.SignFacingNorth; facing <= inventory.SignFacingEast; facing++ {
			for _, wet := range []bool{false, true} {
				state := inventory.SignBlockState(itemID, 0, facing, true, wet)
				loadBlock(state, definition.TextureTop, definition.TextureBottom, definition.TextureSide)
			}
		}
	}
	for index := 0; index < 13; index++ {
		itemID := inventory.FirstSignItem + int32(index*2+1)
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			continue
		}
		for rotation := 0; rotation < 16; rotation++ {
			for _, attached := range []bool{false, true} {
				for _, wet := range []bool{false, true} {
					state := inventory.HangingSignBlockState(itemID, rotation, attached, wet)
					loadBlock(state, definition.TextureTop, definition.TextureBottom, definition.TextureSide)
				}
			}
		}
		for facing := inventory.SignFacingNorth; facing <= inventory.SignFacingEast; facing++ {
			for _, wet := range []bool{false, true} {
				state := inventory.WallHangingSignBlockState(itemID, facing, wet)
				loadBlock(state, definition.TextureTop, definition.TextureBottom, definition.TextureSide)
			}
		}
	}
	barrelFaces := map[inventory.BarrelFacing]int{
		inventory.BarrelFacingDown: 3, inventory.BarrelFacingUp: 2,
		inventory.BarrelFacingNorth: 5, inventory.BarrelFacingSouth: 4,
		inventory.BarrelFacingWest: 1, inventory.BarrelFacingEast: 0,
	}
	for facing := inventory.BarrelFacingDown; facing <= inventory.BarrelFacingEast; facing++ {
		for _, open := range []bool{false, true} {
			state := inventory.BarrelBlockState(facing, open)
			loadBlock(state, "barrel_top", "barrel_bottom", "barrel_side")
			textures := Textures[state]
			if textures == nil {
				continue
			}
			lidName := "barrel_top"
			if open {
				lidName = "barrel_top_open"
			}
			lid, ok := GetOfficialTexture("block", lidName)
			if !ok {
				continue
			}
			faceTexture := BlockTexture(lid)
			switch facing {
			case inventory.BarrelFacingUp:
				textures.Top = faceTexture
			case inventory.BarrelFacingDown:
				textures.Bottom = faceTexture
			default:
				face := barrelFaces[facing]
				textures.SideFaces[face] = &faceTexture
			}
		}
	}
	for level := 0; level <= 8; level++ {
		state := inventory.ComposterBlockState(level)
		definition, _ := inventory.ExtendedBlockByID(inventory.ItemComposter)
		loadBlock(state, inventory.ComposterTopTexture(level), definition.TextureBottom, definition.TextureSide)
	}
	for facing := 0; facing < 5; facing++ {
		for _, enabled := range []bool{false, true} {
			state := inventory.HopperBlockState(facing, enabled)
			loadBlock(state, "hopper_top", "hopper_outside", "hopper_outside")
		}
	}
	// The vanilla dried-ghast and sniffer-egg block models have a different
	// texture on each horizontal face. ExtendedBlockDefinition currently stores
	// one generic side texture, so install the four directional overrides here.
	for _, directional := range []struct {
		blockID int32
		prefix  string
	}{
		{inventory.ItemDriedGhast, "dried_ghast_hydration_0"},
		{inventory.ItemSnifferEgg, "sniffer_egg_not_cracked"},
	} {
		textures := Textures[directional.blockID]
		if textures == nil {
			continue
		}
		for _, side := range []struct {
			face int
			name string
		}{
			{0, "east"}, {1, "west"}, {4, "south"}, {5, "north"},
		} {
			if image, ok := GetOfficialTexture("block", directional.prefix+"_"+side.name); ok {
				sideTexture := BlockTexture(image)
				textures.SideFaces[side.face] = &sideTexture
			}
		}
	}
	if cakeTop, topOK := GetOfficialTexture("block", "cake_top"); topOK {
		if cakeBottom, bottomOK := GetOfficialTexture("block", "cake_bottom"); bottomOK {
			if cakeSide, sideOK := GetOfficialTexture("block", "cake_side"); sideOK {
				if cakeInner, innerOK := GetOfficialTexture("block", "cake_inner"); innerOK {
					for bites := 0; bites <= 6; bites++ {
						textures := &BlockFaceTextures{Top: cakeTop, Bottom: cakeBottom, Side: cakeSide}
						if bites > 0 {
							inner := BlockTexture(cakeInner)
							textures.SideFaces[1] = &inner // bitten end is the west (-X) face.
						}
						Textures[inventory.CakeBlockState(bites)] = textures
					}
				}
			}
		}
	}
	for hatch := 0; hatch <= 2; hatch++ {
		name := [...]string{"turtle_egg", "turtle_egg_slightly_cracked", "turtle_egg_very_cracked"}[hatch]
		loadSingle(inventory.TurtleEggTextureBase+int32(hatch), name)
	}
	for down := 0; down < 2; down++ {
		for thickness := inventory.DripstoneTip; thickness <= inventory.DripstoneBase; thickness++ {
			for _, wet := range []bool{false, true} {
				state := inventory.PointedDripstoneBlockState(down == 1, thickness, wet)
				name := inventory.PointedDripstoneSegmentTexture(state)
				if texture, ok := GetOfficialTexture("block", name); ok {
					Textures[state] = &BlockFaceTextures{Top: texture, Bottom: texture, Side: texture}
				}
			}
		}
	}
	for _, itemID := range []int32{inventory.ItemBeeNest, inventory.ItemBeehive} {
		frontName, honeyName := "bee_nest_front", "bee_nest_front_honey"
		if itemID == inventory.ItemBeehive {
			frontName, honeyName = "beehive_front", "beehive_front_honey"
		}
		for facing := 0; facing < 4; facing++ {
			for honey := 0; honey <= 5; honey++ {
				state := inventory.BeeHiveBlockState(itemID, facing, honey)
				block, ok := inventory.ExtendedBlockByID(itemID)
				if !ok {
					continue
				}
				top, topOK := GetOfficialTexture("block", block.TextureTop)
				bottom, bottomOK := GetOfficialTexture("block", block.TextureBottom)
				side, sideOK := GetOfficialTexture("block", block.TextureSide)
				frontTextureName := frontName
				if honey > 0 {
					frontTextureName = honeyName
				}
				front, frontOK := GetOfficialTexture("block", frontTextureName)
				if !topOK || !bottomOK || !sideOK || !frontOK {
					continue
				}
				textures := &BlockFaceTextures{Top: top, Bottom: bottom, Side: side}
				frontFace := [...]int{5, 0, 4, 1}[facing] // north, east, south, west
				frontTexture := BlockTexture(front)
				textures.SideFaces[frontFace] = &frontTexture
				Textures[state] = textures
			}
		}
	}
	for _, itemID := range []int32{inventory.ItemFurnace, inventory.ItemSmoker, inventory.ItemBlastFurnace} {
		topName, bottomName, sideName, frontName, litFrontName := "furnace_top", "furnace_top", "furnace_side", "furnace_front", "furnace_front_on"
		if block, ok := inventory.ExtendedBlockByID(itemID); ok {
			topName, bottomName, sideName = block.TextureTop, block.TextureBottom, block.TextureSide
			frontName = block.TextureItem
			if itemID == inventory.ItemSmoker {
				litFrontName = "smoker_front_on"
			} else if itemID == inventory.ItemBlastFurnace {
				litFrontName = "blast_furnace_front_on"
			}
		}
		top, topOK := GetOfficialTexture("block", topName)
		bottom, bottomOK := GetOfficialTexture("block", bottomName)
		side, sideOK := GetOfficialTexture("block", sideName)
		front, frontOK := GetOfficialTexture("block", frontName)
		litFront, litFrontOK := GetOfficialTexture("block", litFrontName)
		if !topOK || !bottomOK || !sideOK || !frontOK || !litFrontOK {
			continue
		}
		for facing := 0; facing < 4; facing++ {
			for _, lit := range []bool{false, true} {
				state := inventory.FurnaceBlockState(itemID, facing, lit)
				textures := &BlockFaceTextures{Top: top, Bottom: bottom, Side: side}
				frontFace := [...]int{5, 0, 4, 1}[facing] // north, east, south, west
				frontTexture := BlockTexture(front)
				if lit {
					frontTexture = BlockTexture(litFront)
				}
				textures.SideFaces[frontFace] = &frontTexture
				Textures[state] = textures
			}
		}
	}
	for down := 0; down < 2; down++ {
		for thickness := inventory.DripstoneTip; thickness <= inventory.DripstoneBase; thickness++ {
			for _, wet := range []bool{false, true} {
				state := inventory.SulfurSpikeBlockState(down == 1, thickness, wet)
				if texture, ok := GetOfficialTexture("block", inventory.SulfurSpikeSegmentTexture(state)); ok {
					Textures[state] = &BlockFaceTextures{Top: texture, Bottom: texture, Side: texture}
				}
			}
		}
	}
	for down := 0; down < 2; down++ {
		for thickness := inventory.DripstoneTip; thickness <= inventory.DripstoneBase; thickness++ {
			for _, attached := range []bool{false, true} {
				state := inventory.IcicleBlockState(down == 1, thickness, attached)
				if texture, ok := GetOfficialTexture("block", inventory.IcicleSegmentTexture(state)); ok {
					Textures[state] = &BlockFaceTextures{Top: texture, Bottom: texture, Side: texture}
				}
			}
		}
	}
	loadSingle(inventory.SporeBlossomStemTextureID, "spore_blossom_base")
	loadSingle(inventory.SmallDripleafStemTopTextureID, "small_dripleaf_stem_top")
	loadSingle(inventory.SmallDripleafStemBottomTextureID, "small_dripleaf_stem_bottom")
	loadSingle(inventory.SmallDripleafSideTextureID, "small_dripleaf_side")
	loadSingle(inventory.SmallDripleafTopTextureID, "small_dripleaf_top")
	loadSingle(inventory.BigDripleafStemTextureID, "big_dripleaf_stem")
	loadSingle(inventory.BigDripleafSideTextureID, "big_dripleaf_side")
	loadSingle(inventory.BigDripleafTopTextureID, "big_dripleaf_top")
	loadSingle(inventory.BigDripleafTipTextureID, "big_dripleaf_tip")
	for facing := 0; facing < 4; facing++ {
		for upper := 0; upper < 2; upper++ {
			for _, waterlogged := range []bool{false, true} {
				state := inventory.SmallDripleafBlockState(facing, upper == 1, waterlogged)
				Textures[state] = &BlockFaceTextures{
					Top:    Textures[inventory.SmallDripleafStemTopTextureID].Top,
					Bottom: Textures[inventory.SmallDripleafStemBottomTextureID].Bottom,
					Side:   Textures[inventory.SmallDripleafSideTextureID].Side,
				}
			}
		}
	}
	for facing := 0; facing < 4; facing++ {
		for _, wet := range []bool{false, true} {
			stemState := inventory.BigDripleafStemBlockState(facing, wet)
			Textures[stemState] = &BlockFaceTextures{
				Top:    Textures[inventory.BigDripleafStemTextureID].Top,
				Bottom: Textures[inventory.BigDripleafTipTextureID].Bottom,
				Side:   Textures[inventory.BigDripleafStemTextureID].Side,
			}
			for tilt := inventory.BigDripleafTiltNone; tilt <= inventory.BigDripleafTiltFull; tilt++ {
				headState := inventory.BigDripleafHeadBlockState(facing, tilt, wet)
				Textures[headState] = &BlockFaceTextures{
					Top:    Textures[inventory.BigDripleafTopTextureID].Top,
					Bottom: Textures[inventory.BigDripleafTipTextureID].Bottom,
					Side:   Textures[inventory.BigDripleafSideTextureID].Side,
				}
			}
		}
	}
	loadSingle(inventory.PinkPetalsStemTextureID, "pink_petals_stem")
	loadSingle(inventory.WildflowersStemTextureID, "wildflowers_stem")
	loadSingle(inventory.BambooSmallLeavesTextureID, "bamboo_small_leaves")
	loadSingle(inventory.BambooLargeLeavesTextureID, "bamboo_large_leaves")
	loadSingle(inventory.WeepingVinesPlantTextureID, "weeping_vines_plant")
	loadSingle(inventory.TwistingVinesPlantTextureID, "twisting_vines_plant")
	loadSingle(inventory.CaveVinesTextureHead, "cave_vines")
	loadSingle(inventory.CaveVinesTextureHeadLit, "cave_vines_lit")
	loadSingle(inventory.CaveVinesTexturePlant, "cave_vines_plant")
	loadSingle(inventory.CaveVinesTexturePlantLit, "cave_vines_plant_lit")
	loadSingle(inventory.ItemChorusPlant, "chorus_plant")
	loadSingle(inventory.ItemChorusFlower, "chorus_flower")
	loadSingle(inventory.ChorusFlowerStateBase+5, "chorus_flower_dead")
	for _, block := range inventory.ExtendedBlockDefinitions() {
		if !inventory.IsTallFlowerItem(block.RuntimeID) {
			continue
		}
		upperState, _ := inventory.TallFlowerBlockState(block.RuntimeID, true)
		loadBlock(upperState, block.TextureTop, block.TextureTop, block.TextureTop)
	}
	for itemID := inventory.FirstColoredBedItem; itemID <= inventory.LastColoredBedItem; itemID++ {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			continue
		}
		for facing := 0; facing < 4; facing++ {
			for _, head := range []bool{false, true} {
				state := inventory.BedBlockState(itemID, facing, head)
				half := "foot"
				if head {
					half = "head"
				}
				texturePrefix := definition.TextureTop[:len(definition.TextureTop)-len("_bed_head_up")]
				loadBlock(state, texturePrefix+"_bed_"+half+"_up", "bed_down", texturePrefix+"_bed_"+half+"_east")
				bedTextures := Textures[state]
				if bedTextures != nil {
					modelSides := map[int]string{0: texturePrefix + "_bed_" + half + "_east", 1: texturePrefix + "_bed_" + half + "_west"}
					if head {
						modelSides[5] = "bed_head_north"
					} else {
						modelSides[4] = texturePrefix + "_bed_foot_south"
					}
					for modelFace, textureName := range modelSides {
						if side, found := GetOfficialTexture("block", textureName); found {
							directionalTexture := BlockTexture(side)
							worldFace := bedModelWorldFace(modelFace, facing)
							bedTextures.SideFaces[worldFace] = &directionalTexture
						}
					}
				}
			}
		}
	}
	for facing := 0; facing < 4; facing++ {
		for _, head := range []bool{false, true} {
			state := inventory.StrawBedBlockState(inventory.ItemStrawBed, facing, head)
			loadBlock(state, "straw_bed_particle", "straw_bed_particle", "straw_bed_particle")
		}
	}
	for facing := 0; facing < 4; facing++ {
		for age := 0; age <= 1; age++ {
			stateID := inventory.ShelfMushroomBlockState(facing, age)
			texture := "shelf_mushroom_stage0"
			if age == 1 {
				texture = "shelf_mushroom_stage1"
			}
			loadBlock(stateID, texture, texture, texture)
		}
	}
	for _, candle := range inventory.ExtendedBlockDefinitions() {
		if !inventory.IsCandleItem(candle.RuntimeID) {
			continue
		}
		for count := 1; count <= 4; count++ {
			for _, lit := range []bool{false, true} {
				stateID := inventory.CandleBlockState(candle.RuntimeID, count, lit)
				texture := candle.TextureSide
				if lit {
					texture += "_lit"
				}
				loadBlock(stateID, texture, texture, texture)
			}
		}
	}
	for _, door := range inventory.ModernWoodDoorItemDefinitions() {
		loadBlock(door.RuntimeID, door.TextureTop, door.TextureBottom, door.TextureSide)
		for facing := 0; facing < 4; facing++ {
			for _, open := range []bool{false, true} {
				for _, hinge := range []bool{false, true} {
					for _, upper := range []bool{false, true} {
						stateID := inventory.WoodDoorBlockState(door.RuntimeID, facing, open, hinge, upper)
						texture := door.TextureBottom
						if upper {
							texture = door.TextureTop
						}
						loadBlock(stateID, texture, texture, texture)
					}
				}
			}
		}
	}
	loadSingle(35, "white_wool")
	for colorIndex := 0; colorIndex < 16; colorIndex++ {
		itemID := inventory.FirstColoredBannerItem + int32(colorIndex)
		item, ok := inventory.ModernCreativeItemByID(itemID)
		if !ok {
			continue
		}
		color := strings.TrimSuffix(item.Texture, "_banner")
		loadSingle(inventory.ColoredBannerTextureBase+int32(colorIndex), color+"_wool")
	}
	loadSingle(43, "stone")
	loadBlock(44, "smooth_stone", "smooth_stone", "smooth_stone_slab_side")
	loadSingle(126, "oak_planks")
	loadSingle(12, "sand")
	loadSingle(13, "gravel")
	loadSingle(14, "gold_ore")
	loadSingle(15, "iron_ore")
	loadSingle(16, "coal_ore")
	loadBlock(17, "oak_log_top", "oak_log_top", "oak_log")
	loadSingle(18, "oak_leaves")
	loadSingle(20, "glass")
	loadSingle(37, "dandelion")
	loadSingle(38, "poppy")
	loadSingle(45, "bricks")
	loadBlock(46, "tnt_top", "tnt_bottom", "tnt_side")
	loadSingle(49, "obsidian")
	loadSingle(50, "torch")
	loadSingle(75, "redstone_torch_off")
	loadSingle(76, "redstone_torch")
	loadSingle(56, "diamond_ore")
	loadSingle(57, "diamond_block")
	loadBlock(58, "crafting_table_top", "oak_planks", "crafting_table_side")
	loadBlock(61, "furnace_top", "furnace_top", "furnace_front")
	loadSingle(65, "ladder")
	loadSingle(79, "ice")
	loadSingle(inventory.BrittleIceTextureBase, "brittle_ice_0")
	loadSingle(inventory.BrittleIceTextureBase+1, "brittle_ice_1")
	loadSingle(inventory.BrittleIceTextureBase+2, "brittle_ice_2")
	loadSingle(inventory.BrittleIceTextureBase+3, "brittle_ice_3")
	loadSingle(80, "snow")
	loadSingle(82, "clay")
	loadSingle(83, "sugar_cane")
	loadBlock(86, "pumpkin_top", "pumpkin_top", "pumpkin_side")
	loadBlock(84, "jukebox_top", "jukebox_top", "jukebox_side")
	loadSingle(91, "jack_o_lantern")
	loadSingle(123, "redstone_lamp")
	loadSingle(124, "redstone_lamp_on")
	loadSingle(129, "emerald_ore")
	loadSingle(133, "emerald_block")
	loadSingle(138, "beacon")
	loadSingle(152, "redstone_block")
	loadSingle(165, "slime_block")
	loadSingle(168, "prismarine")
	loadSingle(169, "sea_lantern")
	loadBlock(170, "hay_block_top", "hay_block_top", "hay_block_side")
	loadSingle(87, "netherrack")
	loadSingle(88, "soul_sand")
	loadSingle(89, "glowstone")
	loadSingle(98, "stone_bricks")
	loadSingle(112, "nether_bricks")
	loadBlock(103, "melon_top", "melon_top", "melon_side")
	loadSingle(121, "end_stone")
	loadBlock(155, "quartz_block_top", "quartz_block_bottom", "quartz_block_side")
	loadSingle(159, "white_terracotta")
	loadSingle(172, "terracotta")
	loadSingle(173, "coal_block")
	loadSingle(174, "packed_ice")
	loadBlock(179, "red_sandstone_top", "red_sandstone_bottom", "red_sandstone")
	for _, fluid := range []struct {
		ids         [2]int32
		still, flow string
	}{
		{ids: [2]int32{8, 9}, still: "water_still", flow: "water_flow"},
		{ids: [2]int32{10, 11}, still: "lava_still", flow: "lava_flow"},
	} {
		top, topOK := GetOfficialTextureFirstFrame("block", fluid.still)
		side, sideOK := GetOfficialTextureFirstFrame("block", fluid.flow)
		if !topOK || !sideOK {
			continue
		}
		for _, id := range fluid.ids {
			Textures[id] = &BlockFaceTextures{Top: top, Bottom: top, Side: side}
			stillFrames, stillOK := GetOfficialTextureFrames("block", fluid.still)
			flowFrames, flowOK := GetOfficialTextureFrames("block", fluid.flow)
			if stillOK && flowOK && len(stillFrames) > 0 && len(flowFrames) > 0 {
				stillDuration, stillOrder := GetOfficialTextureAnimationMetadata("block", fluid.still)
				flowDuration, flowOrder := GetOfficialTextureAnimationMetadata("block", fluid.flow)
				stillOrder = validFluidFrameOrder(stillOrder, len(stillFrames))
				flowOrder = validFluidFrameOrder(flowOrder, len(flowFrames))
				animation := fluidAnimationTextures{
					still: make([]BlockTexture, len(stillFrames)), flow: make([]BlockTexture, len(flowFrames)),
					stillFrameOrder: stillOrder, flowFrameOrder: flowOrder,
					stillFrameDuration: int64(stillDuration), flowFrameDuration: int64(flowDuration),
				}
				for index, frame := range stillFrames {
					animation.still[index] = BlockTexture(frame)
				}
				for index, frame := range flowFrames {
					animation.flow[index] = BlockTexture(frame)
				}
				fluidAnimations[id] = animation
			}
		}
	}
	initWaterBiomeTextures()
	initLeafBiomeTextures()
	initPistonTextures()
	initRespawnAnchorTextures()
	initObserverTextures()
	initDispenserTextures()
	initCrafterTextures()
	initVaultTextures()
}

func initWaterBiomeTextures() {
	base, exists := Textures[8]
	animation, animated := fluidAnimations[8]
	if !exists || !animated {
		return
	}
	// These colors approximate Java's water colormap for the project's biome
	// registry. Keep every variant immutable after startup so mesh workers can
	// safely select it without changing shared texture pixels.
	palette := [12][3]uint32{
		{63, 118, 228}, // plains
		{63, 118, 228}, // forest
		{63, 118, 228}, // birch forest
		{57, 90, 145},  // taiga
		{63, 118, 228}, // desert
		{97, 123, 100}, // swamp
		{63, 118, 228}, // mountains
		{63, 118, 228}, // ocean
		{63, 118, 228}, // jungle
		{63, 118, 228}, // nether wastes fallback
		{63, 118, 228}, // crimson forest fallback
		{63, 118, 228}, // warped forest fallback
	}
	tint := func(source BlockTexture, color [3]uint32) BlockTexture {
		var result BlockTexture
		for y := range source {
			for x, pixel := range source[y] {
				alpha := pixel >> 24
				r := ((pixel >> 16) & 0xFF) * color[0] / 255
				g := ((pixel >> 8) & 0xFF) * color[1] / 255
				b := (pixel & 0xFF) * color[2] / 255
				result[y][x] = alpha<<24 | r<<16 | g<<8 | b
			}
		}
		return result
	}
	for biome, color := range palette {
		id := waterBiomeTextureID(int32(biome))
		Textures[id] = &BlockFaceTextures{
			Top: tint(base.Top, color), Bottom: tint(base.Bottom, color), Side: tint(base.Side, color),
		}
		colored := fluidAnimationTextures{
			still: make([]BlockTexture, len(animation.still)), flow: make([]BlockTexture, len(animation.flow)),
			stillFrameOrder:    append([]int(nil), animation.stillFrameOrder...),
			flowFrameOrder:     append([]int(nil), animation.flowFrameOrder...),
			stillFrameDuration: animation.stillFrameDuration, flowFrameDuration: animation.flowFrameDuration,
		}
		for index, frame := range animation.still {
			colored.still[index] = tint(frame, color)
		}
		for index, frame := range animation.flow {
			colored.flow[index] = tint(frame, color)
		}
		fluidAnimations[id] = colored
	}
}

func initLeafBiomeTextures() {
	// The project does not model climate transitions yet; these tint values
	// approximate the colors of the implemented biome types. Birch, spruce,
	// cherry and pale-oak leaves are deliberately excluded because Java gives
	// those families fixed colors rather than the biome foliage colormap.
	palette := [12][3]uint32{
		{0x48, 0xB5, 0x18}, // plains
		{0x51, 0xAC, 0x20}, // forest
		{0x51, 0xAC, 0x20}, // birch forest
		{0x69, 0x92, 0x5B}, // taiga
		{0x56, 0xA9, 0x24}, // desert
		{0x6A, 0x70, 0x39}, // swamp
		{0x48, 0xB5, 0x18}, // mountains
		{0x48, 0xB5, 0x18}, // ocean
		{0x35, 0xC0, 0x25}, // jungle
		{0x48, 0xB5, 0x18}, // nether wastes fallback
		{0x48, 0xB5, 0x18}, // crimson forest fallback
		{0x48, 0xB5, 0x18}, // warped forest fallback
	}
	tint := func(source BlockTexture, color [3]uint32) BlockTexture {
		var result BlockTexture
		for y := range source {
			for x, pixel := range source[y] {
				alpha := pixel >> 24
				r := ((pixel >> 16) & 0xFF) * color[0] / 255
				g := ((pixel >> 8) & 0xFF) * color[1] / 255
				b := (pixel & 0xFF) * color[2] / 255
				result[y][x] = alpha<<24 | r<<16 | g<<8 | b
			}
		}
		return result
	}
	for _, textureID := range biomeTintedLeafTextures {
		base, exists := Textures[textureID]
		if !exists {
			continue
		}
		for biome, color := range palette {
			variant := &BlockFaceTextures{
				Top: tint(base.Top, color), Bottom: tint(base.Bottom, color), Side: tint(base.Side, color),
			}
			for face, override := range base.SideFaces {
				if override != nil {
					overrideCopy := tint(*override, color)
					variant.SideFaces[face] = &overrideCopy
				}
			}
			Textures[leafBiomeTextureID(textureID, int32(biome))] = variant
		}
	}
}

func initCrossBiomeTextures() {
	palette := [12][3]uint32{
		{0x48, 0xB5, 0x18}, {0x51, 0xAC, 0x20}, {0x51, 0xAC, 0x20},
		{0x69, 0x92, 0x5B}, {0x56, 0xA9, 0x24}, {0x6A, 0x70, 0x39},
		{0x48, 0xB5, 0x18}, {0x48, 0xB5, 0x18}, {0x35, 0xC0, 0x25},
		{0x48, 0xB5, 0x18}, {0x48, 0xB5, 0x18}, {0x48, 0xB5, 0x18},
	}
	tint := func(source BlockTexture, color [3]uint32) BlockTexture {
		var result BlockTexture
		for y := range source {
			for x, pixel := range source[y] {
				alpha := pixel >> 24
				r := ((pixel >> 16) & 0xFF) * color[0] / 255
				g := ((pixel >> 8) & 0xFF) * color[1] / 255
				b := (pixel & 0xFF) * color[2] / 255
				result[y][x] = alpha<<24 | r<<16 | g<<8 | b
			}
		}
		return result
	}
	for _, textureID := range biomeTintedCrossTextures {
		base := Textures[textureID]
		if base == nil {
			continue
		}
		for biome, color := range palette {
			variant := &BlockFaceTextures{
				Top: tint(base.Top, color), Bottom: tint(base.Bottom, color), Side: tint(base.Side, color),
			}
			for face, override := range base.SideFaces {
				if override != nil {
					overrideCopy := tint(*override, color)
					variant.SideFaces[face] = &overrideCopy
				}
			}
			Textures[crossBiomeTextureID(textureID, int32(biome))] = variant
		}
	}
}

func validFluidFrameOrder(order []int, frameCount int) []int {
	if frameCount <= 0 || len(order) == 0 || len(order) > maxTextureFrameCount {
		order = make([]int, frameCount)
		for index := range order {
			order[index] = index
		}
		return order
	}
	for _, frame := range order {
		if frame < 0 || frame >= frameCount {
			order = make([]int, frameCount)
			for index := range order {
				order[index] = index
			}
			return order
		}
	}
	return order
}

// initVaultTextures maps all facing/ominous/vault_state combinations from the
// Java blockstate definition to their official face textures.
func initVaultTextures() {
	worldFaces := [...]inventory.VaultFacing{
		inventory.VaultFacingEast, inventory.VaultFacingWest, 255,
		255, inventory.VaultFacingSouth, inventory.VaultFacingNorth,
	}
	for facing := inventory.VaultFacingNorth; facing <= inventory.VaultFacingWest; facing++ {
		for _, ominous := range []bool{false, true} {
			for state := inventory.VaultStateInactive; state <= inventory.VaultStateEjecting; state++ {
				suffix := ""
				if ominous {
					suffix = "_ominous"
				}
				topName := "vault_top" + suffix
				if state == inventory.VaultStateEjecting {
					topName = "vault_top_ejecting" + suffix
				}
				bottom, bottomOK := GetOfficialTexture("block", "vault_bottom"+suffix)
				top, topOK := GetOfficialTexture("block", topName)
				frontPrefix, sidePrefix := "vault_front_off", "vault_side_off"
				switch state {
				case inventory.VaultStateActive, inventory.VaultStateUnlocking:
					frontPrefix, sidePrefix = "vault_front_on", "vault_side_on"
				case inventory.VaultStateEjecting:
					frontPrefix, sidePrefix = "vault_front_ejecting", "vault_side_on"
				}
				front, frontOK := GetOfficialTexture("block", frontPrefix+suffix)
				side, sideOK := GetOfficialTexture("block", sidePrefix+suffix)
				if !topOK || !bottomOK || !frontOK || !sideOK {
					continue
				}
				frontTexture, sideTexture := BlockTexture(front), BlockTexture(side)
				texture := &BlockFaceTextures{Top: BlockTexture(top), Bottom: BlockTexture(bottom), Side: sideTexture}
				for face, worldFacing := range worldFaces {
					if worldFacing == facing {
						texture.SideFaces[face] = &frontTexture
					} else if worldFacing != 255 {
						texture.SideFaces[face] = &sideTexture
					}
				}
				blockState := inventory.VaultBlockState(facing, ominous, state)
				Textures[blockState] = texture
				if facing == inventory.VaultFacingNorth && !ominous && state == inventory.VaultStateInactive {
					Textures[inventory.ItemVault] = texture
				}
			}
		}
	}
}

func initCrafterTextures() {
	front, frontOK := GetOfficialTexture("block", "crafter_north")
	north, northOK := GetOfficialTexture("block", "crafter_north")
	east, eastOK := GetOfficialTexture("block", "crafter_east")
	south, southOK := GetOfficialTexture("block", "crafter_south")
	west, westOK := GetOfficialTexture("block", "crafter_west")
	top, topOK := GetOfficialTexture("block", "crafter_top")
	bottom, bottomOK := GetOfficialTexture("block", "crafter_bottom")
	if !frontOK || !northOK || !eastOK || !southOK || !westOK || !topOK || !bottomOK {
		return
	}
	frontTexture := BlockTexture(front)
	baseTop := BlockTexture(top)
	baseBottom := BlockTexture(bottom)
	baseSides := [...]BlockTexture{BlockTexture(east), BlockTexture(west), BlockTexture(north), BlockTexture(south), BlockTexture(west), BlockTexture(north)}
	worldFaces := [...]inventory.CrafterFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := inventory.CrafterBlockState(facing, triggered)
			texture := &BlockFaceTextures{Top: baseTop, Bottom: baseBottom, Side: BlockTexture(west)}
			for face := 0; face < len(worldFaces); face++ {
				worldFacing := worldFaces[face]
				if worldFacing == inventory.PistonFacingUp || worldFacing == inventory.PistonFacingDown {
					continue
				}
				faceTexture := baseSides[face]
				if worldFacing == facing {
					faceTexture = frontTexture
				}
				texture.SideFaces[face] = &faceTexture
			}
			if facing == inventory.PistonFacingUp {
				texture.Top = frontTexture
			} else if facing == inventory.PistonFacingDown {
				texture.Bottom = frontTexture
			}
			Textures[state] = texture
			if facing == inventory.PistonFacingNorth && !triggered {
				Textures[inventory.ItemCrafter] = texture
			}
		}
	}
}

func initDispenserTextures() {
	front, frontOK := GetOfficialTexture("block", "dispenser_front")
	frontVertical, verticalOK := GetOfficialTexture("block", "dispenser_front_vertical")
	top, topOK := GetOfficialTexture("block", "furnace_top")
	side, sideOK := GetOfficialTexture("block", "furnace_side")
	if !frontOK || !verticalOK || !topOK || !sideOK {
		return
	}
	frontTexture := BlockTexture(front)
	frontVerticalTexture := BlockTexture(frontVertical)
	topTexture := BlockTexture(top)
	sideTexture := BlockTexture(side)
	worldFaces := [...]inventory.DispenserFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
		for _, triggered := range []bool{false, true} {
			state := inventory.DispenserBlockState(facing, triggered)
			texture := &BlockFaceTextures{Top: topTexture, Bottom: topTexture, Side: sideTexture}
			if facing == inventory.PistonFacingUp {
				texture.Top = frontVerticalTexture
			} else if facing == inventory.PistonFacingDown {
				texture.Bottom = frontVerticalTexture
			}
			for face, worldFacing := range worldFaces {
				if worldFacing == facing {
					faceTexture := &frontTexture
					if facing == inventory.PistonFacingUp || facing == inventory.PistonFacingDown {
						faceTexture = &frontVerticalTexture
					}
					texture.SideFaces[face] = faceTexture
				}
			}
			Textures[state] = texture
			if facing == inventory.PistonFacingNorth && !triggered {
				Textures[inventory.ItemDispenser] = texture
			}
		}
	}
}

func initObserverTextures() {
	front, frontOK := GetOfficialTexture("block", "observer_front")
	back, backOK := GetOfficialTexture("block", "observer_back")
	backOn, backOnOK := GetOfficialTexture("block", "observer_back_on")
	side, sideOK := GetOfficialTexture("block", "observer_side")
	if !frontOK || !backOK || !backOnOK || !sideOK {
		return
	}
	frontTexture := BlockTexture(front)
	backTexture := BlockTexture(back)
	backOnTexture := BlockTexture(backOn)
	sideTexture := BlockTexture(side)
	worldFaces := [...]inventory.ObserverFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
		for _, powered := range []bool{false, true} {
			state := inventory.ObserverBlockState(facing, powered)
			backFace := &backTexture
			if powered {
				backFace = &backOnTexture
			}
			texture := &BlockFaceTextures{Top: sideTexture, Bottom: sideTexture, Side: sideTexture}
			if facing == inventory.PistonFacingUp {
				texture.Top = frontTexture
				texture.Bottom = *backFace
			} else if facing == inventory.PistonFacingDown {
				texture.Top = *backFace
				texture.Bottom = frontTexture
			}
			for face, worldFacing := range worldFaces {
				if worldFacing == facing {
					texture.SideFaces[face] = &frontTexture
				} else if worldFacing == oppositePistonFacing(facing) {
					texture.SideFaces[face] = backFace
				}
			}
			Textures[state] = texture
			if facing == inventory.PistonFacingNorth && !powered {
				Textures[inventory.ItemObserver] = texture
			}
		}
	}
}

func initRespawnAnchorTextures() {
	for charges := 0; charges <= inventory.RespawnAnchorMaxCharge; charges++ {
		state := inventory.RespawnAnchorBlockState(charges)
		topName := "respawn_anchor_top_off"
		if charges > 0 {
			topName = "respawn_anchor_top"
		}
		top, topOK := GetOfficialTexture("block", topName)
		bottom, bottomOK := GetOfficialTexture("block", "respawn_anchor_bottom")
		side, sideOK := GetOfficialTexture("block", fmt.Sprintf("respawn_anchor_side%d", charges))
		if !topOK || !bottomOK || !sideOK {
			continue
		}
		Textures[state] = &BlockFaceTextures{Top: top, Bottom: bottom, Side: side}
		if charges == 0 {
			Textures[inventory.ItemRespawnAnchor] = Textures[state]
		}
	}
}

func initPistonTextures() {
	worldFaces := [...]inventory.PistonFacing{
		inventory.PistonFacingEast, inventory.PistonFacingWest, inventory.PistonFacingUp,
		inventory.PistonFacingDown, inventory.PistonFacingSouth, inventory.PistonFacingNorth,
	}
	for _, itemID := range []int32{inventory.ItemPiston, inventory.ItemStickyPiston} {
		definition, ok := inventory.ExtendedBlockByID(itemID)
		if !ok {
			continue
		}
		itemTop, itemTopOK := GetOfficialTexture("block", definition.TextureTop)
		bottom, bottomOK := GetOfficialTexture("block", definition.TextureBottom)
		side, sideOK := GetOfficialTexture("block", definition.TextureSide)
		if !itemTopOK || !bottomOK || !sideOK {
			continue
		}
		Textures[itemID] = &BlockFaceTextures{Top: itemTop, Bottom: bottom, Side: side}
		for facing := inventory.PistonFacingDown; facing <= inventory.PistonFacingEast; facing++ {
			state := inventory.PistonBlockState(itemID, facing)
			faceTextures := &BlockFaceTextures{Top: side, Bottom: side, Side: side}
			for face := 0; face < 6; face++ {
				textureName := "piston_side"
				if worldFaces[face] == facing {
					textureName = definition.TextureTop
				} else if worldFaces[face] == oppositePistonFacing(facing) {
					textureName = "piston_bottom"
				}
				texture, found := GetOfficialTexture("block", textureName)
				if !found {
					continue
				}
				switch face {
				case 2:
					faceTextures.Top = texture
				case 3:
					faceTextures.Bottom = texture
				default:
					faceTexture := BlockTexture(texture)
					faceTextures.SideFaces[face] = &faceTexture
				}
			}
			Textures[state] = faceTextures
			Textures[inventory.PistonBlockStateExtended(itemID, facing, true)] = faceTextures

			inner, innerOK := GetOfficialTexture("block", "piston_inner")
			if innerOK {
				headState := inventory.PistonHeadBlockState(facing, itemID == inventory.ItemStickyPiston, false)
				headFaces := &BlockFaceTextures{Top: side, Bottom: side, Side: side}
				for headFace := 0; headFace < 6; headFace++ {
					texture := side
					if worldFaces[headFace] == facing {
						texture = itemTop
					} else if worldFaces[headFace] == oppositePistonFacing(facing) {
						texture = inner
					}
					switch headFace {
					case 2:
						headFaces.Top = texture
					case 3:
						headFaces.Bottom = texture
					default:
						faceTexture := BlockTexture(texture)
						headFaces.SideFaces[headFace] = &faceTexture
					}
				}
				Textures[headState] = headFaces
			}
		}
	}
}

func oppositePistonFacing(facing inventory.PistonFacing) inventory.PistonFacing {
	switch facing {
	case inventory.PistonFacingDown:
		return inventory.PistonFacingUp
	case inventory.PistonFacingUp:
		return inventory.PistonFacingDown
	case inventory.PistonFacingNorth:
		return inventory.PistonFacingSouth
	case inventory.PistonFacingSouth:
		return inventory.PistonFacingNorth
	case inventory.PistonFacingWest:
		return inventory.PistonFacingEast
	default:
		return inventory.PistonFacingWest
	}
}

func blockTextureFace(blockID int32, faceIndex int) (*BlockTexture, bool) {
	if animation, ok := fluidAnimations[blockID]; ok {
		frames := animation.flow
		frameOrder := animation.flowFrameOrder
		frameDuration := animation.flowFrameDuration
		if faceIndex == 2 || faceIndex == 3 {
			frames = animation.still
			frameOrder = animation.stillFrameOrder
			frameDuration = animation.stillFrameDuration
		}
		if len(frames) > 0 && len(frameOrder) > 0 {
			tick := fluidAnimationTick.Load()
			if tick < 0 {
				tick = 0
			}
			if frameDuration < 1 {
				frameDuration = 1
			}
			sequenceIndex := int((tick / frameDuration) % int64(len(frameOrder)))
			frame := frameOrder[sequenceIndex]
			return &frames[frame], true
		}
	}
	tex, ok := Textures[blockID]
	if !ok || tex == nil {
		return nil, false
	}

	switch faceIndex {
	case 2: // +Y (Top)
		return &tex.Top, true
	case 3: // -Y (Bottom)
		return &tex.Bottom, true
	default: // Sides
		if faceIndex >= 0 && faceIndex < len(tex.SideFaces) && tex.SideFaces[faceIndex] != nil {
			return tex.SideFaces[faceIndex], true
		}
		return &tex.Side, true
	}
}

func sampleBlockTextureFace(face *BlockTexture, u, v float32, lightMult float32) uint32 {
	// UV coordinates map directly to 16x16 texels. The edge branches also clamp
	// negative values to texel zero, so the integer coordinates are already in
	// range after conversion; avoid repeating bounds checks in the rasterizer's
	// per-pixel hot path.
	tx, ty := 0, 0
	if u >= 1 {
		tx = 15
	} else if u > 0 {
		tx = int(u * 16.0)
	}
	if v >= 1 {
		ty = 15
	} else if v > 0 {
		ty = int(v * 16.0)
	}

	pixel := face[ty][tx]
	return ApplyLighting(pixel, lightMult)
}

// SampleBlockColor samples pixel color from block texture and applies directional lighting.
func SampleBlockColor(blockID int32, faceIndex int, u, v float32, lightMult float32) uint32 {
	face, ok := blockTextureFace(blockID, faceIndex)
	if !ok {
		// Fallback for unregistered blocks
		return ApplyLighting(0xFF808080, lightMult)
	}
	return sampleBlockTextureFace(face, u, v, lightMult)
}

// ApplyLighting scales color channels by directional light multiplier in 0xAARRGGBB format.
func ApplyLighting(col uint32, mult float32) uint32 {
	a := (col >> 24) & 0xFF
	if a == 0 {
		return 0 // Preserve full transparent cutouts
	}
	if mult >= 1.0 {
		return col
	}
	r := float32((col>>16)&0xFF) * mult
	g := float32((col>>8)&0xFF) * mult
	b := float32(col&0xFF) * mult

	return (a << 24) | (uint32(r) << 16) | (uint32(g) << 8) | uint32(b)
}
