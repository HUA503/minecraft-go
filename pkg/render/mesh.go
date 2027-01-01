package render

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

// Vertex represents a 3D textured, lit vertex in the chunk mesh.
type Vertex struct {
	X, Y, Z      float32
	U, V         float32
	BlockID      int32
	FaceIndex    uint8 // 0: +X, 1: -X, 2: +Y, 3: -Y, 4: +Z, 5: -Z, 6: crossed quad
	LightLevel   uint8
	LightingMult uint16 // normalized [0, 1] fixed point; decoded at render submission
}

const maxLightingMultiplier = uint16(^uint16(0))

func encodeLightingMultiplier(value float32) uint16 {
	if math.IsNaN(float64(value)) || value <= 0 {
		return 0
	}
	if value >= 1 {
		return maxLightingMultiplier
	}
	return uint16(math.Round(float64(value) * float64(maxLightingMultiplier)))
}

// DecodeLightingMultiplier converts the compact mesh value to the float used
// by clipping and rasterization.
func DecodeLightingMultiplier(value uint16) float32 {
	return float32(value) / float32(maxLightingMultiplier)
}

// Mesh holds generated geometry buffers for rendering.
type Mesh struct {
	Vertices         []Vertex
	Indices          []uint32
	OpaqueIndexCount int // first opaque/cutout index range; remaining indices are translucent
	OriginX          int32
	OriginY          int32
	OriginZ          int32
}

// WorldPosition adds the mesh's integer world origin in float64 space, after
// local float32 vertex coordinates have been decoded.
func (m *Mesh) WorldPosition(vertex Vertex) (x, y, z float64) {
	if m == nil {
		return float64(vertex.X), float64(vertex.Y), float64(vertex.Z)
	}
	return float64(m.OriginX) + float64(vertex.X),
		float64(m.OriginY) + float64(vertex.Y),
		float64(m.OriginZ) + float64(vertex.Z)
}

// Face directions for 6 sides of a voxel cube.
var FaceNormals = [6][3]float32{
	{1, 0, 0},  // +X (East)
	{-1, 0, 0}, // -X (West)
	{0, 1, 0},  // +Y (Up)
	{0, -1, 0}, // -Y (Down)
	{0, 0, 1},  // +Z (South)
	{0, 0, -1}, // -Z (North)
}

// Directional lighting multiplier per face (Minecraft classic standard).
var FaceLighting = [6]float32{
	0.6, // +X (East)
	0.6, // -X (West)
	1.0, // +Y (Top sunlight)
	0.5, // -Y (Bottom shadow)
	0.8, // +Z (South)
	0.8, // -Z (North)
}

// Neighbor offsets in block coordinates.
var NeighborOffsets = [6][3]int32{
	{1, 0, 0},
	{-1, 0, 0},
	{0, 1, 0},
	{0, -1, 0},
	{0, 0, 1},
	{0, 0, -1},
}

// IsOpaqueCube returns whether a block is a solid, fully opaque 1x1x1 cube that hides neighbor faces.
func IsOpaqueCube(blockID int32) bool {
	return inventory.IsOpaqueFullBlock(blockID)
}

// IsTranslucentBlock identifies blocks that must be sorted and blended after
// opaque terrain. Cutout textures such as leaves stay in the opaque pass.
func IsTranslucentBlock(blockID int32) bool {
	if inventory.IsWaterBlock(blockID) {
		return true
	}
	if inventory.IsBrittleIce(blockID) {
		return true
	}
	if inventory.IsStainedGlassBlock(blockID) || inventory.IsTintedGlassBlock(blockID) || inventory.IsGlassPaneBlock(blockID) {
		return true
	}
	switch blockID {
	case inventory.ItemGlass, inventory.ItemSlimeBlock, inventory.ItemIce, inventory.ItemNetherPortal, inventory.ItemPowderSnow:
		return true
	default:
		return inventory.IsHoneyBlock(blockID)
	}
}

func isFluidBlock(blockID int32) bool {
	_, _, ok := inventory.FluidStateProperties(blockID)
	return ok
}

func sameFluid(blockA, blockB int32) bool {
	lavaA, _, okA := inventory.FluidStateProperties(blockA)
	lavaB, _, okB := inventory.FluidStateProperties(blockB)
	return okA && okB && lavaA == lavaB
}

func addFluidBlockMesh(mesh *Mesh, x, y, z, blockID int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	fy := float32(y)
	corners := fluidCornerHeights(blockID, x, y, z, getBlock)
	for face, offset := range NeighborOffsets {
		neighbor := getBlock(x+offset[0], y+offset[1], z+offset[2])
		if isOpaque(neighbor) {
			continue
		}
		neighborFluid := sameFluid(blockID, neighbor)
		if neighborFluid && (face == 2 || face == 3 || face == 0 || face == 1 || face == 4 || face == 5) {
			continue
		}
		base := len(mesh.Vertices)
		addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
		switch face {
		case 2:
			for i, corner := range [...]int{0, 1, 2, 3} {
				mesh.Vertices[base+i].Y = fy + corners[corner]
			}
		case 0, 1, 4, 5:
			var topCorners [2]int
			switch face {
			case 0: // East: z=0 to z=1.
				topCorners = [2]int{3, 2}
			case 1: // West: z=1 to z=0.
				topCorners = [2]int{1, 0}
			case 4: // South: x=1 to x=0.
				topCorners = [2]int{2, 1}
			case 5: // North: x=0 to x=1.
				topCorners = [2]int{0, 3}
			}
			mesh.Vertices[base+1].Y = fy + corners[topCorners[0]]
			mesh.Vertices[base+2].Y = fy + corners[topCorners[1]]
		}
	}
}

func fluidCornerHeights(state, x, y, z int32, getBlock func(int32, int32, int32) int32) [4]float32 {
	baseHeight := fluidSurfaceHeight(state, getBlock(x, y+1, z))
	heights := [4]float32{}
	cornerOffsets := [4][2]int32{{0, 0}, {0, 1}, {1, 1}, {1, 0}}
	for corner, offset := range cornerOffsets {
		sum, weightSum := float32(0), float32(0)
		for dx := offset[0] - 1; dx <= offset[0]; dx++ {
			for dz := offset[1] - 1; dz <= offset[1]; dz++ {
				neighbor := getBlock(x+dx, y, z+dz)
				if !sameFluid(state, neighbor) {
					continue
				}
				height := fluidSurfaceHeight(neighbor, getBlock(x+dx, y+1, z+dz))
				weight := float32(1)
				if height >= .8 {
					weight = 10
				}
				sum += height * weight
				weightSum += weight
			}
		}
		if weightSum == 0 {
			heights[corner] = baseHeight
		} else {
			heights[corner] = sum / weightSum
		}
	}
	return heights
}

func fluidSurfaceHeight(state, above int32) float32 {
	_, level, ok := inventory.FluidStateProperties(state)
	if !ok || sameFluid(state, above) || level >= 8 {
		return 1
	}
	return 1 - float32(level+1)/9
}

// IsFoliage returns true if the block is rendered as crossed diagonal quads.
func IsFoliage(blockID int32) bool {
	if inventory.IsCrop(blockID) {
		return true
	}
	if inventory.IsExtendedFoliage(blockID) {
		return true
	}
	switch blockID {
	case inventory.ItemCobweb, 6, 31, 32, 33, 37, 38, 50, 65, 83:
		return true
	default:
		return false
	}
}

func isCutoutCube(blockID int32) bool {
	if inventory.IsStainedGlassBlock(blockID) || inventory.IsTintedGlassBlock(blockID) {
		return true
	}
	if inventory.IsExtendedLeaves(blockID) {
		return true
	}
	return blockID == 18 || blockID == inventory.ItemGlass || blockID == inventory.ItemSlimeBlock || blockID == inventory.ItemIce || blockID == inventory.ItemNetherPortal || inventory.IsHoneyBlock(blockID) || inventory.IsBrittleIce(blockID)
}

// BuildSectionMesh generates face-culled geometry for a 16x16x16 section.
func BuildSectionMesh(getBlock func(x, y, z int32) int32, originX, originY, originZ int32) *Mesh {
	return BuildSectionMeshWithBannerPatterns(getBlock, nil, originX, originY, originZ)
}

