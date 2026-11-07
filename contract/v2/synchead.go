package contract

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/rpc"
	com "github.com/unibaseio/da-sdk-go/contract/common"
)

// Event sync reads only blocks a reorg cannot take back. Base Sepolia makes a
// block every 0.2s since 2026-10-21, so the old rule — wait 5 blocks past
// the head — waited one second, and a sequencer reorg could hand a node an
// event that never stood (or hide one that did).
//
// SYNC_CONFIRM picks the head an event sync may read up to:
//   - "safe" (default): the chain's safe block, whose data is posted to L1
//     (Base: ~3 min behind on Sepolia, ~40 s on mainnet);
//   - "finalized": L1-finalized (~20 min behind);
//   - "latest": the head itself;
//   - a number n: n blocks behind the head.
// An RPC that does not know the safe/finalized tags, or answers genesis for
// them (anvil), falls back to the head less legacyConfirm blocks (warned once).

const legacyConfirm = 5

var syncHeadWarn sync.Once

// syncConfirm parses SYNC_CONFIRM: a block tag, or a depth (tag "" then).
func syncConfirm(v string) (tag rpc.BlockNumber, depth uint64, err error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "", "safe":
		return rpc.SafeBlockNumber, 0, nil
	case "finalized":
		return rpc.FinalizedBlockNumber, 0, nil
	case "latest":
		return rpc.LatestBlockNumber, 0, nil
	}
	n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("SYNC_CONFIRM %q: want safe, finalized, latest or a block count", v)
	}
	return rpc.LatestBlockNumber, n, nil
}

// SyncHead is the newest block an event sync may read (see SYNC_CONFIRM).
func (c *ContractManage) SyncHead(ctx context.Context) (uint64, error) {
	tag, depth, err := syncConfirm(os.Getenv("SYNC_CONFIRM"))
	if err != nil {
		return 0, err
	}
	if tag == rpc.LatestBlockNumber {
		n, err := c.FilterBlockNumber(ctx)
		if err != nil || n < depth {
			return 0, err
		}
		return n - depth, nil
	}
	ctx, cancel := ensureDeadline(ctx, filterTimeout())
	defer cancel()
	cl, err := c.FilterClient(ctx)
	if err != nil {
		c.rotateFilterRPC()
		return 0, err
	}
	h, err := cl.HeaderByNumber(ctx, big.NewInt(int64(tag)))
	if err == nil && h != nil && h.Number != nil && h.Number.Sign() > 0 {
		return h.Number.Uint64(), nil
	}
	// block 0 for the tag: a node that does not track it (anvil without an
	// L1); following it would stop the sync at genesis
	if err == nil {
		err = fmt.Errorf("the %s block is genesis", tag)
	}
	if !isTagUnsupported(err) {
		c.rotateFilterRPC()
		return 0, err
	}
	syncHeadWarn.Do(func() {
		com.Logger.Warnf("the filter RPC does not serve the %s block (%v): syncing to the head less %d blocks — reorgs are not covered", tag, err, legacyConfirm)
	})
	n, err := c.FilterBlockNumber(ctx)
	if err != nil || n < legacyConfirm {
		return 0, err
	}
	return n - legacyConfirm, nil
}

// isTagUnsupported: the RPC answered, but does not know the block tag (an
// RPC failure is not this).
func isTagUnsupported(err error) bool {
	var de rpc.Error
	if errors.As(err, &de) {
		return true // a JSON-RPC error answer, not a transport failure
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "invalid block") || strings.Contains(s, "not supported") || strings.Contains(s, "unknown block") || strings.Contains(s, "is genesis")
}
