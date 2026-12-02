package fluid

import (
	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/world/gen"
)

// FluidType identifies water or lava.
type FluidType int

const (
	FluidWater FluidType = iota
	FluidLava
)

// Simulator manages tick-based fluid spreading and interaction.
type Simulator struct {
	worldGetter         func(x, y, z int32) int32
	worldSetter         func(x, y, z int32, blockID int32)
	supportsWaterSource func(blockID int32) bool
}

func NewSimulator(getter func(x, y, z int32) int32, setter func(x, y, z int32, blockID int32), support ...func(blockID int32) bool) *Simulator {
	supportsWaterSource := func(blockID int32) bool {
		return blockID != gen.BlockAir && !inventory.IsReplaceableBlock(blockID) && !inventory.IsWaterBlock(blockID) && !inventory.IsLavaBlock(blockID)
	}
	if len(support) > 0 && support[0] != nil {
		supportsWaterSource = support[0]
	}
	return &Simulator{
		worldGetter:         getter,
		worldSetter:         setter,
		supportsWaterSource: supportsWaterSource,
	}
}

// SpreadStep simulates one step of fluid spreading from source at (x, y, z).
func (s *Simulator) SpreadStep(x, y, z int32, fluid FluidType) {
	currBlock := s.worldGetter(x, y, z)
	lava, level, ok := inventory.FluidStateProperties(currBlock)
	if !ok || lava != (fluid == FluidLava) {
		return
	}

	// 1. Check downwards flow first
	belowY := y - 1
	belowBlock := s.worldGetter(x, belowY, z)
	if belowBlock == gen.BlockAir {
		s.worldSetter(x, belowY, z, inventory.FluidBlockState(lava, 8))
		return
	}

	// 2. Check fluid interactions (Water meeting Lava)
	if fluid == FluidWater {
		if inventory.IsLavaBlock(belowBlock) {
			_, lavaLevel, _ := inventory.FluidStateProperties(belowBlock)
			if lavaLevel == 0 {
				s.worldSetter(x, belowY, z, gen.BlockObsidian)
				return
			}
			s.worldSetter(x, belowY, z, gen.BlockCobblestone)
			return
		}
	}

	// 3. Horizontal spreading
	neighbors := [][2]int32{
		{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	}
	if level >= 7 {
		return
	}
	nextState := inventory.FluidBlockState(lava, level+1)

	for _, off := range neighbors {
		nx := x + off[0]
		nz := z + off[1]
		nb := s.worldGetter(nx, y, nz)

		if nb == gen.BlockAir {
			s.worldSetter(nx, y, nz, nextState)
		} else if currentLava, neighborLevel, isFluid := inventory.FluidStateProperties(nb); isFluid && currentLava == lava && neighborLevel > level+1 {
			s.worldSetter(nx, y, nz, nextState)
		} else if fluid == FluidWater && inventory.IsLavaBlock(nb) {
			_, lavaLevel, _ := inventory.FluidStateProperties(nb)
			if lavaLevel == 0 {
				// Water touching lava source -> Obsidian
				s.worldSetter(nx, y, nz, gen.BlockObsidian)
			} else {
				// Water touching flowing lava -> Cobblestone
				s.worldSetter(nx, y, nz, gen.BlockCobblestone)
			}
		}
	}
}

// CheckInfiniteWaterSource checks if (x, y, z) has >= 2 adjacent water source blocks.
func (s *Simulator) CheckInfiniteWaterSource(x, y, z int32) bool {
	current := s.worldGetter(x, y, z)
	if current != gen.BlockAir {
		lava, level, isFluid := inventory.FluidStateProperties(current)
		// Source blocks do not need regeneration, and falling water cannot
		// become a source merely because it is next to two source blocks.
		if !isFluid || lava || level == 0 || level >= 8 {
			return false
		}
	}
	// Flowing water only regenerates when its block has sturdy support. Air,
	// replaceable plants, and other fluids cannot act as the source floor.
	below := s.worldGetter(x, y-1, z)
	if !s.supportsWaterSource(below) {
		return false
	}

	adjacentSources := 0
	neighbors := [][2]int32{
		{1, 0}, {-1, 0}, {0, 1}, {0, -1},
	}
	for _, off := range neighbors {
		if s.worldGetter(x+off[0], y, z+off[1]) == inventory.FluidBlockState(false, 0) {
			adjacentSources++
		}
	}

	if adjacentSources >= 2 {
		s.worldSetter(x, y, z, gen.BlockWater)
		return true
	}
	return false
}
