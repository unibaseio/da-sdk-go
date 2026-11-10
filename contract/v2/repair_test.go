package contract

import (
	"math/big"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	etypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/unibaseio/da-sdk-go/contract/v2/go/piece"
)

func TestHandleSlotLost(t *testing.T) {
	cabi, err := abi.JSON(strings.NewReader(piece.PieceABI))
	if err != nil {
		t.Fatal(err)
	}
	ev := cabi.Events["SlotLost"]
	store := common.HexToAddress("0x5")
	data, err := ev.Inputs.NonIndexed().Pack(uint8(3), uint64(42), store)
	if err != nil {
		t.Fatal(err)
	}
	lg := etypes.Log{Topics: []common.Hash{ev.ID, common.BigToHash(big.NewInt(7))}, Data: data}
	got, err := (&ContractManage{}).HandleSlotLost(lg, cabi)
	if err != nil {
		t.Fatal(err)
	}
	if got != (SlotLost{Piece: 7, Slot: 3, Replica: 42, Store: store}) {
		t.Fatalf("decoded %+v", got)
	}
}

func TestLeafExpired(t *testing.T) {
	for _, c := range []struct {
		epoch, expire, freed uint64
		want                 bool
	}{
		{10, 20, 0, false}, {20, 20, 0, true}, {25, 20, 0, true},
		{10, 20, 12, false}, {12, 20, 12, true}, {15, 20, 12, true},
		{21, 20, 30, true}, {19, 20, 30, false},
	} {
		if got := LeafExpired(c.epoch, c.expire, c.freed); got != c.want {
			t.Errorf("epoch %d expire %d freed %d: %v, want %v", c.epoch, c.expire, c.freed, got, c.want)
		}
	}
}
