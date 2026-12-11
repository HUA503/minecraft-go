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
	if err := region.WriteChunkData(-1, 0, testChunkTag("negative-region")); err != nil {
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
