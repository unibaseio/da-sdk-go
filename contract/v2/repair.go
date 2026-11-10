package contract

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	etypes "github.com/ethereum/go-ethereum/core/types"
	com "github.com/unibaseio/da-sdk-go/contract/common"
	"github.com/unibaseio/da-sdk-go/lib/types"
)

// Replica repair (da/REPLICA_REPAIR_DESIGN.md): the slot of a replica whose
// store left is freed (Piece.freeLostSlot) and the shard stored again by
// another store, under the same name (Piece.repairReplica).

// SlotLost is a Piece SlotLost event: slot Slot of piece Piece, held by
// replica Replica of store Store (which left), was freed.
type SlotLost struct {
	Piece   uint64
	Slot    uint8
	Replica uint64
	Store   common.Address
}

// HandleSlotLost decodes a SlotLost log.
func (c *ContractManage) HandleSlotLost(elog etypes.Log, cabi abi.ABI) (SlotLost, error) {
	ev, ok := cabi.Events["SlotLost"]
	if !ok {
		return SlotLost{}, fmt.Errorf("no event 'SlotLost' in ABI")
	}
	if len(elog.Topics) != 2 {
		return SlotLost{}, fmt.Errorf("invalid log topic length")
	}
	ld, err := cabi.Unpack(ev.Name, elog.Data)
	if err != nil {
		return SlotLost{}, err
	}
	if len(ld) != 3 {
		return SlotLost{}, fmt.Errorf("invalid log data length")
	}
	return SlotLost{
		Piece:   elog.Topics[1].Big().Uint64(),
		Slot:    ld[0].(uint8),
		Replica: ld[1].(uint64),
		Store:   ld[2].(common.Address),
	}, nil
}

// RepairSupported reports whether Piece can free lost slots (it has
// lostGraceOf); false on an older Piece.
func (c *ContractManage) RepairSupported() (bool, error) {
	_, err := c.LostGraceOf()
	if err != nil {
		if isRevert(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// LostGraceOf is how many epochs a store must be out of service before its
// slots can be freed.
func (c *ContractManage) LostGraceOf() (uint64, error) {
	ctx, cancel := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancel()
	pi, err := c.NewPiece(ctx)
	if err != nil {
		return 0, err
	}
	return pi.LostGraceOf(&bind.CallOpts{From: com.Base, Context: ctx})
}

// ReplicaLost reports whether replica _ri was freed because its store left.
func (c *ContractManage) ReplicaLost(_ri uint64) (bool, error) {
	ctx, cancel := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancel()
	pi, err := c.NewPiece(ctx)
	if err != nil {
		return false, err
	}
	l, err := pi.Lost(&bind.CallOpts{From: com.Base, Context: ctx}, _ri)
	if err != nil && isRevert(err) {
		return false, nil
	}
	return l, err
}

// RepairReplica stores replica rc (slot rc.Index of piece rc.Piece) in place
// of a lost one: Piece.repairReplica frees the slot if it is still held by
// the replica of a store that left, then adds rc with its RSOne proof pf.
func (c *ContractManage) RepairReplica(rc types.ReplicaCore, pf []byte) error {
	rb, err := com.G1StringInSolidity(rc.Name)
	if err != nil {
		return err
	}
	pb, err := com.G1StringInSolidity(rc.Piece)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancel()
	pi, err := c.NewPiece(ctx)
	if err != nil {
		return err
	}
	_pi, err := pi.GetPIndex(&bind.CallOpts{From: c.From(), Context: ctx}, pb)
	if err != nil {
		return err
	}
	if _pi == 0 {
		return fmt.Errorf("%s is not on chain", rc.Piece)
	}
	com.Logger.Debug("repair replica: ", _pi, rc)
	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.RepairReplica(au, rb, _pi, rc.Index, pf)
	})
	if err != nil {
		return err
	}
	return c.CheckTx(tx.Hash())
}

// freedAtChunk bounds one freedAtOf call (each ordinal is two storage reads).
const freedAtChunk = 1024

// FreedAtOf is, for store a's replicas at ordinals ords, the epoch each one's
// slot was freed (0 = not freed). All zeros on a Piece from before it
// recorded freedAt.
func (c *ContractManage) FreedAtOf(a common.Address, ords []uint64) ([]uint64, error) {
	out := make([]uint64, 0, len(ords))
	ctx, cancel := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancel()
	pi, err := c.NewPiece(ctx)
	if err != nil {
		return nil, err
	}
	for i := 0; i < len(ords); i += freedAtChunk {
		j := min(i+freedAtChunk, len(ords))
		got, err := pi.FreedAtOf(&bind.CallOpts{From: com.Base, Context: ctx}, a, ords[i:j])
		if err != nil {
			if isRevert(err) {
				return make([]uint64, len(ords)), nil
			}
			return nil, err
		}
		if len(got) != j-i {
			return nil, fmt.Errorf("freedAtOf answered %d values for %d ordinals", len(got), j-i)
		}
		out = append(out, got...)
	}
	return out, nil
}

// LeafExpired is the epoch-proof rule for one sampled replica, the same as
// Piece.checkSReplica + EVerify.proveOne on chain: at epoch the replica
// counts as expired (its leaf is the generator) once its piece expired or,
// earlier, its slot was freed (freedAt, 0 = never).
func LeafExpired(epoch, expire, freedAt uint64) bool {
	if freedAt != 0 && freedAt < expire {
		expire = freedAt
	}
	return epoch >= expire
}