// BuildSectionMeshWithBannerPatterns adds block-entity pattern layers to
// colored banners while preserving the ordinary block-only mesh API.
func BuildSectionMeshWithBannerPatterns(getBlock func(x, y, z int32) int32, getBannerPatterns func(x, y, z int32) []inventory.BannerPattern, originX, originY, originZ int32) *Mesh {
	// Read the section once before creating mesh buffers and the per-build lookup
	// maps below. Empty sections are common in caves and at world height, so they
	// should not allocate those structures at all.
	var blocks [16 * 16 * 16]int32
	allAir, uniform := true, true
	var firstBlock int32
	for y := int32(0); y < 16; y++ {
		for z := int32(0); z < 16; z++ {
			for x := int32(0); x < 16; x++ {
				index := int(y*256 + z*16 + x)
				blockID := getBlock(originX+x, originY+y, originZ+z)
				blocks[index] = blockID
				if blockID != 0 {
					allAir = false
				}
				if index == 0 {
					firstBlock = blockID
				} else if blockID != firstBlock {
					uniform = false
				}
			}
		}
	}
	if allAir {
		return &Mesh{}
	}

	vertexCapacity, indexCapacity := 1024, 1536
	if uniform && IsOpaqueCube(firstBlock) {
		// A uniform opaque section only exposes its 6*16*16 outer faces.
		vertexCapacity, indexCapacity = 6*16*16*4, 6*16*16*6
	}
	mesh := &Mesh{
		Vertices: make([]Vertex, 0, vertexCapacity),
		Indices:  make([]uint32, 0, indexCapacity),
	}
	opaqueCache := make(map[int32]bool, 16)
	type collisionLookup struct {
		boxes []inventory.BlockBox
		ok    bool
	}
	collisionCache := make(map[int32]collisionLookup, 16)
	isOpaque := func(blockID int32) bool {
		if opaque, known := opaqueCache[blockID]; known {
			return opaque
		}
		opaque := IsOpaqueCube(blockID)
		opaqueCache[blockID] = opaque
		return opaque
	}
	blockCollisionBoxes := func(blockID int32) ([]inventory.BlockBox, bool) {
		if cached, known := collisionCache[blockID]; known {
			return cached.boxes, cached.ok
		}
		boxes, ok := inventory.BlockCollisionBoxes(blockID)
		collisionCache[blockID] = collisionLookup{boxes: boxes, ok: ok}
		return boxes, ok
	}

	for y := int32(0); y < 16; y++ {
		for z := int32(0); z < 16; z++ {
			for x := int32(0); x < 16; x++ {
				blockID := blocks[int(y*256+z*16+x)]
				if blockID == 0 {
					continue // Air: no mesh
				}
				if isCommonSolidCube(blockID) {
					addOpaqueCubeFaces(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if inventory.IsCopperGolemStatueBlock(blockID) {
					addCopperGolemStatueMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if _, _, ok := inventory.EnderChestStateProperties(blockID); ok {
					addEnderChestMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if inventory.IsCopperChestBlock(blockID) {
					addCopperChestMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if _, isSkull := inventory.SkullDefinitionByItem(blockID); isSkull {
					addSkullHeadMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if _, _, _, isSkull := inventory.SkullStateProperties(blockID); isSkull {
					addSkullHeadMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if isFluidBlock(blockID) {
					addFluidBlockMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if blockID == 65 {
					addLadderQuad(mesh, originX+x, originY+y, originZ+z, getBlock)
					continue
				}
				if _, _, _, ok := inventory.PistonHeadStateProperties(blockID); ok {
					addPistonHeadMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if _, _, _, ok := inventory.PistonStatePropertiesExtended(blockID); ok {
					addPistonBlockMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if inventory.IsScaffolding(blockID) {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, inventory.ScaffoldingModelBoxes(), getBlock, isOpaque)
					continue
				}
				if boxes, isBell := inventory.BellModelBoxes(blockID); isBell {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if _, _, isGrindstone := inventory.GrindstoneStateProperties(blockID); isGrindstone || blockID == inventory.ItemGrindstone {
					addGrindstoneMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if boxes, isAnvil := inventory.AnvilModelBoxes(blockID); isAnvil {
					addAnvilMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if blockID == inventory.ItemCauldron || inventory.IsCauldronBlockState(blockID) {
					addCauldronMesh(mesh, originX+x, originY+y, originZ+z, blockID, inventory.CauldronModelBoxes(), getBlock, isOpaque)
					continue
				}
				if _, _, _, isStair := inventory.StairStateProperties(blockID); isStair {
					addStairBlockMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if mattress, legs, isBed := inventory.BedModelBoxes(blockID); isBed {
					addBedHalfMesh(mesh, originX+x, originY+y, originZ+z, blockID, mattress, getBlock, isOpaque)
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, legs, getBlock, isOpaque)
					continue
				}
				if inventory.IsFenceBlock(blockID) {
					boxes, _ := inventory.FenceCollisionBoxesAt(blockID, originX+x, originY+y, originZ+z, getBlock)
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if inventory.IsWoodFenceGateBlock(blockID) {
					boxes, _ := inventory.FenceGateModelBoxes(blockID)
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if inventory.IsMasonryWallBlock(blockID) {
					boxes, _ := inventory.MasonryWallCollisionBoxesAt(blockID, originX+x, originY+y, originZ+z, getBlock)
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if inventory.IsPaneBlock(blockID) {
					boxes := inventory.PaneBoxesAt(originX+x, originY+y, originZ+z, getBlock)
					addPaneMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if inventory.IsVineBlock(blockID) {
					addVineMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if inventory.IsNetherVine(blockID) {
					addCrossedQuads(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID))
					continue
				}
				if inventory.IsCaveVines(blockID) {
					addCrossedQuads(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID))
					continue
				}
				if inventory.IsChorusBlock(blockID) {
					addCrossedQuads(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID))
					continue
				}
				if inventory.IsSmallDripleaf(blockID) {
					_, facing, upper, _, ok := inventory.SmallDripleafStateProperties(blockID)
					if ok {
						addSmallDripleafMesh(mesh, originX+x, originY+y, originZ+z, facing, upper)
					} else {
						addSmallDripleafMesh(mesh, originX+x, originY+y, originZ+z, 0, false)
					}
					continue
				}
				if inventory.IsBigDripleaf(blockID) {
					if facing, _, stem := inventory.BigDripleafStemStateProperties(blockID); stem {
						addBigDripleafMesh(mesh, originX+x, originY+y, originZ+z, facing, inventory.BigDripleafTiltNone, false)
					} else if facing, tilt, _, head := inventory.BigDripleafHeadStateProperties(blockID); head {
						addBigDripleafMesh(mesh, originX+x, originY+y, originZ+z, facing, tilt, true)
					} else {
						addBigDripleafMesh(mesh, originX+x, originY+y, originZ+z, 0, inventory.BigDripleafTiltNone, true)
					}
					continue
				}
				if inventory.IsWoodSignBlock(blockID) {
					addWoodSignMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if inventory.IsColoredBannerBlock(blockID) {
					worldX, worldY, worldZ := originX+x, originY+y, originZ+z
					var patterns []inventory.BannerPattern
					if getBannerPatterns != nil {
						patterns = getBannerPatterns(worldX, worldY, worldZ)
					}
					addColoredBannerMesh(mesh, worldX, worldY, worldZ, blockID, patterns)
					continue
				}
				if boxes, ok := inventory.WoodShelfModelBoxes(blockID); ok {
					addWoodShelfMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if inventory.IsBambooBlock(blockID) {
					if boxes, ok := inventory.BlockCollisionBoxes(blockID); ok {
						addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					}
					leafTexture := inventory.BambooSmallLeavesTextureID
					if inventory.IsBambooBlock(getBlock(originX+x, originY+y+1, originZ+z)) {
						leafTexture = inventory.BambooLargeLeavesTextureID
					}
					addCrossedQuads(mesh, originX+x, originY+y, originZ+z, leafTexture)
					continue
				}
				if _, isCake := inventory.CakeStateProperties(blockID); isCake {
					addCakeBlockMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if _, isComposter := inventory.ComposterStateProperties(blockID); isComposter || blockID == inventory.ItemComposter {
					addComposterMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
					continue
				}
				if blockID == inventory.ItemFlowerPot || inventory.IsPottedPlantBlock(blockID) {
					addFlowerPotMesh(mesh, originX+x, originY+y, originZ+z, getBlock, isOpaque)
					if plant, ok := inventory.PottedPlantItem(blockID); ok {
						addPottedPlantMesh(mesh, originX+x, originY+y, originZ+z, plant)
					}
					continue
				}
				if blockID == inventory.ItemDecoratedPot {
					boxes, _ := inventory.BlockCollisionBoxes(blockID)
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if itemID, facing, lit, _, _, isCampfire := inventory.CampfireStateProperties(blockID); isCampfire {
					addCampfireMesh(mesh, originX+x, originY+y, originZ+z, itemID, facing, lit, getBlock, isOpaque)
					continue
				}
				if facing, _, isHopper := inventory.HopperStateProperties(blockID); isHopper || blockID == inventory.ItemHopper {
					if !isHopper {
						facing = inventory.HopperFacingDown
					}
					addHopperMesh(mesh, originX+x, originY+y, originZ+z, blockID, facing, getBlock, isOpaque)
					continue
				}
				if inventory.IsPointedDripstone(blockID) {
					addPointedDripstoneMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock)
					continue
				}
				if inventory.IsSulfurSpike(blockID) {
					addPointedDripstoneMesh(mesh, originX+x, originY+y, originZ+z, blockID, getBlock)
					continue
				}
				if inventory.IsIcicle(blockID) {
					addIcicleMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if facing, ok := inventory.IceCrystalStateProperties(blockID); ok {
					addIceCrystalMesh(mesh, originX+x, originY+y, originZ+z, blockID, facing)
					continue
				}
				if boxes, ok := inventory.ComparatorModelBoxes(blockID); ok {
					addComparatorBlockMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if boxes, ok := blockCollisionBoxes(blockID); ok && !isOpaque(blockID) {
					addPartialBlockMesh(mesh, originX+x, originY+y, originZ+z, blockID, boxes, getBlock, isOpaque)
					continue
				}
				if inventory.IsSporeBlossom(blockID) {
					addSporeBlossomMesh(mesh, originX+x, originY+y, originZ+z)
					continue
				}
				if inventory.IsGroundPetalPlant(blockID) {
					addGroundPetalPlantMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if inventory.IsLeafLitter(blockID) {
					addLeafLitterMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if inventory.IsPaleHangingMoss(blockID) {
					addPaleHangingMossMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if inventory.IsHangingRoots(blockID) {
					addHangingRootsMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if inventory.IsCoralPlantBlock(blockID) {
					addCoralPlantMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if blockID == inventory.ItemConduit {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, blockID, inventory.ConduitModelBoxes(), getBlock, isOpaque)
					continue
				}
				if boxes, ok := inventory.RedstoneWireModelBoxes(blockID); ok {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID), boxes, getBlock, isOpaque)
					continue
				}
				if boxes, ok := inventory.RepeaterModelBoxes(blockID); ok {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID), boxes, getBlock, isOpaque)
					continue
				}
				if inventory.IsCoralFanBlock(blockID) {
					addCoralFanMesh(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}
				if boxes, ok := inventory.LeverModelBoxes(blockID); ok {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID), boxes, getBlock, isOpaque)
					continue
				}
				if boxes, ok := inventory.ButtonModelBoxes(blockID); ok {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID), boxes, getBlock, isOpaque)
					continue
				}
				if boxes, ok := inventory.PressurePlateModelBoxes(blockID); ok {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID), boxes, getBlock, isOpaque)
					continue
				}
				if boxes, ok := inventory.BlockCollisionBoxes(blockID); ok && inventory.BlockItemForState(blockID) == inventory.ItemDaylightDetector {
					addBlockBoxesMesh(mesh, originX+x, originY+y, originZ+z, inventory.BlockTextureForState(blockID), boxes, getBlock, isOpaque)
					continue
				}

				// Special crossed diagonal quads for foliage and the torch sprite.
				if IsFoliage(blockID) {
					addCrossedQuads(mesh, originX+x, originY+y, originZ+z, blockID)
					continue
				}

				addBlockFaces(mesh, originX+x, originY+y, originZ+z, blockID, getBlock, isOpaque)
			}
		}
	}

	partitionMeshIndices(mesh)
	return mesh
}

// isCommonSolidCube keeps frequently meshed, fixed-shape terrain blocks out of
// the long stateful-model dispatch below. Each listed item is a full cube with
// no orientation or block-state-dependent geometry; texture selection still
// receives the original item ID and face through addFaceQuad.
func isCommonSolidCube(blockID int32) bool {
	switch blockID {
	case inventory.ItemStone, inventory.ItemGrass, inventory.ItemDirt, inventory.ItemCobblestone,
		inventory.ItemOakPlanks, inventory.ItemOakLog, inventory.ItemIronBlock,
		inventory.ItemObsidian, inventory.ItemHayBale, inventory.ItemSeaLantern:
		return true
	default:
		return false
	}
}

func addOpaqueCubeFaces(mesh *Mesh, x, y, z, blockID int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	for face, offset := range NeighborOffsets {
		neighbor := getBlock(x+offset[0], y+offset[1], z+offset[2])
		if !isOpaque(neighbor) {
			addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
		}
	}
}

func addBlockFaces(mesh *Mesh, x, y, z, blockID int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	for face, offset := range NeighborOffsets {
		neighbor := getBlock(x+offset[0], y+offset[1], z+offset[2])
		if isOpaque(neighbor) {
			continue
		}
		isWaterA := inventory.IsWaterBlock(blockID)
		isWaterB := inventory.IsWaterBlock(neighbor)
		if (isWaterA && isWaterB) || (blockID == neighbor && (isCutoutCube(blockID) || blockID == inventory.ItemPowderSnow)) {
			continue
		}
		addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
	}
}

func addGrindstoneMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	boxes, ok := inventory.GrindstoneModelBoxes(state)
	if !ok || len(boxes) != 5 {
		return
	}
	face, facing, _ := inventory.GrindstoneStateProperties(state)
	if state == inventory.ItemGrindstone {
		face, facing = inventory.GrindstoneFaceFloor, inventory.GrindstoneFacingNorth
	}
	textures := [...]int32{
		inventory.GrindstoneLegTextureID, inventory.GrindstoneLegTextureID,
		inventory.GrindstonePivotTextureID, inventory.GrindstonePivotTextureID,
		inventory.GrindstoneWheelTextureID + int32(face*4+facing),
	}
	for i, box := range boxes {
		for face, offset := range NeighborOffsets {
			neighbor := getBlock(x+offset[0], y+offset[1], z+offset[2])
			if blockBoxTouchesCellBoundary(box, face) && isOpaque(neighbor) {
				continue
			}
			base := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, face, textures[i], getBlock, isOpaque)
			for vertex := base; vertex < len(mesh.Vertices); vertex++ {
				v := &mesh.Vertices[vertex]
				v.X = float32(x) + box.MinX + (v.X-float32(x))*(box.MaxX-box.MinX)
				v.Y = float32(y) + box.MinY + (v.Y-float32(y))*(box.MaxY-box.MinY)
				v.Z = float32(z) + box.MinZ + (v.Z-float32(z))*(box.MaxZ-box.MinZ)
			}
		}
	}
}

// partitionMeshIndices stably places opaque/cutout triangles before
// translucent triangles. RenderFrame can then submit each pass without
// rescanning and reclassifying the entire section twice every frame.
func partitionMeshIndices(mesh *Mesh) {
	if mesh == nil || len(mesh.Indices) < 3 || len(mesh.Indices)%3 != 0 {
		return
	}
	opaqueIndices := 0
	for i := 0; i+2 < len(mesh.Indices); i += 3 {
		vertex := mesh.Indices[i]
		if uint64(vertex) < uint64(len(mesh.Vertices)) && !IsTranslucentBlock(mesh.Vertices[int(vertex)].BlockID) {
			opaqueIndices += 3
		}
	}
	if opaqueIndices == len(mesh.Indices) {
		mesh.OpaqueIndexCount = opaqueIndices
		return
	}
	ordered := make([]uint32, len(mesh.Indices))
	opaqueOffset, translucentOffset := 0, opaqueIndices
	for i := 0; i+2 < len(mesh.Indices); i += 3 {
		indices := mesh.Indices[i : i+3]
		vertex := indices[0]
		if uint64(vertex) < uint64(len(mesh.Vertices)) && !IsTranslucentBlock(mesh.Vertices[int(vertex)].BlockID) {
			copy(ordered[opaqueOffset:opaqueOffset+3], indices)
			opaqueOffset += 3
		} else {
			copy(ordered[translucentOffset:translucentOffset+3], indices)
			translucentOffset += 3
		}
	}
	mesh.Indices = ordered
	mesh.OpaqueIndexCount = opaqueIndices
}

// BuildSectionMeshAtOrigin builds the same section geometry in local coordinates
// and records its integer world origin. Keeping vertex positions within 0..16
// preserves unit precision across Minecraft's full world border; absolute
// float32 coordinates lose adjacent block positions beyond 2^24.
func BuildSectionMeshAtOrigin(getBlock func(x, y, z int32) int32, originX, originY, originZ int32) *Mesh {
	return BuildSectionMeshAtOriginWithBannerPatterns(getBlock, nil, originX, originY, originZ)
}

func BuildSectionMeshAtOriginWithBannerPatterns(getBlock func(x, y, z int32) int32, getBannerPatterns func(x, y, z int32) []inventory.BannerPattern, originX, originY, originZ int32) *Mesh {
	if getBlock == nil {
		return &Mesh{OriginX: originX, OriginY: originY, OriginZ: originZ}
	}
	localGetBlock := func(x, y, z int32) int32 {
		return getBlock(originX+x, originY+y, originZ+z)
	}
	var localGetPatterns func(x, y, z int32) []inventory.BannerPattern
	if getBannerPatterns != nil {
		localGetPatterns = func(x, y, z int32) []inventory.BannerPattern {
			return getBannerPatterns(originX+x, originY+y, originZ+z)
		}
	}
	mesh := BuildSectionMeshWithBannerPatterns(localGetBlock, localGetPatterns, 0, 0, 0)
	mesh.OriginX = originX
	mesh.OriginY = originY
	mesh.OriginZ = originZ
	return mesh
}

// BuildSectionMeshAtOriginWithBiomeAndBannerPatterns adds per-biome grass top
// texture selection to the ordinary section builder. The callback must return
// a detached biome snapshot value; mesh workers do not access mutable worlds.
func BuildSectionMeshAtOriginWithBiomeAndBannerPatterns(getBlock func(x, y, z int32) int32, getBannerPatterns func(x, y, z int32) []inventory.BannerPattern, getBiome func(x, y, z int32) int32, originX, originY, originZ int32) *Mesh {
	mesh := BuildSectionMeshAtOriginWithBannerPatterns(getBlock, getBannerPatterns, originX, originY, originZ)
	if getBiome == nil {
		return mesh
	}
	grassTextureID := renderTextureID(2)
	for i := 0; i+3 < len(mesh.Vertices); {
		first := mesh.Vertices[i]
		if first.BlockID != grassTextureID || first.FaceIndex != 2 {
			i++
			continue
		}
		if mesh.Vertices[i+1].BlockID != grassTextureID || mesh.Vertices[i+2].BlockID != grassTextureID || mesh.Vertices[i+3].BlockID != grassTextureID {
			i++
			continue
		}
		centerX, centerY, centerZ := float64(0), float64(0), float64(0)
		for j := 0; j < 4; j++ {
			centerX += float64(mesh.Vertices[i+j].X) / 4
			centerY += float64(mesh.Vertices[i+j].Y) / 4
			centerZ += float64(mesh.Vertices[i+j].Z) / 4
		}
		biome := getBiome(originX+int32(math.Floor(centerX)), originY+int32(math.Floor(centerY-0.01)), originZ+int32(math.Floor(centerZ)))
		textureID := grassBiomeTextureID(biome)
		if _, ok := Textures[textureID]; !ok {
			textureID = grassBiomeTextureID(0)
		}
		for j := 0; j < 4; j++ {
			mesh.Vertices[i+j].BlockID = textureID
		}
		i += 4
	}
	waterTextureID := renderTextureID(inventory.FluidBlockState(false, 0))
	for i := 0; i+3 < len(mesh.Vertices); {
		first := mesh.Vertices[i]
		if first.BlockID != waterTextureID || first.FaceIndex > 5 {
			i++
			continue
		}
		face := first.FaceIndex
		validQuad := true
		centerX, centerY, centerZ := float64(0), float64(0), float64(0)
		for j := 0; j < 4; j++ {
			vertex := mesh.Vertices[i+j]
			if vertex.BlockID != waterTextureID || vertex.FaceIndex != face {
				validQuad = false
				break
			}
			centerX += float64(vertex.X) / 4
			centerY += float64(vertex.Y) / 4
			centerZ += float64(vertex.Z) / 4
		}
		if !validQuad {
			i++
			continue
		}
		// Side-face centers lie exactly on a block boundary. Move a small
		// amount inward before sampling the cell's 4x4x4 biome volume.
		switch face {
		case 0:
			centerX -= .01
		case 1:
			centerX += .01
		case 4:
			centerZ -= .01
		case 5:
			centerZ += .01
		case 3:
			centerY += .01
		default:
			centerY -= .01
		}
		biome := getBiome(originX+int32(math.Floor(centerX)), originY+int32(math.Floor(centerY)), originZ+int32(math.Floor(centerZ)))
		textureID := waterBiomeTextureID(biome)
		if _, ok := Textures[textureID]; !ok {
			textureID = waterBiomeTextureID(0)
		}
		for j := 0; j < 4; j++ {
			mesh.Vertices[i+j].BlockID = textureID
		}
		i += 4
	}
	for i := 0; i+3 < len(mesh.Vertices); {
		first := mesh.Vertices[i]
		baseLeafTextureID, isTintedLeaf := leafTextureBaseID(first.BlockID)
		if !isTintedLeaf || first.FaceIndex > 5 {
			i++
			continue
		}
		face := first.FaceIndex
		validQuad := true
		centerX, centerY, centerZ := float64(0), float64(0), float64(0)
		for j := 0; j < 4; j++ {
			vertex := mesh.Vertices[i+j]
			if vertex.BlockID != baseLeafTextureID || vertex.FaceIndex != face {
				validQuad = false
				break
			}
			centerX += float64(vertex.X) / 4
			centerY += float64(vertex.Y) / 4
			centerZ += float64(vertex.Z) / 4
		}
		if !validQuad {
			i++
			continue
		}
		biomeX, biomeY, biomeZ := faceBiomeSample(centerX, centerY, centerZ, face)
		biome := getBiome(originX+int32(math.Floor(biomeX)), originY+int32(math.Floor(biomeY)), originZ+int32(math.Floor(biomeZ)))
		textureID := leafBiomeTextureID(baseLeafTextureID, biome)
		if _, ok := Textures[textureID]; !ok {
			textureID = leafBiomeTextureID(baseLeafTextureID, 0)
		}
		for j := 0; j < 4; j++ {
			mesh.Vertices[i+j].BlockID = textureID
		}
		i += 4
	}
	// Cross-plane sprites carry a dedicated face index, so Java-tinted grass
	// plants need a separate pass from the six-faced leaf blocks above.
	for i := 0; i+3 < len(mesh.Vertices); {
		first := mesh.Vertices[i]
		baseTextureID, isTintedCross := crossTextureBaseID(first.BlockID)
		if !isTintedCross || first.FaceIndex != 6 {
			i++
			continue
		}
		validQuad := true
		centerX, centerY, centerZ := float64(0), float64(0), float64(0)
		for j := 0; j < 4; j++ {
			vertex := mesh.Vertices[i+j]
			if vertex.BlockID != baseTextureID || vertex.FaceIndex != 6 {
				validQuad = false
				break
			}
			centerX += float64(vertex.X) / 4
			centerY += float64(vertex.Y) / 4
			centerZ += float64(vertex.Z) / 4
		}
		if !validQuad {
			i++
			continue
		}
		biome := getBiome(originX+int32(math.Floor(centerX)), originY+int32(math.Floor(centerY)), originZ+int32(math.Floor(centerZ)))
		textureID := crossBiomeTextureID(baseTextureID, biome)
		if _, ok := Textures[textureID]; !ok {
			textureID = crossBiomeTextureID(baseTextureID, 0)
		}
		for j := 0; j < 4; j++ {
			mesh.Vertices[i+j].BlockID = textureID
		}
		i += 4
	}
	return mesh
}

// BuildSectionMeshAtOriginWithLocalData builds from callbacks that already use
// section-local coordinates. Snapshot-backed callers avoid a world-origin
// translate on every block and neighbor sample while the resulting mesh keeps
// the supplied world origin for rendering.
func BuildSectionMeshAtOriginWithLocalData(getBlockLocal func(x, y, z int32) int32, getBannerPatternsLocal func(x, y, z int32) []inventory.BannerPattern, getBiomeLocal func(x, y, z int32) int32, originX, originY, originZ int32) *Mesh {
	mesh := BuildSectionMeshAtOriginWithBiomeAndBannerPatterns(getBlockLocal, getBannerPatternsLocal, getBiomeLocal, 0, 0, 0)
	mesh.OriginX = originX
	mesh.OriginY = originY
	mesh.OriginZ = originZ
	return mesh
}

func faceBiomeSample(x, y, z float64, face uint8) (float64, float64, float64) {
	// Shift boundary faces a small distance into the block whose texture is
	// being tinted, so a face on a biome boundary uses its own block's biome.
	switch face {
	case 0:
		x -= .01
	case 1:
		x += .01
	case 4:
		z -= .01
	case 5:
		z += .01
	case 3:
		y += .01
	default:
		y -= .01
	}
	return x, y, z
}

func addComposterMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	boxes := inventory.ComposterModelBoxes()
	addBlockBoxesMesh(mesh, x, y, z, state, boxes, getBlock, isOpaque)
	level, ok := inventory.ComposterStateProperties(state)
	if !ok || level == 0 {
		return
	}
	// Compost is visible through the open center and rises with each layer.
	base := len(mesh.Vertices)
	addFaceQuad(mesh, x, y, z, 2, state, getBlock, isOpaque)
	height := float32(2.0/16 + float64(level)*0.75/8)
	for index := base; index < len(mesh.Vertices); index++ {
		vertex := &mesh.Vertices[index]
		localX := vertex.X - float32(x)
		localZ := vertex.Z - float32(z)
		vertex.X = float32(x) + .125 + localX*.75
		vertex.Z = float32(z) + .125 + localZ*.75
		vertex.Y = float32(y) + height
		vertex.U, vertex.V = localX*.75, localZ*.75
	}
}

func addFlowerPotMesh(mesh *Mesh, x, y, z int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	type faceSpec struct {
		face int
		uv   [4]float32
	}
	type element struct {
		box   inventory.BlockBox
		faces []faceSpec
		tex   int32
	}
	potFaces := func(uvByFace map[int][4]float32) []faceSpec {
		faces := make([]faceSpec, 0, len(uvByFace))
		for face := 0; face < 6; face++ {
			if uv, ok := uvByFace[face]; ok {
				faces = append(faces, faceSpec{face: face, uv: uv})
			}
		}
		return faces
	}
	boxes := inventory.FlowerPotModelBoxes()
	elements := []element{
		{box: boxes[0], faces: potFaces(map[int][4]float32{
			0: {5, 10, 11, 16}, 1: {5, 10, 11, 16}, 2: {5, 5, 6, 11}, 3: {5, 5, 6, 11}, 4: {5, 10, 6, 16}, 5: {10, 10, 11, 16},
		}), tex: inventory.ItemFlowerPot},
		{box: boxes[1], faces: potFaces(map[int][4]float32{
			0: {5, 10, 11, 16}, 1: {5, 10, 11, 16}, 2: {10, 5, 11, 6}, 3: {10, 5, 11, 6}, 4: {10, 10, 11, 16}, 5: {5, 10, 6, 16},
		}), tex: inventory.ItemFlowerPot},
		{box: boxes[2], faces: potFaces(map[int][4]float32{
			2: {6, 5, 10, 6}, 3: {6, 10, 10, 11}, 4: {6, 10, 10, 16}, 5: {6, 10, 10, 16},
		}), tex: inventory.ItemFlowerPot},
		{box: boxes[3], faces: potFaces(map[int][4]float32{
			2: {6, 10, 10, 11}, 3: {6, 5, 10, 6}, 4: {6, 10, 10, 16}, 5: {6, 10, 10, 16},
		}), tex: inventory.ItemFlowerPot},
		{box: boxes[4], faces: []faceSpec{{face: 2, uv: [4]float32{6, 6, 10, 10}}, {face: 3, uv: [4]float32{6, 12, 10, 16}}}, tex: inventory.ItemDirt},
	}
	for _, part := range elements {
		for _, face := range part.faces {
			if face.face == 3 && part.box.MinY == 0 && isOpaque(getBlock(x, y-1, z)) {
				continue
			}
			base := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, face.face, part.tex, getBlock, isOpaque)
			for index := base; index < len(mesh.Vertices); index++ {
				vertex := &mesh.Vertices[index]
				vertex.X = float32(x) + part.box.MinX + (vertex.X-float32(x))*(part.box.MaxX-part.box.MinX)
				vertex.Y = float32(y) + part.box.MinY + (vertex.Y-float32(y))*(part.box.MaxY-part.box.MinY)
				vertex.Z = float32(z) + part.box.MinZ + (vertex.Z-float32(z))*(part.box.MaxZ-part.box.MinZ)
				vertex.U = (face.uv[0] + vertex.U*(face.uv[2]-face.uv[0])) / 16
				vertex.V = (face.uv[1] + vertex.V*(face.uv[3]-face.uv[1])) / 16
			}
		}
	}
}

func addPottedPlantMesh(mesh *Mesh, x, y, z, plant int32) {
	start := len(mesh.Vertices)
	addCrossedQuads(mesh, x, y, z, plant)
	for i := start; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		localX, localY, localZ := vertex.X-float32(x), vertex.Y-float32(y), vertex.Z-float32(z)
		vertex.X = float32(x) + .25 + localX*.5
		vertex.Z = float32(z) + .25 + localZ*.5
		vertex.Y = float32(y) + 6.0/16 + localY*9.0/16
	}
}

func addHopperMesh(mesh *Mesh, x, y, z, state int32, facing int, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	addBlockBoxesMesh(mesh, x, y, z, state, inventory.HopperModelBoxes(facing), getBlock, isOpaque)
}

func addCampfireMesh(mesh *Mesh, x, y, z int32, itemID int32, facing int, lit bool, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	// Four short logs arranged as a crossed cooking grate; rotation follows facing.
	boxes := []inventory.BlockBox{{MinX: .125, MinY: 0, MinZ: .375, MaxX: .875, MaxY: .25, MaxZ: .625}, {MinX: .375, MinY: 0, MinZ: .125, MaxX: .625, MaxY: .25, MaxZ: .875}, {MinX: .25, MinY: .25, MinZ: .25, MaxX: .75, MaxY: .4375, MaxZ: .75}}
	logTexture := inventory.CampfireUnlitTextureID
	if itemID == inventory.ItemSoulCampfire {
		logTexture = inventory.SoulCampfireUnlitTextureID
	}
	if lit {
		if itemID == inventory.ItemSoulCampfire {
			logTexture = inventory.ItemSoulCampfire
		} else {
			logTexture = inventory.ItemCampfire
		}
	}
	addBlockBoxesMesh(mesh, x, y, z, logTexture, boxes, getBlock, isOpaque)
	if lit {
		texture := inventory.CampfireFireTextureID
		if itemID == inventory.ItemSoulCampfire {
			texture = inventory.SoulCampfireFireTextureID
		}
		addCrossedQuads(mesh, x, y, z, texture)
	}
	_ = facing // The grate is rotationally symmetric in this low-poly representation.
}

func addIceCrystalMesh(mesh *Mesh, x, y, z, state int32, facing inventory.AmethystBudFacing) {
	rotate := func(point [3]float32) [3]float32 {
		x, y, z := point[0]-.5, point[1]-.5, point[2]-.5
		rotateX := facing >= inventory.AmethystBudNorth
		if facing == inventory.AmethystBudDown {
			y, z = -y, -z
		} else if rotateX {
			y, z = -z, y
		}
		if rotateX {
			switch facing {
			case inventory.AmethystBudEast:
				x, z = z, -x
			case inventory.AmethystBudSouth:
				x, z = -x, -z
			case inventory.AmethystBudWest:
				x, z = -z, x
			}
		}
		return [3]float32{x + .5, y + .5, z + .5}
	}
	planes := [2][4][3]float32{
		{{0, 0, 0}, {0, 1, 0}, {1, 1, 1}, {1, 0, 1}},
		{{1, 0, 0}, {1, 1, 0}, {0, 1, 1}, {0, 0, 1}},
	}
	uvs := [4][2]float32{{0, 1}, {0, 0}, {1, 0}, {1, 1}}
	textureID := inventory.BlockTextureForState(state)
	for _, plane := range planes {
		base := uint32(len(mesh.Vertices))
		for index, point := range plane {
			point = rotate(point)
			mesh.Vertices = append(mesh.Vertices, Vertex{
				X: float32(x) + point[0], Y: float32(y) + point[1], Z: float32(z) + point[2],
				U: uvs[index][0], V: uvs[index][1], BlockID: textureID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(1),
			})
		}
		mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
	}
}

func addPointedDripstoneMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32) {
	down, thickness, _, ok := inventory.PointedDripstoneStateProperties(state)
	if !ok {
		down, thickness, _, ok = inventory.SulfurSpikeStateProperties(state)
	}
	if !ok {
		return
	}
	// Java's block models taper between square cross-sections. Keep the two
	// widths explicit so each segment joins its neighbors without the stepped
	// cube silhouette used by the generic partial-block path.
	profiles := [...]struct{ bottom, top float32 }{
		{6.0 / 16, 1.0 / 16},  // tip
		{3.0 / 16, 3.0 / 16},  // two tips meet at a narrow waist
		{8.0 / 16, 6.0 / 16},  // frustum
		{6.0 / 16, 6.0 / 16},  // middle
		{10.0 / 16, 8.0 / 16}, // base
	}
	profile := profiles[thickness]
	lowY, highY := float32(0), float32(1)
	if thickness == inventory.DripstoneTipMerge {
		lowY, highY = 3.0/16, 13.0/16
	}
	if down {
		lowY, highY = 1-highY, 1-lowY
		profile.bottom, profile.top = profile.top, profile.bottom
	}
	center := float32(0.5)
	ring := func(width float32, height float32) [4][3]float32 {
		half := width / 2
		return [4][3]float32{{center - half, height, center - half}, {center + half, height, center - half}, {center + half, height, center + half}, {center - half, height, center + half}}
	}
	bottom, top := ring(profile.bottom, lowY), ring(profile.top, highY)
	faces := [...][4][3]float32{
		{bottom[1], top[1], top[2], bottom[2]},
		{bottom[3], top[3], top[0], bottom[0]},
		{bottom[0], top[0], top[1], bottom[1]},
		{bottom[2], top[2], top[3], bottom[3]},
	}
	for face := 0; face < 4; face++ {
		appendPointedDripstoneFace(mesh, x, y, z, state, face, faces[face])
	}
	segmentProperties := inventory.PointedDripstoneStateProperties
	if inventory.IsSulfurSpike(state) {
		segmentProperties = inventory.SulfurSpikeStateProperties
	}
	belowDown, _, _, belowOK := segmentProperties(getBlock(x, y-1, z))
	aboveDown, _, _, aboveOK := segmentProperties(getBlock(x, y+1, z))
	if !belowOK || belowDown != down {
		appendPointedDripstoneFace(mesh, x, y, z, state, 3, bottom)
	}
	if !aboveOK || aboveDown != down {
		appendPointedDripstoneFace(mesh, x, y, z, state, 2, [4][3]float32{top[0], top[3], top[2], top[1]})
	}
}

func addIcicleMesh(mesh *Mesh, x, y, z, state int32) {
	down, _, _, ok := inventory.IcicleStateProperties(state)
	if !ok {
		return
	}
	// Java's icicle block template rotates two 20.364-pixel cutout planes
	// around the vertical axis, leaving diagonal spans just inside the cell.
	const low = float32(0.05)
	const high = float32(0.95)
	uv := [4][2]float32{{0, 1}, {0, 0}, {1, 0}, {1, 1}}
	if down {
		for i := range uv {
			uv[i][1] = 1 - uv[i][1]
		}
	}
	planes := [...][4][3]float32{
		{{low, 0, low}, {low, 1, low}, {high, 1, high}, {high, 0, high}},
		{{high, 0, low}, {high, 1, low}, {low, 1, high}, {low, 0, high}},
	}
	for _, plane := range planes {
		base := uint32(len(mesh.Vertices))
		for i, point := range plane {
			mesh.Vertices = append(mesh.Vertices, Vertex{
				X: float32(x) + point[0], Y: float32(y) + point[1], Z: float32(z) + point[2],
				U: uv[i][0], V: uv[i][1], BlockID: state, FaceIndex: 6, LightingMult: encodeLightingMultiplier(1),
			})
		}
		mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
	}
}

func appendPointedDripstoneFace(mesh *Mesh, x, y, z, state int32, face int, points [4][3]float32) {
	uv := [4][2]float32{{0, 1}, {0, 0}, {1, 0}, {1, 1}}
	base := uint32(len(mesh.Vertices))
	for i, point := range points {
		mesh.Vertices = append(mesh.Vertices, Vertex{
			X: float32(x) + point[0], Y: float32(y) + point[1], Z: float32(z) + point[2],
			U: uv[i][0], V: uv[i][1],
			BlockID: inventory.BlockTextureForState(state), FaceIndex: uint8(face), LightingMult: encodeLightingMultiplier(FaceLighting[face]),
		})
	}
	mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
}

func addVineMesh(mesh *Mesh, x, y, z int32, blockID int32) {
	faces, ok := inventory.VineStateProperties(blockID)
	if !ok {
		return
	}
	fx, fy, fz := float32(x), float32(y), float32(z)
	const inset = float32(1.0 / 1024)
	addPlane := func(points [4][3]float32, face int) {
		base := uint32(len(mesh.Vertices))
		for i, point := range points {
			u, v := float32(0), float32(0)
			switch i {
			case 1:
				v = 1
			case 2:
				u, v = 1, 1
			case 3:
				u = 1
			}
			mesh.Vertices = append(mesh.Vertices, Vertex{
				X: point[0], Y: point[1], Z: point[2], U: u, V: v,
				BlockID: inventory.BlockTextureForState(blockID), FaceIndex: uint8(face), LightingMult: encodeLightingMultiplier(FaceLighting[face]),
			})
		}
		mesh.Indices = append(mesh.Indices,
			base, base+1, base+2, base, base+2, base+3,
			base+2, base+1, base, base+3, base+2, base,
		)
	}
	if faces&inventory.VineFaceNorth != 0 {
		zPlane := fz + inset
		addPlane([4][3]float32{{fx, fy, zPlane}, {fx, fy + 1, zPlane}, {fx + 1, fy + 1, zPlane}, {fx + 1, fy, zPlane}}, 4)
	}
	if faces&inventory.VineFaceSouth != 0 {
		zPlane := fz + 1 - inset
		addPlane([4][3]float32{{fx + 1, fy, zPlane}, {fx + 1, fy + 1, zPlane}, {fx, fy + 1, zPlane}, {fx, fy, zPlane}}, 5)
	}
	if faces&inventory.VineFaceWest != 0 {
		xPlane := fx + inset
		addPlane([4][3]float32{{xPlane, fy, fz + 1}, {xPlane, fy + 1, fz + 1}, {xPlane, fy + 1, fz}, {xPlane, fy, fz}}, 1)
	}
	if faces&inventory.VineFaceEast != 0 {
		xPlane := fx + 1 - inset
		addPlane([4][3]float32{{xPlane, fy, fz}, {xPlane, fy + 1, fz}, {xPlane, fy + 1, fz + 1}, {xPlane, fy, fz + 1}}, 0)
	}
	if faces&inventory.VineFaceUp != 0 {
		yPlane := fy + 1 - inset
		addPlane([4][3]float32{{fx, yPlane, fz}, {fx, yPlane, fz + 1}, {fx + 1, yPlane, fz + 1}, {fx + 1, yPlane, fz}}, 2)
	}
}

func addSporeBlossomMesh(mesh *Mesh, x, y, z int32) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	// The flower head faces down: use two thin horizontal petal planes rather
	// than the vertical crossed planes used by ground plants.
	addHorizontalSporePetal(mesh, fx+0.12, fy+0.24, fz+0.27, fx+0.88, fz+0.73)
	addHorizontalSporePetal(mesh, fx+0.27, fy+0.27, fz+0.12, fx+0.73, fz+0.88)
	stemBase := len(mesh.Vertices)
	addCrossedQuads(mesh, x, y, z, inventory.SporeBlossomStemTextureID)
	for i := stemBase; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		vertex.X = fx + 0.5 + (vertex.X-(fx+0.5))*0.18
		vertex.Z = fz + 0.5 + (vertex.Z-(fz+0.5))*0.18
		vertex.Y = fy + 0.55 + (vertex.Y-fy)*0.45
	}
}

func addHorizontalSporePetal(mesh *Mesh, x0, y, z0, x1, z1 float32) {
	base := uint32(len(mesh.Vertices))
	mesh.Vertices = append(mesh.Vertices,
		Vertex{X: x0, Y: y, Z: z0, U: 0, V: 0, BlockID: inventory.ItemSporeBlossom, FaceIndex: 3, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: x0, Y: y, Z: z1, U: 0, V: 1, BlockID: inventory.ItemSporeBlossom, FaceIndex: 3, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: x1, Y: y, Z: z1, U: 1, V: 1, BlockID: inventory.ItemSporeBlossom, FaceIndex: 3, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: x1, Y: y, Z: z0, U: 1, V: 0, BlockID: inventory.ItemSporeBlossom, FaceIndex: 3, LightingMult: encodeLightingMultiplier(0.95)},
	)
	mesh.Indices = append(mesh.Indices,
		base, base+1, base+2, base, base+2, base+3,
		base+2, base+1, base, base+3, base+2, base,
	)
}

func addGroundPetalPlantMesh(mesh *Mesh, x, y, z int32, blockID int32) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	base := uint32(len(mesh.Vertices))
	petalY := fy + 0.075
	mesh.Vertices = append(mesh.Vertices,
		Vertex{X: fx + 0.05, Y: petalY, Z: fz + 0.05, U: 0, V: 0, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 0.05, Y: petalY, Z: fz + 0.95, U: 0, V: 1, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 0.95, Y: petalY, Z: fz + 0.95, U: 1, V: 1, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 0.95, Y: petalY, Z: fz + 0.05, U: 1, V: 0, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
	)
	mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
	stemID := inventory.GroundPetalStemTextureID(blockID)
	stemBase := len(mesh.Vertices)
	addCrossedQuads(mesh, x, y, z, stemID)
	for i := stemBase; i < len(mesh.Vertices); i++ {
		mesh.Vertices[i].Y = fy + (mesh.Vertices[i].Y-fy)*0.14
	}
}

func addLeafLitterMesh(mesh *Mesh, x, y, z int32, blockID int32) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	base := uint32(len(mesh.Vertices))
	height := fy + 0.0625
	mesh.Vertices = append(mesh.Vertices,
		Vertex{X: fx, Y: height, Z: fz, U: 0, V: 0, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx, Y: height, Z: fz + 1, U: 0, V: 1, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 1, Y: height, Z: fz + 1, U: 1, V: 1, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 1, Y: height, Z: fz, U: 1, V: 0, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
	)
	mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
}

func addPaleHangingMossMesh(mesh *Mesh, x, y, z int32, blockID int32) {
	base := len(mesh.Vertices)
	addCrossedQuads(mesh, x, y, z, blockID)
	fx, fy, fz := float32(x), float32(y), float32(z)
	for i := base; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		vertex.X = fx + 0.5 + (vertex.X-(fx+0.5))*0.62
		vertex.Z = fz + 0.5 + (vertex.Z-(fz+0.5))*0.62
		vertex.Y = fy + 0.15 + (vertex.Y-fy)*0.85
	}
}

func addHangingRootsMesh(mesh *Mesh, x, y, z int32, blockID int32) {
	base := len(mesh.Vertices)
	addCrossedQuads(mesh, x, y, z, blockID)
	fx, fy, fz := float32(x), float32(y), float32(z)
	for i := base; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		vertex.X = fx + 0.5 + (vertex.X-(fx+0.5))*0.58
		vertex.Z = fz + 0.5 + (vertex.Z-(fz+0.5))*0.58
		vertex.Y = fy + 0.18 + (vertex.Y-fy)*0.82
	}
}

func addCoralPlantMesh(mesh *Mesh, x, y, z int32, blockID int32) {
	base := len(mesh.Vertices)
	addCrossedQuads(mesh, x, y, z, blockID)
	fx, fy, fz := float32(x), float32(y), float32(z)
	for i := base; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		vertex.X = fx + 0.5 + (vertex.X-(fx+0.5))*0.7
		vertex.Z = fz + 0.5 + (vertex.Z-(fz+0.5))*0.7
		vertex.Y = fy + (vertex.Y-fy)*0.78
	}
}

func addCoralFanMesh(mesh *Mesh, x, y, z int32, blockID int32) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	base := uint32(len(mesh.Vertices))
	height := fy + 0.1
	mesh.Vertices = append(mesh.Vertices,
		Vertex{X: fx + 0.03, Y: height, Z: fz + 0.03, U: 0, V: 0, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 0.03, Y: height, Z: fz + 0.97, U: 0, V: 1, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 0.97, Y: height, Z: fz + 0.97, U: 1, V: 1, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
		Vertex{X: fx + 0.97, Y: height, Z: fz + 0.03, U: 1, V: 0, BlockID: blockID, FaceIndex: 2, LightingMult: encodeLightingMultiplier(0.95)},
	)
	mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
}

func addPaneMesh(mesh *Mesh, x, y, z, blockID int32, boxes []inventory.BlockBox, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	for boxIndex, box := range boxes {
		for face, offset := range NeighborOffsets {
			if glassPaneBoxesShareFace(boxIndex, face, boxes) {
				continue
			}
			neighbor := getBlock(x+offset[0], y+offset[1], z+offset[2])
			touchesBoundary := blockBoxTouchesCellBoundary(box, face)
			if touchesBoundary && (isOpaque(neighbor) || inventory.IsPaneBlock(neighbor)) {
				continue
			}
			base := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
			for i := base; i < len(mesh.Vertices); i++ {
				vertex := &mesh.Vertices[i]
				vertex.X = float32(x) + box.MinX + (vertex.X-float32(x))*(box.MaxX-box.MinX)
				vertex.Y = float32(y) + box.MinY + (vertex.Y-float32(y))*(box.MaxY-box.MinY)
				vertex.Z = float32(z) + box.MinZ + (vertex.Z-float32(z))*(box.MaxZ-box.MinZ)
				vertex.BlockID = renderTextureID(blockID)
			}
		}
	}
}

func glassPaneBoxesShareFace(boxIndex, face int, boxes []inventory.BlockBox) bool {
	box := boxes[boxIndex]
	for otherIndex, other := range boxes {
		if otherIndex == boxIndex {
			continue
		}
		switch face {
		case 0:
			if box.MaxX == other.MinX && box.MinY < other.MaxY && box.MaxY > other.MinY && box.MinZ < other.MaxZ && box.MaxZ > other.MinZ {
				return true
			}
		case 1:
			if box.MinX == other.MaxX && box.MinY < other.MaxY && box.MaxY > other.MinY && box.MinZ < other.MaxZ && box.MaxZ > other.MinZ {
				return true
			}
		case 2:
			if box.MaxY == other.MinY && box.MinX < other.MaxX && box.MaxX > other.MinX && box.MinZ < other.MaxZ && box.MaxZ > other.MinZ {
				return true
			}
		case 3:
			if box.MinY == other.MaxY && box.MinX < other.MaxX && box.MaxX > other.MinX && box.MinZ < other.MaxZ && box.MaxZ > other.MinZ {
				return true
			}
		case 4:
			if box.MaxZ == other.MinZ && box.MinX < other.MaxX && box.MaxX > other.MinX && box.MinY < other.MaxY && box.MaxY > other.MinY {
				return true
			}
		case 5:
			if box.MinZ == other.MaxZ && box.MinX < other.MaxX && box.MaxX > other.MinX && box.MinY < other.MaxY && box.MaxY > other.MinY {
				return true
			}
		}
	}
	return false
}

func addBlockBoxesMesh(mesh *Mesh, x, y, z, blockID int32, boxes []inventory.BlockBox, getBlock func(x, y, z int32) int32, isOpaque func(int32) bool) {
	for _, box := range boxes {
		for face, offset := range NeighborOffsets {
			neighbor := getBlock(x+offset[0], y+offset[1], z+offset[2])
			touchesBoundary := blockBoxTouchesCellBoundary(box, face)
			if touchesBoundary && isOpaque(neighbor) {
				continue
			}
			if touchesBoundary && inventory.IsFenceBlock(neighbor) && (face == 0 || face == 1 || face == 4 || face == 5) {
				continue
			}
			base := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
			for i := base; i < len(mesh.Vertices); i++ {
				vertex := &mesh.Vertices[i]
				vertex.X = float32(x) + box.MinX + (vertex.X-float32(x))*(box.MaxX-box.MinX)
				vertex.Y = float32(y) + box.MinY + (vertex.Y-float32(y))*(box.MaxY-box.MinY)
				vertex.Z = float32(z) + box.MinZ + (vertex.Z-float32(z))*(box.MaxZ-box.MinZ)
				vertex.BlockID = inventory.BlockTextureForState(blockID)
			}
		}
	}
}

// addSkullHeadMesh builds the small vanilla skull/head cube from its floor or
// wall attachment state. Floor rotations turn the UV-facing head with its
// 16-step rotation; wall variants use their directional support shape.
func addSkullHeadMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	_, wall, orientation, ok := inventory.SkullStateProperties(state)
	if !ok {
		_, ok = inventory.SkullDefinitionByItem(state)
		if !ok {
			return
		}
		state = inventory.SkullBlockState(state, false, 0)
		wall, orientation = false, 0
	}
	boxes, ok := inventory.BlockCollisionBoxes(state)
	if !ok {
		return
	}
	start := len(mesh.Vertices)
	addBlockBoxesMesh(mesh, x, y, z, state, boxes, getBlock, isOpaque)
	if !wall && orientation == 0 {
		return
	}
	angle := float64(orientation) * (2 * math.Pi / 16)
	if wall {
		angle = [...]float64{math.Pi, -math.Pi / 2, 0, math.Pi / 2}[orientation]
	}
	sinYaw, cosYaw := math.Sin(angle), math.Cos(angle)
	for i := start; i < len(mesh.Vertices); i++ {
		vertex := &mesh.Vertices[i]
		if !wall {
			dx, dz := float64(vertex.X-float32(x)-.5), float64(vertex.Z-float32(z)-.5)
			vertex.X = float32(x) + .5 + float32(dx*cosYaw-dz*sinYaw)
			vertex.Z = float32(z) + .5 + float32(dx*sinYaw+dz*cosYaw)
		}
		// Preserve the authored face UV after rotating the model around Y.
		face := int(vertex.FaceIndex)
		if face == 0 || face == 1 || face == 4 || face == 5 {
			var nx, nz float64
			switch face {
			case 0:
				nx = 1
			case 1:
				nx = -1
			case 4:
				nz = 1
			case 5:
				nz = -1
			}
			rx, rz := nx*cosYaw-nz*sinYaw, nx*sinYaw+nz*cosYaw
			switch {
			case math.Abs(rx) >= math.Abs(rz) && rx > 0:
				vertex.FaceIndex = 0
			case math.Abs(rx) >= math.Abs(rz):
				vertex.FaceIndex = 1
			case rz > 0:
				vertex.FaceIndex = 4
			default:
				vertex.FaceIndex = 5
			}
		}
	}
}

func addWoodShelfMesh(mesh *Mesh, x, y, z, state int32, boxes []inventory.BlockBox, getBlock func(x, y, z int32) int32, isOpaque func(int32) bool) {
	texture := inventory.BlockTextureForState(state)
	addBlockBoxesMesh(mesh, x, y, z, texture, boxes, getBlock, isOpaque)
	itemID, facing, powered, ok := inventory.WoodShelfStateProperties(state)
	if !ok {
		return
	}
	// The vanilla shelf's display panel is a separate, cropped face over its
	// rear board. Its UV rectangle changes with redstone power and side-chain
	// position while the wood texture itself remains the same.
	uv := [4]float32{0, 2, 8, 6} // unpowered
	if powered {
		switch woodShelfSideChain(x, y, z, itemID, facing, getBlock) {
		case 1: // unconnected
			uv = [4]float32{8, 12, 16, 16}
		case 2: // left
			uv = [4]float32{0, 8, 8, 12}
		case 3: // center
			uv = [4]float32{0, 12, 8, 16}
		case 4: // right
			uv = [4]float32{8, 8, 16, 12}
		}
	}
	addWoodShelfPanel(mesh, x, y, z, texture, facing, uv)
}

// woodShelfSideChain returns unconnected, left, center, or right according
// to adjacent powered shelves of the same wood type and facing.
func woodShelfSideChain(x, y, z, itemID int32, facing int, getBlock func(x, y, z int32) int32) int {
	var left worldOffset
	switch facing {
	case inventory.WoodShelfFacingNorth:
		left = worldOffset{x: 1}
	case inventory.WoodShelfFacingSouth:
		left = worldOffset{x: -1}
	case inventory.WoodShelfFacingEast:
		left = worldOffset{z: 1}
	case inventory.WoodShelfFacingWest:
		left = worldOffset{z: -1}
	default:
		return 1
	}
	right := worldOffset{x: -left.x, z: -left.z}
	connected := func(offset worldOffset) bool {
		neighbor := getBlock(x+offset.x, y, z+offset.z)
		neighborItem, neighborFacing, neighborPowered, ok := inventory.WoodShelfStateProperties(neighbor)
		return ok && neighborPowered && neighborItem == itemID && neighborFacing == facing
	}
	hasLeft, hasRight := connected(left), connected(right)
	switch {
	case hasLeft && hasRight:
		return 3
	case hasLeft:
		return 4 // this shelf is the right end of the chain
	case hasRight:
		return 2 // this shelf is the left end of the chain
	default:
		return 1
	}
}

type worldOffset struct{ x, z int32 }

func addWoodShelfPanel(mesh *Mesh, x, y, z, texture int32, facing int, uv [4]float32) {
	// Model coordinates in vanilla: a 16 by 8 pixel panel at z=13/16.
	// The tiny outward offset avoids z-fighting with the rear board surface.
	type panelCorner struct {
		x, y, z float32
		u, v    float32
	}
	leftU, topV := uv[0]/16, uv[1]/16
	rightU, bottomV := uv[2]/16, uv[3]/16
	corners := [...]panelCorner{
		{x: 0, y: 4.0 / 16, z: 13.0/16 - 1.0/1024, u: leftU, v: bottomV},
		{x: 0, y: 12.0 / 16, z: 13.0/16 - 1.0/1024, u: leftU, v: topV},
		{x: 1, y: 12.0 / 16, z: 13.0/16 - 1.0/1024, u: rightU, v: topV},
		{x: 1, y: 4.0 / 16, z: 13.0/16 - 1.0/1024, u: rightU, v: bottomV},
	}
	for index := range corners {
		for turn := 0; turn < facing; turn++ {
			corners[index].x, corners[index].z = 1-corners[index].z, corners[index].x
		}
	}
	face := [...]int{5, 0, 4, 1}[facing]
	base := uint32(len(mesh.Vertices))
	for _, corner := range corners {
		mesh.Vertices = append(mesh.Vertices, Vertex{
			X: float32(x) + corner.x, Y: float32(y) + corner.y, Z: float32(z) + corner.z,
			U: corner.u, V: corner.v,
			BlockID: texture, FaceIndex: uint8(face), LightingMult: encodeLightingMultiplier(FaceLighting[face]),
		})
	}
	mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
}

func addCakeBlockMesh(mesh *Mesh, x, y, z, state int32, getBlock func(int32, int32, int32) int32, isOpaque func(int32) bool) {
	bites, ok := inventory.CakeStateProperties(state)
	if !ok {
		return
	}
	box, _ := inventory.CakeModelBox(bites)
	width, height, depth := box.MaxX-box.MinX, box.MaxY-box.MinY, box.MaxZ-box.MinZ
	for face := 0; face < 6; face++ {
		// The cake's inset sides and top remain visible beside neighboring full
		// cubes. Its bottom alone touches the cell boundary and can be hidden by
		// an opaque support block.
		if face == 3 && isOpaque(getBlock(x, y-1, z)) {
			continue
		}
		base := len(mesh.Vertices)
		addFaceQuad(mesh, x, y, z, face, state, getBlock, isOpaque)
		for index := base; index < len(mesh.Vertices); index++ {
			vertex := &mesh.Vertices[index]
			localX := vertex.X - float32(x)
			localY := vertex.Y - float32(y)
			localZ := vertex.Z - float32(z)
			localX = box.MinX + localX*width
			localY = box.MinY + localY*height
			localZ = box.MinZ + localZ*depth
			vertex.X, vertex.Y, vertex.Z = float32(x)+localX, float32(y)+localY, float32(z)+localZ
			switch face {
			case 0: // +X, side U runs north to south.
				vertex.U, vertex.V = (localZ-box.MinZ)/depth, (box.MaxY-localY)/height
			case 1: // -X, cut face uses cake_inner after the first bite.
				vertex.U, vertex.V = (box.MaxZ-localZ)/depth, (box.MaxY-localY)/height
			case 2: // Top.
				vertex.U, vertex.V = (localX-box.MinX)/width, (localZ-box.MinZ)/depth
			case 3: // Bottom.
				vertex.U, vertex.V = (localX-box.MinX)/width, (box.MaxZ-localZ)/depth
			case 4: // +Z.
				vertex.U, vertex.V = (box.MaxX-localX)/width, (box.MaxY-localY)/height
			case 5: // -Z.
				vertex.U, vertex.V = (localX-box.MinX)/width, (box.MaxY-localY)/height
			}
			vertex.BlockID = inventory.BlockTextureForState(state)
		}
	}
}

func addComparatorBlockMesh(mesh *Mesh, x, y, z, state int32, boxes []inventory.BlockBox, getBlock func(x, y, z int32) int32, isOpaque func(int32) bool) {
	base := len(mesh.Vertices)
	addBlockBoxesMesh(mesh, x, y, z, inventory.BlockTextureForState(state), boxes, getBlock, isOpaque)

	facing, _, _, _, ok := inventory.ComparatorStateProperties(state)
	if !ok && state == inventory.ItemComparator {
		facing, ok = 0, true
	}
	if !ok || facing == 0 {
		return
	}
	for index := base; index < len(mesh.Vertices); index++ {
		vertex := &mesh.Vertices[index]
		if vertex.FaceIndex != 2 {
			continue
		}
		// Map the rotated top back to the original texture coordinates.
		// Side faces keep their vertical texture direction.
		u, v := vertex.U, vertex.V
		for turn := 0; turn < facing; turn++ {
			u, v = v, 1-u
		}
		vertex.U, vertex.V = u, v
	}
}

func blockBoxTouchesCellBoundary(box inventory.BlockBox, face int) bool {
	switch face {
	case 0:
		return box.MaxX == 1
	case 1:
		return box.MinX == 0
	case 2:
		return box.MaxY == 1
	case 3:
		return box.MinY == 0
	case 4:
		return box.MaxZ == 1
	case 5:
		return box.MinZ == 0
	default:
		return false
	}
}

func addStairBlockMesh(mesh *Mesh, x, y, z, blockID int32, getBlock func(x, y, z int32) int32, isOpaque func(int32) bool) {
	shape := inventory.StairShapeAt(blockID, x, y, z, getBlock)
	for cy := 0; cy < 2; cy++ {
		for cz := 0; cz < 2; cz++ {
			for cx := 0; cx < 2; cx++ {
				if !inventory.StairVoxelOccupiedWithShape(blockID, cx, cy, cz, shape) {
					continue
				}
				for face, offset := range [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
					nx, ny, nz := cx+offset[0], cy+offset[1], cz+offset[2]
					if nx >= 0 && nx < 2 && ny >= 0 && ny < 2 && nz >= 0 && nz < 2 {
						if inventory.StairVoxelOccupiedWithShape(blockID, nx, ny, nz, shape) {
							continue
						}
					} else {
						neighbor := getBlock(x+int32(offset[0]), y+int32(offset[1]), z+int32(offset[2]))
						if isOpaque(neighbor) {
							continue
						}
					}

					base := len(mesh.Vertices)
					addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
					for i := base; i < len(mesh.Vertices); i++ {
						vertex := &mesh.Vertices[i]
						vertex.X = float32(x) + float32(cx)*.5 + (vertex.X-float32(x))*.5
						vertex.Y = float32(y) + float32(cy)*.5 + (vertex.Y-float32(y))*.5
						vertex.Z = float32(z) + float32(cz)*.5 + (vertex.Z-float32(z))*.5
						lx, ly, lz := vertex.X-float32(x), vertex.Y-float32(y), vertex.Z-float32(z)
						switch face {
						case 0, 1:
							vertex.U, vertex.V = lz, 1-ly
						case 2, 3:
							vertex.U, vertex.V = lx, lz
						case 4:
							vertex.U, vertex.V = 1-lx, 1-ly
						case 5:
							vertex.U, vertex.V = lx, 1-ly
						}
						vertex.BlockID = inventory.BlockTextureForState(blockID)
					}
				}
			}
		}
	}
}

func addPartialBlockMesh(mesh *Mesh, x, y, z int32, blockID int32, boxes []inventory.BlockBox, getBlock func(x, y, z int32) int32, isOpaque func(int32) bool) {
	addPartialBlockMeshFiltered(mesh, x, y, z, blockID, boxes, getBlock, nil, isOpaque)
}

func addBedHalfMesh(mesh *Mesh, x, y, z, blockID int32, mattress inventory.BlockBox, getBlock func(x, y, z int32) int32, isOpaque func(int32) bool) {
	dx, dz, otherState, ok := inventory.BedOtherHalf(blockID)
	var seamFace = -1
	if ok {
		for face, offset := range NeighborOffsets {
			if offset[0] == dx && offset[2] == dz {
				seamFace = face
				break
			}
		}
	}
	addPartialBlockMeshFiltered(mesh, x, y, z, blockID, []inventory.BlockBox{mattress}, getBlock, func(face int, neighborID int32) bool {
		return ok && face == seamFace && neighborID == otherState
	}, isOpaque)
}

func addPartialBlockMeshFiltered(mesh *Mesh, x, y, z int32, blockID int32, boxes []inventory.BlockBox, getBlock func(x, y, z int32) int32, hideFace func(face int, neighborID int32) bool, isOpaque func(int32) bool) {
	for _, box := range boxes {
		for face, offset := range NeighborOffsets {
			neighborID := getBlock(x+offset[0], y+offset[1], z+offset[2])
			if hideFace != nil && hideFace(face, neighborID) {
				continue
			}
			touchesBoundary := blockBoxTouchesCellBoundary(box, face)
			if touchesBoundary && isOpaque(neighborID) {
				continue
			}
			if touchesBoundary && neighborID == blockID {
				continue
			}

			baseVertex := len(mesh.Vertices)
			addFaceQuad(mesh, x, y, z, face, blockID, getBlock, isOpaque)
			fy := float32(y)
			for i := baseVertex; i < len(mesh.Vertices); i++ {
				vertex := &mesh.Vertices[i]
				vertex.X = float32(x) + box.MinX + (vertex.X-float32(x))*(box.MaxX-box.MinX)
				vertex.Y = fy + box.MinY + (vertex.Y-fy)*(box.MaxY-box.MinY)
				vertex.Z = float32(z) + box.MinZ + (vertex.Z-float32(z))*(box.MaxZ-box.MinZ)
				vertex.BlockID = inventory.BlockTextureForState(blockID)
			}
		}
	}
}

// calcAO returns an authentic Minecraft ambient occlusion factor (0.5 to 1.0) for a corner vertex based on adjacent blocks.
func calcAO(s1, s2, c bool) float32 {
	if s1 && s2 {
		return 0.5
	}
	count := 0
	if s1 {
		count++
	}
	if s2 {
		count++
	}
	if c {
		count++
	}
	switch count {
	case 1:
		return 0.8
	case 2:
		return 0.65
	case 3:
		return 0.5
	default:
		return 1.0
	}
}

func addFaceQuad(mesh *Mesh, x, y, z int32, face int, blockID int32, getBlock func(x, y, z int32) int32, isOpaque func(int32) bool) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	baseIdx := uint32(len(mesh.Vertices))

	isSolid := func(bx, by, bz int32) bool {
		return isOpaque(getBlock(bx, by, bz))
	}

	var corners [4][3]float32
	var ao [4]float32

	switch face {
	case 0: // +X (East)
		corners = [4][3]float32{
			{fx + 1, fy, fz},
			{fx + 1, fy + 1, fz},
			{fx + 1, fy + 1, fz + 1},
			{fx + 1, fy, fz + 1},
		}
		ao[0] = calcAO(isSolid(x+1, y-1, z), isSolid(x+1, y, z-1), isSolid(x+1, y-1, z-1))
		ao[1] = calcAO(isSolid(x+1, y+1, z), isSolid(x+1, y, z-1), isSolid(x+1, y+1, z-1))
		ao[2] = calcAO(isSolid(x+1, y+1, z), isSolid(x+1, y, z+1), isSolid(x+1, y+1, z+1))
		ao[3] = calcAO(isSolid(x+1, y-1, z), isSolid(x+1, y, z+1), isSolid(x+1, y-1, z+1))

	case 1: // -X (West)
		corners = [4][3]float32{
			{fx, fy, fz + 1},
			{fx, fy + 1, fz + 1},
			{fx, fy + 1, fz},
			{fx, fy, fz},
		}
		ao[0] = calcAO(isSolid(x-1, y-1, z), isSolid(x-1, y, z+1), isSolid(x-1, y-1, z+1))
		ao[1] = calcAO(isSolid(x-1, y+1, z), isSolid(x-1, y, z+1), isSolid(x-1, y+1, z+1))
		ao[2] = calcAO(isSolid(x-1, y+1, z), isSolid(x-1, y, z-1), isSolid(x-1, y+1, z-1))
		ao[3] = calcAO(isSolid(x-1, y-1, z), isSolid(x-1, y, z-1), isSolid(x-1, y-1, z-1))

	case 2: // +Y (Top)
		corners = [4][3]float32{
			{fx, fy + 1, fz},
			{fx, fy + 1, fz + 1},
			{fx + 1, fy + 1, fz + 1},
			{fx + 1, fy + 1, fz},
		}
		ao[0] = calcAO(isSolid(x-1, y+1, z), isSolid(x, y+1, z-1), isSolid(x-1, y+1, z-1))
		ao[1] = calcAO(isSolid(x-1, y+1, z), isSolid(x, y+1, z+1), isSolid(x-1, y+1, z+1))
		ao[2] = calcAO(isSolid(x+1, y+1, z), isSolid(x, y+1, z+1), isSolid(x+1, y+1, z+1))
		ao[3] = calcAO(isSolid(x+1, y+1, z), isSolid(x, y+1, z-1), isSolid(x+1, y+1, z-1))

	case 3: // -Y (Bottom)
		corners = [4][3]float32{
			{fx, fy, fz + 1},
			{fx, fy, fz},
			{fx + 1, fy, fz},
			{fx + 1, fy, fz + 1},
		}
		ao[0] = calcAO(isSolid(x-1, y-1, z), isSolid(x, y-1, z+1), isSolid(x-1, y-1, z+1))
		ao[1] = calcAO(isSolid(x-1, y-1, z), isSolid(x, y-1, z-1), isSolid(x-1, y-1, z-1))
		ao[2] = calcAO(isSolid(x+1, y-1, z), isSolid(x, y-1, z-1), isSolid(x+1, y-1, z-1))
		ao[3] = calcAO(isSolid(x+1, y-1, z), isSolid(x, y-1, z+1), isSolid(x+1, y-1, z+1))

	case 4: // +Z (South)
		corners = [4][3]float32{
			{fx + 1, fy, fz + 1},
			{fx + 1, fy + 1, fz + 1},
			{fx, fy + 1, fz + 1},
			{fx, fy, fz + 1},
		}
		ao[0] = calcAO(isSolid(x+1, y, z+1), isSolid(x, y-1, z+1), isSolid(x+1, y-1, z+1))
		ao[1] = calcAO(isSolid(x+1, y, z+1), isSolid(x, y+1, z+1), isSolid(x+1, y+1, z+1))
		ao[2] = calcAO(isSolid(x-1, y, z+1), isSolid(x, y+1, z+1), isSolid(x-1, y+1, z+1))
		ao[3] = calcAO(isSolid(x-1, y, z+1), isSolid(x, y-1, z+1), isSolid(x-1, y-1, z+1))

	case 5: // -Z (North)
		corners = [4][3]float32{
			{fx, fy, fz},
			{fx, fy + 1, fz},
			{fx + 1, fy + 1, fz},
			{fx + 1, fy, fz},
		}
		ao[0] = calcAO(isSolid(x-1, y, z-1), isSolid(x, y-1, z-1), isSolid(x-1, y-1, z-1))
		ao[1] = calcAO(isSolid(x-1, y, z-1), isSolid(x, y+1, z-1), isSolid(x-1, y+1, z-1))
		ao[2] = calcAO(isSolid(x+1, y, z-1), isSolid(x, y+1, z-1), isSolid(x+1, y+1, z-1))
		ao[3] = calcAO(isSolid(x+1, y, z-1), isSolid(x, y-1, z-1), isSolid(x+1, y-1, z-1))
	}

	var uvs [4][2]float32
	if face == 2 { // Top (+Y)
		uvs = [4][2]float32{
			{0, 0},
			{0, 1},
			{1, 1},
			{1, 0},
		}
	} else if face == 3 { // Bottom (-Y)
		uvs = [4][2]float32{
			{0, 1},
			{0, 0},
			{1, 0},
			{1, 1},
		}
	} else { // Sides (0, 1, 4, 5): Corners 0 & 3 are bottom (V=1), corners 1 & 2 are top (V=0)
		uvs = [4][2]float32{
			{0, 1},
			{0, 0},
			{1, 0},
			{1, 1},
		}
	}

	for i := 0; i < 4; i++ {
		mesh.Vertices = append(mesh.Vertices, Vertex{
			X:            corners[i][0],
			Y:            corners[i][1],
			Z:            corners[i][2],
			U:            uvs[i][0],
			V:            uvs[i][1],
			BlockID:      renderTextureID(blockID),
			FaceIndex:    uint8(face),
			LightingMult: encodeLightingMultiplier(FaceLighting[face] * ao[i]),
		})
	}

	// Minecraft Java Edition classic diagonal flip to prevent anisotropic shading creases:
	if ao[0]+ao[2] < ao[1]+ao[3] {
		mesh.Indices = append(mesh.Indices,
			baseIdx+1, baseIdx+2, baseIdx+3,
			baseIdx+1, baseIdx+3, baseIdx,
		)
	} else {
		// Two triangles: (0, 1, 2) and (0, 2, 3)
		mesh.Indices = append(mesh.Indices,
			baseIdx, baseIdx+1, baseIdx+2,
			baseIdx, baseIdx+2, baseIdx+3,
		)
	}
}

// addCrossedQuads generates two diagonal double-sided quads for foliage (tall grass, flowers, torches).
func addCrossedQuads(mesh *Mesh, x, y, z int32, blockID int32) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	baseIdx := uint32(len(mesh.Vertices))

	lightMult := float32(1.0)
	if !inventory.IsTorch(blockID) {
		lightMult = 0.95
	}

	var x0, z0, x1, z1, yTop float32
	if inventory.IsTorch(blockID) {
		// Torches are slightly narrower/tighter footprint in block center
		x0, z0 = fx+0.15, fz+0.15
		x1, z1 = fx+0.85, fz+0.85
		yTop = fy + 0.85
	} else {
		x0, z0 = fx, fz
		x1, z1 = fx+1, fz+1
		yTop = fy + 1
		if _, age, ok := inventory.CropStateProperties(blockID); ok {
			yTop = fy + float32(age+1)/8
		}
	}

	// Diagonal 1: (x0, fy, z0) [bottom, V=1] -> (x0, yTop, z0) [top, V=0] -> (x1, yTop, z1) [top, V=0] -> (x1, fy, z1) [bottom, V=1]
	mesh.Vertices = append(mesh.Vertices,
		Vertex{X: x0, Y: fy, Z: z0, U: 0, V: 1, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
		Vertex{X: x0, Y: yTop, Z: z0, U: 0, V: 0, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
		Vertex{X: x1, Y: yTop, Z: z1, U: 1, V: 0, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
		Vertex{X: x1, Y: fy, Z: z1, U: 1, V: 1, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
	)

	// Diagonal 2: (x0, fy, z1) [bottom, V=1] -> (x0, yTop, z1) [top, V=0] -> (x1, yTop, z0) [top, V=0] -> (x1, fy, z0) [bottom, V=1]
	mesh.Vertices = append(mesh.Vertices,
		Vertex{X: x0, Y: fy, Z: z1, U: 0, V: 1, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
		Vertex{X: x0, Y: yTop, Z: z1, U: 0, V: 0, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
		Vertex{X: x1, Y: yTop, Z: z0, U: 1, V: 0, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
		Vertex{X: x1, Y: fy, Z: z0, U: 1, V: 1, BlockID: blockID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(lightMult)},
	)

	// Add double-sided indices (front and back) for both diagonals
	// Diagonal 1: front (0, 1, 2) and (0, 2, 3), back (2, 1, 0) and (3, 2, 0)
	mesh.Indices = append(mesh.Indices,
		baseIdx+0, baseIdx+1, baseIdx+2,
		baseIdx+0, baseIdx+2, baseIdx+3,
		baseIdx+2, baseIdx+1, baseIdx+0,
		baseIdx+3, baseIdx+2, baseIdx+0,
	)

	// Diagonal 2: front (4, 5, 6) and (4, 6, 7), back (6, 5, 4) and (7, 6, 4)
	mesh.Indices = append(mesh.Indices,
		baseIdx+4, baseIdx+5, baseIdx+6,
		baseIdx+4, baseIdx+6, baseIdx+7,
		baseIdx+6, baseIdx+5, baseIdx+4,
		baseIdx+7, baseIdx+6, baseIdx+4,
	)
}

func addSmallDripleafMesh(mesh *Mesh, x, y, z int32, facing int, upper bool) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	stemHeight := float32(1)
	if upper {
		stemHeight = 0.42
	}
	const stemHalf = float32(0.055)
	stem := [...][4][3]float32{
		{{0.5 - stemHalf, 0, 0.5 - stemHalf}, {0.5 - stemHalf, stemHeight, 0.5 - stemHalf}, {0.5 + stemHalf, stemHeight, 0.5 + stemHalf}, {0.5 + stemHalf, 0, 0.5 + stemHalf}},
		{{0.5 + stemHalf, 0, 0.5 - stemHalf}, {0.5 + stemHalf, stemHeight, 0.5 - stemHalf}, {0.5 - stemHalf, stemHeight, 0.5 + stemHalf}, {0.5 - stemHalf, 0, 0.5 + stemHalf}},
	}
	if facing%2 == 1 {
		for planeIndex := range stem {
			for pointIndex := range stem[planeIndex] {
				stem[planeIndex][pointIndex][0] = 1 - stem[planeIndex][pointIndex][0]
			}
		}
	}
	for planeIndex, plane := range stem {
		texture := inventory.SmallDripleafSideTextureID
		if !upper && planeIndex == 0 {
			texture = inventory.SmallDripleafStemTopTextureID
		}
		appendDripleafQuad(mesh, fx, fy, fz, plane, texture)
	}
	if !upper {
		return
	}
	// The leaf is a narrow pitched plane. The official top sprite is retained;
	// rotation follows the block facing while keeping the thin stem visible.
	left := [3]float32{-0.48, 0, 0}
	right := [3]float32{0.48, 0, 0}
	forward := [3]float32{0, 0, -0.46}
	switch facing {
	case 1:
		left, right, forward = [3]float32{0, 0, -0.48}, [3]float32{0, 0, 0.48}, [3]float32{0.46, 0, 0}
	case 2:
		forward = [3]float32{0, 0, 0.46}
	case 3:
		left, right, forward = [3]float32{0, 0, 0.48}, [3]float32{0, 0, -0.48}, [3]float32{-0.46, 0, 0}
	}
	center := [3]float32{0.5, 0.86, 0.5}
	leaf := [4][3]float32{
		{center[0] + left[0] - forward[0], center[1] - 0.13, center[2] + left[2] - forward[2]},
		{center[0] + left[0] + forward[0], center[1] + 0.03, center[2] + left[2] + forward[2]},
		{center[0] + right[0] + forward[0], center[1] + 0.03, center[2] + right[2] + forward[2]},
		{center[0] + right[0] - forward[0], center[1] - 0.13, center[2] + right[2] - forward[2]},
	}
	appendDripleafQuad(mesh, fx, fy, fz, leaf, inventory.SmallDripleafTopTextureID)
}

func appendDripleafQuad(mesh *Mesh, x, y, z float32, points [4][3]float32, textureID int32) {
	base := uint32(len(mesh.Vertices))
	uv := [4][2]float32{{0, 1}, {0, 0}, {1, 0}, {1, 1}}
	for index, point := range points {
		mesh.Vertices = append(mesh.Vertices, Vertex{
			X: x + point[0], Y: y + point[1], Z: z + point[2],
			U: uv[index][0], V: uv[index][1], BlockID: textureID, FaceIndex: 6, LightingMult: encodeLightingMultiplier(0.95),
		})
	}
	mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3, base+2, base+1, base, base+3, base+2, base)
}

func addBigDripleafMesh(mesh *Mesh, x, y, z int32, facing, tilt int, head bool) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	if !head {
		const half = float32(0.07)
		stem := [...][4][3]float32{
			{{0.5 - half, 0, 0.5 - half}, {0.5 - half, 1, 0.5 - half}, {0.5 + half, 1, 0.5 + half}, {0.5 + half, 0, 0.5 + half}},
			{{0.5 + half, 0, 0.5 - half}, {0.5 + half, 1, 0.5 - half}, {0.5 - half, 1, 0.5 + half}, {0.5 - half, 0, 0.5 + half}},
		}
		for _, plane := range stem {
			appendDripleafQuad(mesh, fx, fy, fz, plane, inventory.BigDripleafStemTextureID)
		}
		return
	}
	const stemHalf = float32(0.08)
	appendDripleafQuad(mesh, fx, fy, fz, [4][3]float32{
		{0.5 - stemHalf, 0, 0.5}, {0.5 - stemHalf, 0.58, 0.5}, {0.5 + stemHalf, 0.58, 0.5}, {0.5 + stemHalf, 0, 0.5},
	}, inventory.BigDripleafStemTextureID)
	forward := [3]float32{0, 0, -0.48}
	switch facing {
	case 1:
		forward = [3]float32{0.48, 0, 0}
	case 2:
		forward = [3]float32{0, 0, 0.48}
	case 3:
		forward = [3]float32{-0.48, 0, 0}
	}
	tipDrop := [...]float32{0, 0.0625, 0.5625, 0.875}[tilt]
	left := [3]float32{-forward[2], 0, forward[0]}
	center := [3]float32{0.5, 0.91, 0.5}
	point := func(side, depth float32) [3]float32 {
		return [3]float32{
			center[0] + left[0]*side + forward[0]*depth,
			center[1] - ((depth+0.48)/0.96)*tipDrop,
			center[2] + left[2]*side + forward[2]*depth,
		}
	}
	leaf := [4][3]float32{point(-0.48, -0.48), point(-0.48, 0.48), point(0.48, 0.48), point(0.48, -0.48)}
	appendDripleafQuad(mesh, fx, fy, fz, leaf, inventory.BigDripleafTopTextureID)
}

func addLadderQuad(mesh *Mesh, x, y, z int32, getBlock func(x, y, z int32) int32) {
	fx, fy, fz := float32(x), float32(y), float32(z)
	const inset = float32(0.02)
	var vertices [4][3]float32
	switch {
	case IsOpaqueCube(getBlock(x+1, y, z)):
		planeX := fx + 1 - inset
		vertices = [4][3]float32{{planeX, fy, fz}, {planeX, fy + 1, fz}, {planeX, fy + 1, fz + 1}, {planeX, fy, fz + 1}}
	case IsOpaqueCube(getBlock(x-1, y, z)):
		planeX := fx + inset
		vertices = [4][3]float32{{planeX, fy, fz + 1}, {planeX, fy + 1, fz + 1}, {planeX, fy + 1, fz}, {planeX, fy, fz}}
	case IsOpaqueCube(getBlock(x, y, z+1)):
		planeZ := fz + 1 - inset
		vertices = [4][3]float32{{fx + 1, fy, planeZ}, {fx + 1, fy + 1, planeZ}, {fx, fy + 1, planeZ}, {fx, fy, planeZ}}
	case IsOpaqueCube(getBlock(x, y, z-1)):
		planeZ := fz + inset
		vertices = [4][3]float32{{fx, fy, planeZ}, {fx, fy + 1, planeZ}, {fx + 1, fy + 1, planeZ}, {fx + 1, fy, planeZ}}
	default:
		// Keep unsupported/floating ladder blocks visible with a stable default orientation.
		planeZ := fz + inset
		vertices = [4][3]float32{{fx, fy, planeZ}, {fx, fy + 1, planeZ}, {fx + 1, fy + 1, planeZ}, {fx + 1, fy, planeZ}}
	}

	base := uint32(len(mesh.Vertices))
	uv := [4][2]float32{{0, 1}, {0, 0}, {1, 0}, {1, 1}}
	for i, vertex := range vertices {
		mesh.Vertices = append(mesh.Vertices, Vertex{
			X: vertex[0], Y: vertex[1], Z: vertex[2], U: uv[i][0], V: uv[i][1],
			BlockID: 65, FaceIndex: 6, LightingMult: encodeLightingMultiplier(0.9),
		})
	}
	mesh.Indices = append(mesh.Indices,
		base, base+1, base+2,
		base, base+2, base+3,
		base+2, base+1, base,
		base+3, base+2, base,
	)
}

func addWoodSignMesh(mesh *Mesh, x, y, z int32, state int32) {
	if itemID, facing, waterlogged, ok := inventory.WallHangingSignStateProperties(state); ok {
		normal := signFacingNormal(facing)
		textureState := inventory.WallHangingSignBlockState(itemID, facing, waterlogged)
		addSignBoard(mesh, x, y, z, textureState, normal, .2, .7)
		addWallHangingSignBracket(mesh, x, y, z, inventory.HangingSignPlanksBlock(itemID), normal)
		return
	}
	if itemID, rotation, attached, waterlogged, ok := inventory.HangingSignStateProperties(state); ok {
		angle := float64(rotation) * (2 * math.Pi / 16)
		normal := [3]float32{float32(math.Sin(angle)), 0, float32(math.Cos(angle))}
		textureState := inventory.HangingSignBlockState(itemID, rotation, attached, waterlogged)
		addSignBoard(mesh, x, y, z, textureState, normal, .15, .65)
		addHangingSignChains(mesh, x, y, z, inventory.ItemIronChain, normal, attached)
		return
	}
	itemID, rotation, facing, wall, waterlogged, ok := inventory.SignStateProperties(state)
	if !ok {
		return
	}
	angle := float64(rotation) * (2 * math.Pi / 16)
	normal := [3]float32{float32(math.Sin(angle)), 0, float32(math.Cos(angle))}
	if wall {
		switch facing {
		case inventory.SignFacingNorth:
			normal = [3]float32{0, 0, -1}
		case inventory.SignFacingSouth:
			normal = [3]float32{0, 0, 1}
		case inventory.SignFacingWest:
			normal = [3]float32{-1, 0, 0}
		case inventory.SignFacingEast:
			normal = [3]float32{1, 0, 0}
		}
	}
	textureState := inventory.SignBlockState(itemID, rotation, facing, wall, waterlogged)
	addSignBoard(mesh, x, y, z, textureState, normal, .25, .75)
	if !wall {
		addSignPost(mesh, x, y, z, textureState)
	}
}

func addColoredBannerMesh(mesh *Mesh, x, y, z int32, state int32, patterns []inventory.BannerPattern) {
	itemID, rotation, facing, wall, ok := inventory.ColoredBannerStateProperties(state)
	if !ok {
		return
	}
	normal := signFacingNormal(facing)
	if !wall {
		angle := float64(rotation) * (2 * math.Pi / 16)
		normal = [3]float32{float32(math.Sin(angle)), 0, float32(math.Cos(angle))}
		addBannerPole(mesh, x, y, z, inventory.ColoredBannerTextureID(itemID))
	}
	addSignBoard(mesh, x, y, z, inventory.ColoredBannerTextureID(itemID), normal, .18, .88)
	addBannerPatternMesh(mesh, x, y, z, normal, patterns)
}

func addBannerPatternMesh(mesh *Mesh, x, y, z int32, normal [3]float32, patterns []inventory.BannerPattern) {
	if len(patterns) == 0 {
		return
	}
	const (
		width  = float32(14.0 / 16)
		minY   = float32(.18)
		maxY   = float32(.88)
		offset = float32(1.0 / 48)
	)
	right := [3]float32{normal[2], 0, -normal[0]}
	cx, cz := float32(x)+.5, float32(z)+.5
	for row := 0; row < 10; row++ {
		for col := 0; col < 8; col++ {
			color := ""
			for _, pattern := range patterns {
				if bannerPatternPixel(pattern.Pattern, (float64(col)+.5)/8, (float64(row)+.5)/10) {
					color = pattern.Color
				}
			}
			textureID, ok := bannerPatternTextureID(color)
			if !ok {
				continue
			}
			left := -width/2 + width*float32(col)/8
			rightEdge := -width/2 + width*float32(col+1)/8
			bottom := float32(y) + minY + (maxY-minY)*float32(row)/10
			top := float32(y) + minY + (maxY-minY)*float32(row+1)/10
			makeQuad := func(normalOffset float32, reverse bool) [4][3]float32 {
				offsetX, offsetZ := normal[0]*normalOffset, normal[2]*normalOffset
				points := [4][3]float32{
					{cx + right[0]*left + offsetX, bottom, cz + right[2]*left + offsetZ},
					{cx + right[0]*left + offsetX, top, cz + right[2]*left + offsetZ},
					{cx + right[0]*rightEdge + offsetX, top, cz + right[2]*rightEdge + offsetZ},
					{cx + right[0]*rightEdge + offsetX, bottom, cz + right[2]*rightEdge + offsetZ},
				}
				if reverse {
					points = [4][3]float32{points[3], points[2], points[1], points[0]}
				}
				return points
			}
			addSignQuad(mesh, textureID, signFaceIndex(normal), makeQuad(offset, false))
			addSignQuad(mesh, textureID, oppositeSignFace(signFaceIndex(normal)), makeQuad(-offset, true))
		}
	}
}

func addBannerPole(mesh *Mesh, x, y, z int32, texture int32) {
	const half = float32(1.0 / 32)
	minX, maxX := float32(x)+.5-half, float32(x)+.5+half
	minZ, maxZ := float32(z)+.5-half, float32(z)+.5+half
	minY, maxY := float32(y)+.05, float32(y)+.82
	faces := [][4][3]float32{
		{{maxX, minY, minZ}, {maxX, maxY, minZ}, {maxX, maxY, maxZ}, {maxX, minY, maxZ}},
		{{minX, minY, maxZ}, {minX, maxY, maxZ}, {minX, maxY, minZ}, {minX, minY, minZ}},
		{{minX, maxY, minZ}, {minX, maxY, maxZ}, {maxX, maxY, maxZ}, {maxX, maxY, minZ}},
		{{minX, minY, maxZ}, {minX, minY, minZ}, {maxX, minY, minZ}, {maxX, minY, maxZ}},
		{{maxX, minY, maxZ}, {maxX, maxY, maxZ}, {minX, maxY, maxZ}, {minX, minY, maxZ}},
		{{minX, minY, minZ}, {minX, maxY, minZ}, {maxX, maxY, minZ}, {maxX, minY, minZ}},
	}
	for face, quad := range faces {
		addSignQuad(mesh, texture, face, quad)
	}
}

func signFacingNormal(facing inventory.SignFacing) [3]float32 {
	switch facing {
	case inventory.SignFacingNorth:
		return [3]float32{0, 0, -1}
	case inventory.SignFacingSouth:
		return [3]float32{0, 0, 1}
	case inventory.SignFacingWest:
		return [3]float32{-1, 0, 0}
	default:
		return [3]float32{1, 0, 0}
	}
}

func addWallHangingSignBracket(mesh *Mesh, x, y, z int32, blockID int32, normal [3]float32) {
	right := [3]float32{normal[2], 0, -normal[0]}
	cx, cz := float32(x)+.5, float32(z)+.5
	for _, offset := range []float32{-.25, .25} {
		start := [3]float32{cx + right[0]*offset - normal[0]*.45, float32(y) + .68, cz + right[2]*offset - normal[2]*.45}
		end := [3]float32{cx + right[0]*offset - normal[0]*.02, float32(y) + .68, cz + right[2]*offset - normal[2]*.02}
		addSignBeam(mesh, blockID, start, end, right, 1.0/32, 1.0/32)
	}
}

func addSignBeam(mesh *Mesh, blockID int32, start, end, right [3]float32, halfWidth, halfHeight float32) {
	section := func(center [3]float32) [4][3]float32 {
		return [4][3]float32{
			{center[0] - right[0]*halfWidth, center[1] - halfHeight, center[2] - right[2]*halfWidth},
			{center[0] - right[0]*halfWidth, center[1] + halfHeight, center[2] - right[2]*halfWidth},
			{center[0] + right[0]*halfWidth, center[1] + halfHeight, center[2] + right[2]*halfWidth},
			{center[0] + right[0]*halfWidth, center[1] - halfHeight, center[2] + right[2]*halfWidth},
		}
	}
	a, b := section(start), section(end)
	direction := [3]float32{end[0] - start[0], 0, end[2] - start[2]}
	faces := []struct {
		index  int
		points [4][3]float32
	}{
		{signFaceIndex(direction), b},
		{oppositeSignFace(signFaceIndex(direction)), [4][3]float32{a[3], a[2], a[1], a[0]}},
		{signFaceIndex(right), [4][3]float32{a[2], a[1], b[1], b[2]}},
		{oppositeSignFace(signFaceIndex(right)), [4][3]float32{a[0], a[3], b[3], b[0]}},
		{2, [4][3]float32{a[1], a[2], b[2], b[1]}},
		{3, [4][3]float32{a[3], a[0], b[0], b[3]}},
	}
	for _, face := range faces {
		addSignQuad(mesh, blockID, face.index, face.points)
	}
}

func addHangingSignChains(mesh *Mesh, x, y, z int32, blockID int32, normal [3]float32, attached bool) {
	bottomOffsets := [2]float32{-2.0 / 16, 2.0 / 16}
	topOffsets := bottomOffsets
	if !attached {
		bottomOffsets = [2]float32{-5.0 / 16, 5.0 / 16}
		topOffsets = [2]float32{-1.0 / 16, 1.0 / 16}
	}
	right := [3]float32{normal[2], 0, -normal[0]}
	const half = float32(1.0 / 64)
	for chain := 0; chain < len(bottomOffsets); chain++ {
		minY, maxY := float32(y)+.65, float32(y)+1
		var front, back, side, other [4][3]float32
		for i, edge := range [4]float32{-half, half, half, -half} {
			height := minY
			centerOffset := bottomOffsets[chain]
			if i == 1 || i == 2 {
				height = maxY
				centerOffset = topOffsets[chain]
			}
			cx := float32(x) + .5 + right[0]*centerOffset
			cz := float32(z) + .5 + right[2]*centerOffset
			center := [3]float32{cx, 0, cz}
			front[i] = [3]float32{
				center[0] + right[0]*edge + normal[0]*half, height,
				center[2] + right[2]*edge + normal[2]*half,
			}
			back[i] = [3]float32{front[i][0] - normal[0]*half*2, height, front[i][2] - normal[2]*half*2}
			side[i] = [3]float32{
				center[0] + normal[0]*edge + right[0]*half, height,
				center[2] + normal[2]*edge + right[2]*half,
			}
			other[i] = [3]float32{side[i][0] - right[0]*half*2, height, side[i][2] - right[2]*half*2}
		}
		addSignQuad(mesh, blockID, signFaceIndex(normal), front)
		addSignQuad(mesh, blockID, oppositeSignFace(signFaceIndex(normal)), [4][3]float32{back[3], back[2], back[1], back[0]})
		addSignQuad(mesh, blockID, signFaceIndex(right), side)
		addSignQuad(mesh, blockID, oppositeSignFace(signFaceIndex(right)), [4][3]float32{other[3], other[2], other[1], other[0]})
	}
}

func addSignBoard(mesh *Mesh, x, y, z int32, blockID int32, normal [3]float32, minY, maxY float32) {
	const width = float32(14.0 / 16)
	const offset = float32(1.0 / 64)
	right := [3]float32{normal[2], 0, -normal[0]}
	cx, cz := float32(x)+.5, float32(z)+.5
	var front, back [4][3]float32
	for i, edge := range [4]float32{-width / 2, width / 2, width / 2, -width / 2} {
		height := minY
		if i == 1 || i == 2 {
			height = maxY
		}
		deltaY := height - (minY+maxY)/2
		front[i] = [3]float32{
			cx + right[0]*edge + normal[0]*offset,
			float32(y) + (minY+maxY)/2 + deltaY,
			cz + right[2]*edge + normal[2]*offset,
		}
		back[i] = [3]float32{front[i][0] - normal[0]*offset*2, front[i][1], front[i][2] - normal[2]*offset*2}
	}
	face := signFaceIndex(normal)
	addSignQuad(mesh, blockID, face, front)
	addSignQuad(mesh, blockID, oppositeSignFace(face), [4][3]float32{back[3], back[2], back[1], back[0]})
}

func oppositeSignFace(face int) int {
	return [...]int{1, 0, 3, 2, 5, 4}[face]
}

func addSignPost(mesh *Mesh, x, y, z int32, blockID int32) {
	const half = float32(1.0 / 16)
	minX, maxX := float32(x)+.5-half, float32(x)+.5+half
	minZ, maxZ := float32(z)+.5-half, float32(z)+.5+half
	minY, maxY := float32(y), float32(y)+.3
	faces := [][4][3]float32{
		{{maxX, minY, minZ}, {maxX, maxY, minZ}, {maxX, maxY, maxZ}, {maxX, minY, maxZ}},
		{{minX, minY, maxZ}, {minX, maxY, maxZ}, {minX, maxY, minZ}, {minX, minY, minZ}},
		{{minX, maxY, minZ}, {minX, maxY, maxZ}, {maxX, maxY, maxZ}, {maxX, maxY, minZ}},
		{{minX, minY, maxZ}, {minX, minY, minZ}, {maxX, minY, minZ}, {maxX, minY, maxZ}},
		{{maxX, minY, maxZ}, {maxX, maxY, maxZ}, {minX, maxY, maxZ}, {minX, minY, maxZ}},
		{{minX, minY, minZ}, {minX, maxY, minZ}, {maxX, maxY, minZ}, {maxX, minY, minZ}},
	}
	for face, quad := range faces {
		addSignQuad(mesh, blockID, face, quad)
	}
}

func signFaceIndex(normal [3]float32) int {
	if math.Abs(float64(normal[0])) >= math.Abs(float64(normal[2])) {
		if normal[0] >= 0 {
			return 0
		}
		return 1
	}
	if normal[2] >= 0 {
		return 4
	}
	return 5
}

func addSignQuad(mesh *Mesh, blockID int32, face int, vertices [4][3]float32) {
	base := uint32(len(mesh.Vertices))
	uv := [4][2]float32{{0, 1}, {0, 0}, {1, 0}, {1, 1}}
	for index, vertex := range vertices {
		mesh.Vertices = append(mesh.Vertices, Vertex{
			X: vertex[0], Y: vertex[1], Z: vertex[2], U: uv[index][0], V: uv[index][1],
			BlockID:   blockID,
			FaceIndex: uint8(face), LightingMult: encodeLightingMultiplier(FaceLighting[face]),
		})
	}
	mesh.Indices = append(mesh.Indices, base, base+1, base+2, base, base+2, base+3)
}
