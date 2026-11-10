package types

import "github.com/ethereum/go-ethereum/common"

// RepairSlot is a slot of an active piece held by a replica whose store is
// no longer active: a lost replica a store may store again
// (da/REPLICA_REPAIR_DESIGN.md). Listed by the gateway as an index; a store
// checks every field on chain before acting.
type RepairSlot struct {
	Piece         string         `json:"piece"`
	PieceSerial   uint64         `json:"pieceSerial"`
	Slot          uint8          `json:"slot"`
	Replica       string         `json:"replica"`
	ReplicaSerial uint64         `json:"replicaSerial"`
	Store         common.Address `json:"store"` // the store that left
	N             uint8          `json:"n"`
	K             uint8          `json:"k"`
	Size          int64          `json:"size"`
	Expire        uint64         `json:"expire"`
	Streamer      common.Address `json:"streamer"`
	Live          int            `json:"live"` // replicas of the piece on active stores
}
