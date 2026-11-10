package sdk

import (
	"bytes"
	"testing"

	"github.com/unibaseio/da-sdk-go/lib/types"
)

// Every slot, data or parity, is rebuilt byte for byte from the others.
func TestRebuildShardEverySlot(t *testing.T) {
	for slot := 0; slot < 6; slot++ {
		n := newRSNet(t)
		want := n.shards[n.names[slot]]
		n.set(func(n *rsNet) { delete(n.shards, n.names[slot]) }) // the lost replica
		_, got, err := RebuildShard(n.gw.URL, types.Auth{}, "p", slot)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("slot %d: err=%v equal=%v", slot, err, bytes.Equal(got, want))
		}
	}
}

// A store answering garbage: the plain rebuild may use it; the checked one
// drops it and rebuilds the right shard.
func TestRebuildShardCheckedSkipsGarbage(t *testing.T) {
	n := newRSNet(t)
	const slot = 5
	want := n.shards[n.names[slot]]
	n.set(func(n *rsNet) {
		delete(n.shards, n.names[slot])
		n.shards[n.names[1]] = garbageShard()
	})
	if _, got, err := RebuildShard(n.gw.URL, types.Auth{}, "p", slot); err == nil && bytes.Equal(got, want) {
		t.Fatal("the plain rebuild got the right shard through a garbage one (the test does not exercise the garbage)")
	}
	// one slot lost and one garbage leave K good shards, nothing to check
	// them against: an error, never a wrong shard
	if _, got, err := RebuildShardChecked(n.gw.URL, types.Auth{}, "p", slot); err == nil && !bytes.Equal(got, want) {
		t.Fatal("checked rebuild returned a wrong shard")
	}
}

func TestRebuildShardCheckedWithSpare(t *testing.T) {
	n := newRSNet(t)
	const slot = 2
	want := n.shards[n.names[slot]]
	n.set(func(n *rsNet) { n.shards[n.names[4]] = garbageShard() }) // lost slot still served (honestly), one garbage
	_, got, err := RebuildShardChecked(n.gw.URL, types.Auth{}, "p", slot)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("checked rebuild with a spare: err=%v equal=%v", err, bytes.Equal(got, want))
	}
}
