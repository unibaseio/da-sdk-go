package sdk

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"testing"

	"github.com/unibaseio/da-sdk-go/lib/bls"
	"github.com/unibaseio/da-sdk-go/lib/bls/erasure"
	"github.com/unibaseio/da-sdk-go/lib/types"
)

// garbageShard is a well-formed shard (right length, canonical elements) that
// is not the slot's data: what a store answering junk returns.
func garbageShard() []byte {
	return bls.Pad(bytes.Repeat([]byte{0x5a}, 62))
}

// F14: one store answering garbage of the right length. DownloadPiece takes
// the first K shards and rebuilds a wrong piece when the garbage is among
// them; DownloadPieceChecked finds the shard that disagrees and skips it,
// whichever slot it is in.
func TestDownloadPieceCheckedSkipsGarbageShard(t *testing.T) {
	for slot := 0; slot < 6; slot++ {
		n := newRSNet(t)
		n.set(func(n *rsNet) { n.shards[n.names[slot]] = garbageShard() })
		if slot < 4 {
			_, data, err := DownloadPiece(n.gw.URL, types.Auth{}, "p")
			if err == nil && bytes.Equal(data, n.data) {
				t.Fatalf("slot %d: fast path rebuilt the right piece from a garbage shard", slot)
			}
		}
		_, data, err := DownloadPieceChecked(n.gw.URL, types.Auth{}, "p")
		if err != nil || !bytes.Equal(data, n.data) {
			t.Fatalf("slot %d garbage: err=%v equal=%v", slot, err, bytes.Equal(data, n.data))
		}
	}
}

func TestDownloadPieceCheckedHonest(t *testing.T) {
	n := newRSNet(t)
	_, data, err := DownloadPieceChecked(n.gw.URL, types.Auth{}, "p")
	if err != nil || !bytes.Equal(data, n.data) {
		t.Fatalf("honest: err=%v", err)
	}
}

// An element ≥ r would read as a different field element than its bytes:
// such a shard is refused outright.
func TestDownloadPieceCheckedNonCanonical(t *testing.T) {
	n := newRSNet(t)
	n.set(func(n *rsNet) { n.shards[n.names[1]] = bytes.Repeat([]byte{0xff}, 2*bls.PadSize) })
	_, data, err := DownloadPieceChecked(n.gw.URL, types.Auth{}, "p")
	if err != nil || !bytes.Equal(data, n.data) {
		t.Fatalf("non-canonical shard: err=%v", err)
	}
}

// Two bad shards of 6/4 are past what 6 shards can correct: an error, never
// a wrong piece.
func TestDownloadPieceCheckedTooManyBad(t *testing.T) {
	n := newRSNet(t)
	n.set(func(n *rsNet) {
		n.shards[n.names[0]] = garbageShard()
		n.shards[n.names[5]] = bls.Pad(bytes.Repeat([]byte{0x33}, 62))
	})
	if _, _, err := DownloadPieceChecked(n.gw.URL, types.Auth{}, "p"); err == nil {
		t.Fatal("two garbage shards of six accepted")
	}
}

// With only K shards there is nothing to check against: an error.
func TestDownloadPieceCheckedOnlyK(t *testing.T) {
	n := newRSNet(t)
	n.set(func(n *rsNet) {
		delete(n.shards, n.names[4])
		delete(n.shards, n.names[5])
	})
	if _, _, err := DownloadPieceChecked(n.gw.URL, types.Auth{}, "p"); err == nil {
		t.Fatal("unchecked K shards accepted")
	}
}

