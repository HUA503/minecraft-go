package render

import (
	"fmt"
	"testing"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

func TestWheatCropStagesUseOfficialCutoutTextures(t *testing.T) {
	for age := 0; age <= 7; age++ {
		state := inventory.WheatCropBlockState(age)
		texture := Textures[state]
		if texture == nil {
			t.Fatalf("wheat age %d has no registered block texture", age)
		}
		if !IsFoliage(state) || IsOpaqueCube(state) {
			t.Fatalf("wheat age %d is not classified as a cutout plant", age)
		}
		mesh := BuildSectionMesh(func(x, y, z int32) int32 {
			if x == 0 && y == 0 && z == 0 {
				return state
			}
			return 0
		}, 0, 0, 0)
		if len(mesh.Vertices) != 8 {
			t.Fatalf("wheat age %d mesh has %d vertices, want two crossed planes", age, len(mesh.Vertices))
		}
		for _, vertex := range mesh.Vertices {
			if vertex.BlockID != state {
				t.Fatalf("wheat age %d vertex texture id=%d, want %d", age, vertex.BlockID, state)
			}
		}
		wantHeight := float32(age+1) / 8
		for _, vertex := range mesh.Vertices {
			if vertex.Y > wantHeight+0.0001 {
				t.Fatalf("wheat age %d reaches height %.3f, want no more than %.3f", age, vertex.Y, wantHeight)
			}
		}
	}
}

func TestFarmlandUsesOfficialMoistureTexturesAndCreativeIcon(t *testing.T) {
	if Textures[60] == nil || Textures[inventory.FarmlandBlockState(0)] == nil || Textures[inventory.FarmlandBlockState(7)] == nil {
		t.Fatal("dry or moist farmland texture was not loaded")
	}
	if _, ok := GetOfficialItemSprite(60); !ok {
		t.Fatal("farmland creative icon could not be rendered from the official block texture")
	}
}

func TestCocoaPodsUseOfficialStageTexturesAndAttachedModels(t *testing.T) {
	for facing := 0; facing < 4; facing++ {
		for age := 0; age <= 2; age++ {
			state := inventory.CocoaPodBlockState(facing, age)
			if Textures[state] == nil {
				t.Fatalf("cocoa facing %d age %d has no stage texture", facing, age)
			}
			textureName := fmt.Sprintf("cocoa_stage%d", age)
			if _, ok := GetOfficialTexture("block", textureName); !ok {
				t.Fatalf("official cocoa texture %q is missing", textureName)
			}
		}
	}
	state := inventory.CocoaPodBlockState(0, 2)
	mesh := BuildSectionMesh(func(x, y, z int32) int32 {
		if x == 0 && y == 0 && z == 0 {
			return state
		}
		if x == 0 && y == 0 && z == 1 {
			block, _ := inventory.ExtendedBlockByName("minecraft:jungle_log")
			return block.RuntimeID
		}
		return 0
	}, 0, 0, 0)
	cocoaVertices := 0
	minX, maxX, minZ, maxZ := float32(1), float32(0), float32(1), float32(0)
	for _, vertex := range mesh.Vertices {
		if vertex.BlockID != state {
			continue
		}
		cocoaVertices++
		if vertex.X < minX {
			minX = vertex.X
		}
		if vertex.X > maxX {
			maxX = vertex.X
		}
		if vertex.Z < minZ {
			minZ = vertex.Z
		}
		if vertex.Z > maxZ {
			maxZ = vertex.Z
		}
	}
	if cocoaVertices != 20 {
		t.Fatalf("attached cocoa pod has %d vertices, want 20 with support-side culling", cocoaVertices)
	}
	if minX < .24 || maxX > .76 || minZ < .68 || maxZ > 1 {
		t.Fatalf("north-facing cocoa model bounds X=[%.3f,%.3f] Z=[%.3f,%.3f]", minX, maxX, minZ, maxZ)
	}
}

func TestRootVegetableCropsUseOfficialStageAndSeedTextures(t *testing.T) {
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
	} {
		for age := 0; age <= inventory.CropMaxAge(crop.kind); age++ {
			state := inventory.CropBlockState(crop.kind, age)
			if Textures[state] == nil || !IsFoliage(state) {
				_, official := GetOfficialTexture("block", crop.texture)
				t.Fatalf("crop %d age %d lacks its cutout texture (registry=%v official=%v)", crop.kind, age, Textures[state] != nil, official)
			}
		}
	}
	for _, seed := range []int32{
		inventory.ItemBeetrootSeeds, inventory.ItemPumpkinSeeds, inventory.ItemMelonSeeds,
		inventory.ItemTorchflowerSeeds, inventory.ItemPitcherPod,
	} {
		if _, ok := GetOfficialItemSprite(seed); !ok {
			t.Errorf("seed item %d has no official inventory icon", seed)
		}
	}
}
