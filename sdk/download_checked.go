package sdk

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/unibaseio/da-sdk-go/lib/bls"
	"github.com/unibaseio/da-sdk-go/lib/bls/erasure"
	"github.com/unibaseio/da-sdk-go/lib/types"
)

// DownloadPieceChecked is DownloadPiece that does not take any single shard on
// trust (audit 2026-10-13 F14: one store answering garbage of the right
// length made DownloadPiece rebuild a wrong piece, and so failed the whole
// file download with no way around that store).
//
// A light client cannot check a shard against its replica name (that needs
// the SRS), but it can check shards against each other: Reed-Solomon encoding
// is linear and works column by column, so the shards' evaluations at a point
// z, one field element per shard, again form a codeword of the same code.
// z is drawn here at random and never leaves this process, so a store cannot
// shape its shard to pass; every 32-byte element must also be canonical
// (< r), so equal field elements mean equal bytes.
//
// Shards are fetched in slot order until the evaluations held decode to a
// codeword that agrees with at least K+1 of them, and with K more than it
// disagrees with (bounded-distance decoding: no other codeword is that close).
// The shards that disagree are dropped and the piece is rebuilt from the
// rest. With honest stores that is K+1 fetches, one more than DownloadPiece.
//
// Stores that collude (several shards forged consistently, which needs the
// data) can still outvote honest ones at the minimum count; file downloads
// check the result against the file hash in any case.
func DownloadPieceChecked(baseUrl string, auth types.Auth, name string) (types.PieceCore, []byte, error) {
	src, err := resolvePiece(baseUrl, auth, name)
	if err != nil {
		return src.pr.PieceCore, nil, err
	}
	res, held, good, err := checkedShards(baseUrl, auth, src)
	if err != nil {
		return src.pr.PieceCore, nil, err
	}
	return finishChecked(src, res, held, good)
}

// checkedShards fetches src's shards until they decode to one codeword (see
// DownloadPieceChecked): the shards (res, by slot), the slots fetched (held)
// and those that agree (good, ascending).
func checkedShards(baseUrl string, auth types.Auth, src pieceSource) (res [][]byte, held, good []int, err error) {
	pr := src.pr
	name := pr.Name
	n, k := int(pr.Policy.N), int(pr.Policy.K)
	rs, err := erasure.NewRS(n, k)
	if err != nil {
		return nil, nil, nil, err
	}

	var z bls.Fr
	if _, err := z.SetRandom(); err != nil {
		return nil, nil, nil, err
	}
	res = make([][]byte, n)
	evals := make([]bls.Fr, n)
	held = make([]int, 0, n)
	for i := range pr.Replicas {
		val, err := src.fetch(baseUrl, auth, i)
		var ev bls.Fr
		if err == nil {
			ev, err = shardEval(val, z)
		}
		if err != nil {
			logger.Debugf("piece %s slot %d: %v", name, i, err)
			continue
		}
		res[i], evals[i] = val, ev
		held = append(held, i)
		if len(held) <= k {
			continue
		}
		good, err := decodeShards(rs, held, evals, smallSearch)
		if err != nil {
			return nil, nil, nil, err
		}
		if good != nil {
			return res, held, good, nil
		}
	}
	if len(held) < k {
		return nil, nil, nil, fmt.Errorf("piece %s: %d of %d shards fetched, %d needed", name, len(held), n, k)
	}
	if len(held) == k {
		return nil, nil, nil, fmt.Errorf("piece %s: only %d shards available, none to check them against", name, k)
	}
	good, err = decodeShards(rs, held, evals, fullSearch)
	if err != nil {
		return nil, nil, nil, err
	}
	if good == nil {
		return nil, nil, nil, fmt.Errorf("piece %s: the %d shards fetched do not agree on one codeword", name, len(held))
	}
	return res, held, good, nil
}

// finishChecked rebuilds the piece from the shards that agree (good) and logs
// the ones that did not.
func finishChecked(src pieceSource, res [][]byte, held, good []int) (types.PieceCore, []byte, error) {
	for _, i := range held {
		if !slices.Contains(good, i) {
			logger.Warnf("piece %s: replica %s (slot %d, on %s) disagrees with the other shards; skipped",
				src.pr.Name, src.pr.Replicas[i], i, src.pr.StoredOn[i])
		}
	}
	data, err := src.rebuild(res, good)
	return src.pr.PieceCore, data, err
}

