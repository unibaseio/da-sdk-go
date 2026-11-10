package sdk

import (
	"context"
	"fmt"
	"net/url"

	"github.com/unibaseio/da-sdk-go/lib/bls"
	"github.com/unibaseio/da-sdk-go/lib/bls/erasure"
	"github.com/unibaseio/da-sdk-go/lib/types"
)

// RebuildShard rebuilds shard slot of piece name (its padded bytes, as the
// encoder made them) from K other shards, without decoding the piece: a store
// repairing a lost replica stores just this shard (REPLICA_REPAIR_DESIGN.md
// 3.3). The shards are taken as they come (any K of the right length);
// RebuildShardChecked checks them against each other first. Either way the
// caller must check the result against the replica's commitment.
func RebuildShard(baseUrl string, auth types.Auth, name string, slot int) (types.PieceCore, []byte, error) {
	src, err := resolvePiece(baseUrl, auth, name)
	if err != nil {
		return src.pr.PieceCore, nil, err
	}
	pr := src.pr
	if slot < 0 || slot >= int(pr.Policy.N) {
		return pr.PieceCore, nil, fmt.Errorf("slot %d of a %d-slot piece", slot, pr.Policy.N)
	}
	k := int(pr.Policy.K)
	res := make([][]byte, pr.Policy.N)
	got := make([]int, 0, k)
	for i := range pr.Replicas {
		if i == slot {
			continue // the lost one
		}
		val, err := src.fetch(baseUrl, auth, i)
		if err != nil {
			logger.Debugf("piece %s slot %d: %v", name, i, err)
			continue
		}
		res[i] = val
		got = append(got, i)
		if len(got) == k {
			break
		}
	}
	if len(got) < k {
		return pr.PieceCore, nil, fmt.Errorf("piece %s: %d shards besides slot %d, %d needed", name, len(got), slot, k)
	}
	shard, err := reconstructShard(src, res, got, slot)
	return pr.PieceCore, shard, err
}

// RebuildShardChecked is RebuildShard from shards that agree on one codeword
// (DownloadPieceChecked's check): a store answering garbage is skipped. It
// needs at least K+1 shards.
func RebuildShardChecked(baseUrl string, auth types.Auth, name string, slot int) (types.PieceCore, []byte, error) {
	src, err := resolvePiece(baseUrl, auth, name)
	if err != nil {
		return src.pr.PieceCore, nil, err
	}
	if slot < 0 || slot >= int(src.pr.Policy.N) {
		return src.pr.PieceCore, nil, fmt.Errorf("slot %d of a %d-slot piece", slot, src.pr.Policy.N)
	}
	res, _, good, err := checkedShards(baseUrl, auth, src)
	if err != nil {
		return src.pr.PieceCore, nil, err
	}
	// a good shard of the slot itself is one the lost replica's store still
	// served; rebuild it from the others all the same
	others := make([]int, 0, len(good))
	for _, i := range good {
		if i != slot {
			others = append(others, i)
		}
	}
	if len(others) < int(src.pr.Policy.K) {
		return src.pr.PieceCore, nil, fmt.Errorf("piece %s: %d agreeing shards besides slot %d", name, len(others), slot)
	}
	shard, err := reconstructShard(src, res, others, slot)
	return src.pr.PieceCore, shard, err
}

// reconstructShard computes shard slot column by column from the shards in
// res at have (ascending, at least K; the first K are used).
func reconstructShard(src pieceSource, res [][]byte, have []int, slot int) ([]byte, error) {
	k := int(src.pr.Policy.K)
	rs, err := erasure.NewRS(int(src.pr.Policy.N), k)
	if err != nil {
		return nil, err
	}
	have = have[:k]
	re, err := rs.NewReconst(have)
	if err != nil {
		return nil, err
	}
	elems := src.shardLen / bls.PadSize
	out := make([]byte, 0, src.shardLen)
	col := make([][]byte, k)
	for e := 0; e < elems; e++ {
		for j, i := range have {
			col[j] = res[i][e*bls.PadSize : (e+1)*bls.PadSize]
		}
		v, err := re.Encode(col, []int{slot})
		if err != nil {
			return nil, err
		}
		out = append(out, v[0]...)
	}
	return out, nil
}

// GetWitness fetches piece name's encode witness (raw CBOR) from its stream
// (streamUrl). Unchecked: CheckWitness / VerifyOpening it before use.
func GetWitness(streamUrl, name string) ([]byte, error) {
	return Get(context.TODO(), v1URL(streamUrl, "/v1/pieces/"+url.PathEscape(name)+"/witness"))
}
