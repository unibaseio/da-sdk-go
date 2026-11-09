package contract

import (
	"context"
	"fmt"
	"math/big"
	"time"
)

// MeasureBlockTime is the chain's mean block time over its last span blocks,
// from the head's and an older block's timestamps. Block times change (Base
// Sepolia went from 2 s to 0.2 s on 2026-10-21): a configured value goes
// stale, a measured one follows.
func (c *ContractManage) MeasureBlockTime(span uint64) (time.Duration, error) {
	if span == 0 {
		return 0, fmt.Errorf("span 0")
	}
	ctx, cancel := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancel()
	cl, err := c.Client(ctx)
	if err != nil {
		return 0, err
	}
	head, err := cl.HeaderByNumber(ctx, nil)
	if err != nil {
		return 0, err
	}
	n := head.Number.Uint64()
	if n < span {
		span = n
	}
	if span == 0 {
		return 0, fmt.Errorf("chain at genesis")
	}
	old, err := cl.HeaderByNumber(ctx, new(big.Int).SetUint64(n-span))
	if err != nil {
		return 0, err
	}
	if head.Time <= old.Time {
		return 0, fmt.Errorf("blocks %d..%d share a timestamp", n-span, n)
	}
	return time.Duration(head.Time-old.Time) * time.Second / time.Duration(span), nil
}