// shardEval is the shard's elements e_0..e_{L-1} folded at z
// (Σ e_c·z^(L-1-c)), refusing a non-canonical element (≥ r).
func shardEval(shard []byte, z bls.Fr) (bls.Fr, error) {
	var acc, e bls.Fr
	if len(shard)%bls.PadSize != 0 {
		return acc, fmt.Errorf("shard of %d bytes is not whole elements", len(shard))
	}
	for off := 0; off < len(shard); off += bls.PadSize {
		if err := e.SetBytesCanonical(shard[off : off+bls.PadSize]); err != nil {
			return acc, fmt.Errorf("element %d: %w", off/bls.PadSize, err)
		}
		acc.Mul(&acc, &z).Add(&acc, &e)
	}
	return acc, nil
}

// Subset budgets for decodeShards: a small one while shards are still
// arriving, a large one once every slot has been tried.
const (
	smallSearch = 64
	fullSearch  = 4096
)

// decodeShards looks for a codeword of rs that agrees with the evaluations at
// held (ascending, more than K of them) on at least K+1 slots and on K more
// slots than it disagrees on. It returns those slots (ascending), or nil when
// no K-subset tried yields one. All K-subsets are tried when there are at
// most budget of them, else budget random ones (the first held K first).
func decodeShards(rs *erasure.RS, held []int, evals []bls.Fr, budget int) ([]int, error) {
	k, m := rs.Data, len(held)
	if m <= k {
		return nil, nil
	}
	try := func(pick []int) ([]int, error) {
		sub := make([]int, k)
		vec := make([]bls.Fr, k)
		in := make(map[int]bool, k)
		for j, p := range pick {
			sub[j] = held[p]
			in[p] = true
		}
		slices.Sort(sub)
		for j, s := range sub {
			vec[j] = evals[s]
		}
		rest := make([]int, 0, m-k)
		for p, h := range held {
			if !in[p] {
				rest = append(rest, h)
			}
		}
		enc, err := rs.NewReconst(sub)
		if err != nil {
			return nil, err
		}
		re, ok := enc.(*erasure.Reconst)
		if !ok {
			return nil, fmt.Errorf("reconstructor is %T", enc)
		}
		// rest is ascending, so the data slots come first, as EncodeFr returns them
		pred, err := re.EncodeFr(vec, rest)
		if err != nil {
			return nil, err
		}
		agree := slices.Clone(sub)
		for j, h := range rest {
			if pred[j].Equal(&evals[h]) {
				agree = append(agree, h)
			}
		}
		if a := len(agree); a >= k+1 && 2*a >= k+m {
			slices.Sort(agree)
			return agree, nil
		}
		return nil, nil
	}

	if c, ok := binomialUpTo(m, k, budget); ok && c <= budget {
		pick := make([]int, k)
		for j := range pick {
			pick[j] = j
		}
		for {
			good, err := try(pick)
			if good != nil || err != nil {
				return good, err
			}
			// next k-combination of 0..m-1
			j := k - 1
			for j >= 0 && pick[j] == m-k+j {
				j--
			}
			if j < 0 {
				return nil, nil
			}
			pick[j]++
			for l := j + 1; l < k; l++ {
				pick[l] = pick[l-1] + 1
			}
		}
	}
	for t := 0; t < budget; t++ {
		var pick []int
		if t == 0 {
			pick = make([]int, k)
			for j := range pick {
				pick[j] = j
			}
		} else {
			pick = rand.Perm(m)[:k]
		}
		good, err := try(pick)
		if good != nil || err != nil {
			return good, err
		}
	}
	return nil, nil
}

// binomialUpTo is C(m, k), or ok=false once it exceeds limit.
func binomialUpTo(m, k, limit int) (int, bool) {
	if k > m-k {
		k = m - k
	}
	c := 1
	for i := 1; i <= k; i++ {
		c = c * (m - k + i) / i
		if c > limit {
			return c, false
		}
	}
	return c, true
}
