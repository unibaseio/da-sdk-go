package contract

import (
	"context"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	etypes "github.com/ethereum/go-ethereum/core/types"
	com "github.com/unibaseio/da-sdk-go/contract/common"
)

// Epoch-proof challenges queue behind the running game of a (store, epoch)
// (EProof, audit 2026-10-13 EP-2): ChallengeKZG / ChallengeSum on a taken
// slot succeed and queue; the queued challenge opens (Challenge event, its
// challenger in getEProof) when the store wins the running game, and is
// refunded (RefundQueued) when the store loses one.

// EpochQueue is the queue of (_a, _ep): entries [head, length) wait. Both 0
// on an EProof from before the queue.
func (c *ContractManage) EpochQueue(_a common.Address, _ep uint64) (head, length uint64, err error) {
	ctx, cancel := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancel()
	ep, err := c.NewEProof(ctx)
	if err != nil {
		return 0, 0, err
	}
	q, err := ep.GetQueue(&bind.CallOpts{From: com.Base, Context: ctx}, _a, _ep)
	if err != nil {
		if isRevert(err) {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	return q.Head.Uint64(), q.Length.Uint64(), nil
}

// EpochQueuedBy reports whether entry pos of (_a, _ep)'s queue is still
// waiting and is who's.
func (c *ContractManage) EpochQueuedBy(_a common.Address, _ep, pos uint64, who common.Address) (bool, error) {
	head, length, err := c.EpochQueue(_a, _ep)
	if err != nil || pos < head || pos >= length {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancel()
	ep, err := c.NewEProof(ctx)
	if err != nil {
		return false, err
	}
	w, err := ep.GetQueued(&bind.CallOpts{From: com.Base, Context: ctx}, _a, _ep, new(big.Int).SetUint64(pos))
	if err != nil {
		return false, err
	}
	return w.Chaler == who, nil
}

// maxQueueScan bounds FindEpochQueued: an entry just queued is at the end.
const maxQueueScan = 64

// FindEpochQueued finds who's waiting entry in (_a, _ep)'s queue, looking
// back from the end (where a challenge just queued is) over at most
// maxQueueScan entries.
func (c *ContractManage) FindEpochQueued(_a common.Address, _ep uint64, who common.Address) (pos uint64, ok bool, err error) {
	head, length, err := c.EpochQueue(_a, _ep)
	if err != nil {
		return 0, false, err
	}
	for i := length; i > head && length-i < maxQueueScan; i-- {
		mine, err := c.EpochQueuedBy(_a, _ep, i-1, who)
		if err != nil {
			return 0, false, err
		}
		if mine {
			return i - 1, true, nil
		}
	}
	return 0, false, nil
}

// RefundQueued returns the bond of queued entry pos of (_a, _ep) to its
// challenger, once the store lost a game there.
func (c *ContractManage) RefundQueued(_a common.Address, _ep, pos uint64) error {
	ctx, cancel := context.WithTimeout(context.TODO(), time.Minute)
	defer cancel()
	ep, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return ep.RefundQueued(au, _a, _ep, new(big.Int).SetUint64(pos))
	})
}
