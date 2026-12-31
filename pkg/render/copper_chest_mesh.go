package render

import (
	"math"

	"github.com/HUA503/minecraft-go/pkg/inventory"
)

const copperChestModelTextureBase int32 = 99100

func copperChestModelTextureID(itemID int32, part, face int) int32 {
	return copperChestModelTextureBase + (itemID-inventory.FirstCopperChestItem)*13 + int32(part*6+face)
}

func initCopperChestModelTextures() {
	image, ok := GetOfficialImage("entity/chest/normal.png")
	if !ok || image.Width != 64 || image.Height != 64 {
		return
	}
	patches := [2][6][2]int{
		{{28, 33}, {14, 33}, {14, 19}, {28, 19}, {42, 33}, {0, 33}},
		{{28, 14}, {14, 14}, {28, 0}, {14, 0}, {42, 14}, {0, 14}},
	}
	for oxidation := 0; oxidation < 4; oxidation++ {
		for _, waxed := range []bool{false, true} {
			itemID := inventory.CopperChestItem(oxidation, waxed)
			for part := range patches {
				for face, origin := range patches[part] {
					texture := cropEnderChestTexture(image, origin[0], origin[1], 14, 14)
					texture = tintCopperChestTexture(texture, oxidation)
					id := copperChestModelTextureID(itemID, part, face)
					Textures[id] = &BlockFaceTextures{Top: texture, Bottom: texture, Side: texture}
				}
			}
			// Java's lock has its own UV patch. Keep the gold pixels untouched;
			// the surrounding wood patches are always copper-tinted below.
			lock := cropEnderChestTexture(image, 4, 1, 2, 4)
			Textures[copperChestModelTextureID(itemID, 2, 0)] = &BlockFaceTextures{Top: lock, Bottom: lock, Side: lock}
		}
	}
}

func tintCopperChestTexture(texture BlockTexture, oxidation int) BlockTexture {
	for y := range texture {
		for x, color := range texture[y] {
			texture[y][x] = tintCopperChestColor(color, oxidation)
		}
	}
	return texture
}

func copperChestItemTexture(texture *RawImage, oxidation int) *RawImage {
	if texture == nil || texture.Width != 64 || texture.Height != 64 || len(texture.Pixels) < 64*64 {
		return nil
	}
	out := &RawImage{Width: texture.Width, Height: texture.Height, Pixels: append([]uint32(nil), texture.Pixels...)}
	for y := 0; y < out.Height; y++ {
		for x := 0; x < out.Width; x++ {
			// Keep only the lock's 2x4 UV patch in its original gold color.
			if x >= 4 && x < 6 && y >= 1 && y < 5 {
				continue
			}
			index := y*out.Width + x
			out.Pixels[index] = tintCopperChestColor(out.Pixels[index], oxidation)
		}
	}
	return out
}

func tintCopperChestColor(color uint32, oxidation int) uint32 {
	if color>>24 == 0 || oxidation < 0 || oxidation > 3 {
		return color
	}
	red, green, blue := float64((color>>16)&0xFF), float64((color>>8)&0xFF), float64(color&0xFF)
	base := [...][3]float64{{184, 111, 62}, {174, 128, 100}, {112, 153, 126}, {66, 165, 154}}[oxidation]
	luminance := (red*0.299 + green*0.587 + blue*0.114) / 128
	if luminance > 1.45 {
		luminance = 1.45
	}
	if luminance < 0.28 {
		luminance = 0.28
	}
	channels := [3]uint32{}
	for index, channel := range base {
		value := math.Min(255, channel*luminance)
		channels[index] = uint32(value)
	}
	return color&0xFF000000 | channels[0]<<16 | channels[1]<<8 | channels[2]
}