// The decoder on the larger policies, with errors inside the radius.
func TestDecodeShardsLargeCodes(t *testing.T) {
	for _, c := range []struct {
		n, k int
		bad  []int
	}{
		{14, 7, []int{0, 9, 13}},
		{32, 16, []int{2, 3, 17, 30}},
		{64, 32, []int{0, 5, 31, 40, 63}},
	} {
		rs, err := erasure.NewRS(c.n, c.k)
		if err != nil {
			t.Fatal(err)
		}
		evals := make([]bls.Fr, c.n)
		for i := 0; i < c.k; i++ {
			evals[i].SetRandom()
		}
		par, err := rs.EncodeFr(evals[:c.k], nil)
		if err != nil {
			t.Fatal(err)
		}
		copy(evals[c.k:], par)
		for _, b := range c.bad {
			evals[b].SetRandom()
		}
		held := make([]int, c.n)
		var want []int
		for i := range held {
			held[i] = i
			if !slices.Contains(c.bad, i) {
				want = append(want, i)
			}
		}
		got, err := decodeShards(rs, held, evals, fullSearch)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("%d/%d bad %v: got %v err %v", c.n, c.k, c.bad, got, err)
		}
		// K+1 shards, one of them bad: nothing is accepted that includes it
		if got, _ := decodeShards(rs, held[:c.k+1], evals, fullSearch); slices.ContainsFunc(got, func(i int) bool { return slices.Contains(c.bad, i) }) {
			t.Fatalf("%d/%d: accepted a bad shard from K+1: %v", c.n, c.k, got)
		}
	}
}

// File downloads: a hash mismatch from the fast fetch is followed by a fetch
// with every shard checked, so the garbage store no longer fails the file.
func TestDownloadOfSkipsGarbageStore(t *testing.T) {
	n := newRSNet(t)
	sum := sha256.Sum256(n.data)
	n.set(func(n *rsNet) {
		n.file = &types.FileReceipt{
			FileCore: types.FileCore{Name: "f", Policy: n.gwRec.Policy, Hash: hex.EncodeToString(sum[:]), Size: int64(len(n.data))},
			Pieces:   []string{"p"},
		}
		n.shards[n.names[2]] = garbageShard()
	})

	ks := newMemPieces()
	var out bytes.Buffer
	if err := DownloadOf(n.gw.URL, types.Auth{}, "f", types.EmptyAddr, ks, &out); err != nil || !bytes.Equal(out.Bytes(), n.data) {
		t.Fatalf("cached download: err=%v equal=%v", err, bytes.Equal(out.Bytes(), n.data))
	}
	if ks.len() != 1 {
		t.Fatalf("cached %d pieces, want 1", ks.len())
	}

	if err := CheckFileParallelOf(n.gw.URL, types.Auth{}, "f", types.EmptyAddr, 2, newMemPieces()); err != nil {
		t.Fatalf("parallel check: %v", err)
	}

	// streaming (no cache): the first pass is already written, so it fails
	// with the mismatch and the caller retries with DownloadOfChecked
	out.Reset()
	if err := DownloadOf(n.gw.URL, types.Auth{}, "f", types.EmptyAddr, nil, &out); !errors.Is(err, ErrFileHashMismatch) {
		t.Fatalf("streamed fast download: err=%v, want a hash mismatch", err)
	}
	out.Reset()
	if err := DownloadOfChecked(n.gw.URL, types.Auth{}, "f", types.EmptyAddr, nil, &out); err != nil || !bytes.Equal(out.Bytes(), n.data) {
		t.Fatalf("checked stream: err=%v", err)
	}
}

func TestDownloadPieceAndSaveVerifiedRetriesChecked(t *testing.T) {
	n := newRSNet(t)
	n.set(func(n *rsNet) { n.shards[n.names[0]] = garbageShard() })
	ks := newMemPieces()
	verify := func(_ types.PieceCore, b []byte) error {
		if !bytes.Equal(b, n.data) {
			return errors.New("wrong bytes")
		}
		return nil
	}
	if err := DownloadPieceAndSaveVerified(n.gw.URL, types.Auth{}, "p", ks, verify); err != nil {
		t.Fatalf("verified save: %v", err)
	}
	if ks.len() != 1 {
		t.Fatal("piece not cached")
	}
}
