package world

import (
	"fmt"
	"math/bits"
	"sort"

	"github.com/HUA503/minecraft-go/pkg/inventory"
	"github.com/HUA503/minecraft-go/pkg/nbt"
)

const (
	runtimeIDTag = "minecraft:go_runtime_id"
	biomeIDTag   = "minecraft:go_biome_id"
)

var biomeRegistryNames = map[int32]string{
	0:  "minecraft:plains",
	1:  "minecraft:forest",
	2:  "minecraft:birch_forest",
	3:  "minecraft:taiga",
	4:  "minecraft:desert",
	5:  "minecraft:swamp",
	6:  "minecraft:windswept_hills",
	7:  "minecraft:ocean",
	8:  "minecraft:jungle",
	9:  "minecraft:nether_wastes",
	10: "minecraft:crimson_forest",
	11: "minecraft:warped_forest",
}

var biomeIDsByRegistryName = func() map[string]int32 {
	out := make(map[string]int32, len(biomeRegistryNames))
	for id, name := range biomeRegistryNames {
		out[name] = id
	}
	return out
}()

func encodePalettedContainer(container *PalettedContainer, blocks bool) *nbt.CompoundTag {
	out := nbt.NewCompound()
	capacity := 64
	if blocks {
		capacity = 4096
	}
	if container == nil || container.Capacity != capacity || len(container.Data) < capacity {
		container = NewPalettedContainer(capacity, 0)
		if !blocks {
			container = NewPalettedContainer(capacity, 1)
		}
	}

	palette, _ := container.CompactPalette()
	elementType := nbt.TagCompound
	if !blocks {
		elementType = nbt.TagString
	}
	entries := &nbt.ListTag{ElementType: elementType, Elements: make([]nbt.Tag, 0, len(palette))}
	for _, value := range palette {
		if blocks {
			entry := nbt.NewCompound()
			name, properties, ok := inventory.BlockStateNBT(value)
			if !ok {
				// The extension keeps the local runtime ID lossless. Air is a
				// safe vanilla fallback for IDs absent from the current catalog.
				name = "minecraft:air"
			}
			entry.Put("id", &nbt.StringTag{Value: name})
			entry.Put(runtimeIDTag, &nbt.IntTag{Value: value})
			if len(properties) > 0 {
				propertyTag := nbt.NewCompound()
				keys := make([]string, 0, len(properties))
				for key := range properties {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				for _, key := range keys {
					propertyTag.Put(key, &nbt.StringTag{Value: properties[key]})
				}
				entry.Put("properties", propertyTag)
			}
			entries.Elements = append(entries.Elements, entry)
		} else {
			name, ok := biomeRegistryNames[value]
			if !ok {
				name = biomeRegistryNames[0]
			}
			entries.Elements = append(entries.Elements, &nbt.StringTag{Value: name})
		}
	}
	out.Put("palette", entries)
	if len(palette) <= 1 {
		return out
	}
	bpe := bits.Len(uint(len(palette) - 1))
	if blocks && bpe < 4 {
		bpe = 4
	}
	packed := container.PackToBitStorage(palette, bpe)
	longs := make([]int64, len(packed))
	for i, value := range packed {
		longs[i] = int64(value)
	}
	out.Put("data", &nbt.LongArrayTag{Value: longs})
	return out
}

func decodePalettedContainer(tag nbt.Tag, target *PalettedContainer, blocks bool) error {
	compound, ok := tag.(*nbt.CompoundTag)
	if !ok || target == nil {
		return fmt.Errorf("expected container compound")
	}
	wantCapacity := 64
	if blocks {
		wantCapacity = 4096
	}
	if target.Capacity != wantCapacity || len(target.Data) < wantCapacity {
		return fmt.Errorf("target container has invalid capacity")
	}
	paletteTag, ok := compound.Get("palette").(*nbt.ListTag)
	if !ok || (len(paletteTag.Elements) > 0 && paletteTag.ElementType != nbt.TagCompound && !(!blocks && paletteTag.ElementType == nbt.TagString)) {
		return fmt.Errorf("missing or invalid palette")
	}
	if len(paletteTag.Elements) == 0 || len(paletteTag.Elements) > wantCapacity {
		return fmt.Errorf("palette length %d is invalid", len(paletteTag.Elements))
	}
	palette := make([]int32, len(paletteTag.Elements))
	for i, element := range paletteTag.Elements {
		if !blocks {
			if text, ok := element.(*nbt.StringTag); ok {
				value, exists := biomeIDsByRegistryName[text.Value]
				if !exists {
					return fmt.Errorf("unknown biome %q", text.Value)
				}
				palette[i] = value
				continue
			}
		}
		entry, ok := element.(*nbt.CompoundTag)
		if !ok {
			return fmt.Errorf("palette entry %d is not a compound", i)
		}
		name := entry.GetString("id")
		if name == "" {
			name = entry.GetString("Name") // pre-26.3 block state codec
		}
		if blocks {
			if local, ok := entry.Get(runtimeIDTag).(*nbt.IntTag); ok {
				if local.Value < 0 {
					return fmt.Errorf("palette entry %d has negative runtime ID", i)
				}
				palette[i] = local.Value
				continue
			}
			if name == "minecraft:air" {
				palette[i] = 0
				continue
			}
			properties, err := parseBlockStateProperties(entry)
			if err != nil {
				return fmt.Errorf("palette entry %d properties: %w", i, err)
			}
			value, exists := inventory.BlockStateFromNBT(name, properties)
			if !exists {
				return fmt.Errorf("unknown block %q in palette entry %d", name, i)
			}
			palette[i] = value
		} else {
			if local, ok := entry.Get(biomeIDTag).(*nbt.IntTag); ok {
				if local.Value < 0 {
					return fmt.Errorf("palette entry %d has negative biome ID", i)
				}
				palette[i] = local.Value
				continue
			}
			value, exists := biomeIDsByRegistryName[name]
			if !exists {
				return fmt.Errorf("unknown biome %q in palette entry %d", name, i)
			}
			palette[i] = value
		}
	}
	if len(palette) == 1 {
		for i := 0; i < wantCapacity; i++ {
			target.Data[i] = palette[0]
		}
		return nil
	}
	dataTag, ok := compound.Get("data").(*nbt.LongArrayTag)
	if !ok {
		return fmt.Errorf("missing packed data")
	}
	bpe := bits.Len(uint(len(palette) - 1))
	if blocks && bpe < 4 {
		bpe = 4
	}
	entriesPerLong := 64 / bpe
	wantLongs := (wantCapacity + entriesPerLong - 1) / entriesPerLong
	if len(dataTag.Value) != wantLongs {
		return fmt.Errorf("packed data length %d, want %d", len(dataTag.Value), wantLongs)
	}
	packed := make([]uint64, len(dataTag.Value))
	for i, value := range dataTag.Value {
		packed[i] = uint64(value)
	}
	target.UnpackFromBitStorage(packed, palette, bpe)
	for i := 0; i < wantCapacity; i++ {
		entriesPerLong := 64 / bpe
		paletteIndex := int((packed[i/entriesPerLong] >> ((i % entriesPerLong) * bpe)) & uint64((1<<bpe)-1))
		if paletteIndex >= len(palette) {
			return fmt.Errorf("packed entry %d has invalid palette index %d", i, paletteIndex)
		}
	}
	return nil
}

func parseBlockStateProperties(entry *nbt.CompoundTag) (map[string]string, error) {
	value := entry.Get("properties")
	if value == nil {
		value = entry.Get("Properties") // old block state codec field name
	}
	if value == nil {
		return nil, nil
	}
	compound, ok := value.(*nbt.CompoundTag)
	if !ok {
		return nil, fmt.Errorf("expected compound, got %T", value)
	}
	properties := make(map[string]string, len(compound.Value))
	for key, property := range compound.Value {
		text, ok := property.(*nbt.StringTag)
		if !ok {
			return nil, fmt.Errorf("property %q must be a string", key)
		}
		properties[key] = text.Value
	}
	return properties, nil
}
