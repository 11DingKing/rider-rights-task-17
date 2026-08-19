package shard

import "testing"

func TestRotatedShardKeepsJSONLSuffix(t *testing.T) {
	got := rotatedShardPath("/data/items/2026-08-20.jsonl", 1)
	want := "/data/items/2026-08-20_001.jsonl"
	if got != want {
		t.Fatalf("rotated path = %q, want %q", got, want)
	}
	if !isShardDataFile(got) {
		t.Fatal("rotated shard was not recognized by scanner")
	}
}
