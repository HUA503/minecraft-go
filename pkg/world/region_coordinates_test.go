package world

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRegionRejectsChunkCoordinatesOutsideItsRegion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	defer region.Close()
	if err := region.WriteChunkData(1, 1, testChunkTag("preserve")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if err := region.WriteChunkData(33, 1, testChunkTag("must-not-alias-slot-one")); err == nil {
		t.Fatal("write accepted chunk coordinates from an adjacent region")
	}
	if _, err := region.ReadChunkData(33, 1); err == nil {
		t.Fatal("read accepted chunk coordinates from an adjacent region")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after, before) {
		t.Fatal("rejected out-of-region write changed the region file")
	}
	got, err := region.ReadChunkData(1, 1)
	if err != nil || got.GetString("Status") != "preserve" {
		t.Fatalf("original chunk after rejected alias write = (%v, %v)", got, err)
	}
}

func TestRegionCoordinatesUseFloorDivisionForNegativeChunks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.-1.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	defer region.Close()
	if err := region.WriteChunkData(-1, 0, testChunkTagAt(-1, 0, "negative-region")); err != nil {
		t.Fatalf("valid negative chunk coordinate was rejected: %v", err)
	}
	if _, err := region.ReadChunkData(31, 0); err == nil {
		t.Fatal("positive chunk coordinate was accepted by negative region despite sharing a masked slot")
	}
	got, err := region.ReadChunkData(-1, 0)
	if err != nil || got.GetString("Status") != "negative-region" {
		t.Fatalf("negative-coordinate chunk read = (%v, %v)", got, err)
	}
}

func TestRegionRejectsChunkNBTCoordinatesThatDoNotMatchWriteSlot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	defer region.Close()
	if err := region.WriteChunkData(1, 1, testChunkTag("preserve")); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		x, z int32
	}{
		{name: "xPos mismatch", x: 1, z: 2},
		{name: "zPos mismatch", x: 2, z: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := region.WriteChunkData(2, 2, testChunkTagAt(tc.x, tc.z, "must-not-be-written")); err == nil {
				t.Fatal("write accepted chunk NBT coordinates that target a different chunk")
			}
			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(after, before) {
				t.Fatal("rejected mismatched chunk NBT changed the region file")
			}
		})
	}
	if err := region.WriteChunkData(2, 2, testChunkTagAt(2, 2, "valid")); err != nil {
		t.Fatalf("valid matching chunk tag was rejected: %v", err)
	}
	for _, tc := range []struct {
		x, z int32
		want string
	}{{1, 1, "preserve"}, {2, 2, "valid"}} {
		got, err := region.ReadChunkData(tc.x, tc.z)
		if err != nil || got.GetString("Status") != tc.want {
			t.Errorf("chunk (%d,%d) after attempted mismatched writes = (%v, %v), want status %q", tc.x, tc.z, got, err, tc.want)
		}
	}
}
