package world

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

func TestDecodeRegionJournalRejectsNonCanonicalHeaders(t *testing.T) {
	valid := encodeRegionJournalRecord(regionJournalPrepared, regionTransaction{
		index:       chunkIndex(1, 1),
		newLocation: [4]byte{0, 0, 2, 1},
	})
	tests := []struct {
		name   string
		mutate func([]byte)
	}{
		{
			name: "reserved byte",
			mutate: func(record []byte) {
				record[5] = 1
			},
		},
		{
			name: "empty location with sector count",
			mutate: func(record []byte) {
				record[11] = 1
			},
		},
		{
			name: "location overlaps region header",
			mutate: func(record []byte) {
				record[10] = 1
				record[11] = 1
			},
		},
		{
			name: "allocated location has no sectors",
			mutate: func(record []byte) {
				record[10] = 2
				record[11] = 0
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			record := bytes.Clone(valid)
			test.mutate(record)
			binary.BigEndian.PutUint32(record[24:28], crc32.ChecksumIEEE(record[:24]))
			if _, _, ok := decodeRegionJournalRecord(record); ok {
				t.Fatal("decoder accepted a non-canonical region header")
			}
		})
	}
}

func TestRegionRecoveryPreservesJournalOutsideFileBounds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "r.0.0.mca")
	region, err := OpenRegion(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := region.WriteChunkData(1, 1, testChunkTag("preserve")); err != nil {
		t.Fatal(err)
	}
	index := chunkIndex(1, 1)
	transaction := regionTransaction{index: index}
	if _, err := region.file.ReadAt(transaction.oldLocation[:], int64(index*4)); err != nil {
		t.Fatal(err)
	}
	if _, err := region.file.ReadAt(transaction.oldTimestamp[:], int64(4096+index*4)); err != nil {
		t.Fatal(err)
	}
	if err := region.file.Close(); err != nil {
		t.Fatal(err)
	}
	region.file = nil

	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	transaction.newLocation = [4]byte{0, 0xFF, 0xFF, 1}
	journal := encodeRegionJournalRecord(regionJournalPrepared, transaction)
	if err := os.WriteFile(path+".txn", journal, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenRegion(path); err == nil {
		t.Fatal("opening a region with an out-of-file recovery allocation should fail")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(after[:8192], before[:8192]) {
		t.Fatal("invalid recovery journal changed the region headers")
	}
	if _, err := os.Stat(path + ".txn"); err != nil {
		t.Fatalf("out-of-file journal was not preserved: %v", err)
	}
}

func FuzzDecodeRegionJournalRecord(f *testing.F) {
	f.Add(encodeRegionJournalRecord(regionJournalPrepared, regionTransaction{index: chunkIndex(1, 1)}))
	f.Add(encodeRegionJournalRecord(regionJournalCommitted, regionTransaction{
		index:        chunkIndex(31, 31),
		oldLocation:  [4]byte{0, 0, 2, 1},
		newLocation:  [4]byte{0, 0, 3, 1},
		oldTimestamp: [4]byte{1, 2, 3, 4},
		newTimestamp: [4]byte{5, 6, 7, 8},
	}))
	f.Fuzz(func(t *testing.T, input []byte) {
		state, transaction, ok := decodeRegionJournalRecord(input)
		if !ok {
			return
		}
		if got := encodeRegionJournalRecord(state, transaction); !bytes.Equal(got, input) {
			t.Fatalf("accepted record is not canonical: got %x, want %x", got, input)
		}
	})
}
