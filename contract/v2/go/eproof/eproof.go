// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package eproof

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// IEProofInitParams is an auto generated low-level Go binding around an user-defined struct.
type IEProofInitParams struct {
	Epoch           common.Address
	Node            common.Address
	Piece           common.Address
	Token           common.Address
	Everify         common.Address
	Base            common.Address
	ChallengeWindow uint64
	MinProveTime    *big.Int
}

// IEProofProofInfo is an auto generated low-level Go binding around an user-defined struct.
type IEProofProofInfo struct {
	Fake      bool
	Submit    bool
	Chaler    common.Address
	ChalTime  *big.Int
	ProveTime *big.Int
}

// IEProofWaiting is an auto generated low-level Go binding around an user-defined struct.
type IEProofWaiting struct {
	Chaler common.Address
	Sum    bool
	Pen    *big.Int
	Bond   *big.Int
}

// EProofMetaData contains all meta data concerning the EProof contract.
var EProofMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DEFAULT_ADMIN_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"GOVERNOR_ROLE\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"UPGRADE_INTERFACE_VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"VERSION\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"base\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"basePenalty\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"chalCom\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_qIndex\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"chalKZG\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"chalOne\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_qIndex\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"challenge\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_sum\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"challengeWindow\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"check\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"epoch\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIEpoch\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"everify\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIEVerify\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getClock\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"moveAt\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"blocks\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"secs\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getEProof\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structIEProof.ProofInfo\",\"components\":[{\"name\":\"fake\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"submit\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"chaler\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"chalTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"proveTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getQueue\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"head\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"length\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getQueued\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_pos\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structIEProof.Waiting\",\"components\":[{\"name\":\"chaler\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"sum\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"pen\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"bond\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getRoleAdmin\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getStat\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"grantRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"hasRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"params\",\"type\":\"tuple\",\"internalType\":\"structIEProof.InitParams\",\"components\":[{\"name\":\"epoch\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"node\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"piece\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"everify\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"base\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"challengeWindow\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"minProveTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"initialOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"livenessPenalty\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"migrateV2_1\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"migrateV2_2\",\"inputs\":[{\"name\":\"_pool\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_bps\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"minProveSeconds\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"minProveTime\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"node\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractINode\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"piece\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIPiece\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"proveCom\",\"inputs\":[{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_com\",\"type\":\"bytes[]\",\"internalType\":\"bytes[]\"},{\"name\":\"_ver\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"_proof\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"proveKZG\",\"inputs\":[{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_wroot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"_ver\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"_proof\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"proveOne\",\"inputs\":[{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_com\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"_ver\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"_proof\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"proxiableUUID\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"refundQueued\",\"inputs\":[{\"name\":\"_a\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_pos\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"callerConfirmation\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revokeRole\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setBasePenalty\",\"inputs\":[{\"name\":\"_p\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setChallengeWindow\",\"inputs\":[{\"name\":\"_w\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setLivenessPenalty\",\"inputs\":[{\"name\":\"_p\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMinProveSeconds\",\"inputs\":[{\"name\":\"_s\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMinProveTime\",\"inputs\":[{\"name\":\"_t\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setSubmitGrace\",\"inputs\":[{\"name\":\"_g\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setValidatorPool\",\"inputs\":[{\"name\":\"_p\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setWinnerShareBps\",\"inputs\":[{\"name\":\"_bps\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"submit\",\"inputs\":[{\"name\":\"_ep\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"_com\",\"type\":\"bytes\",\"internalType\":\"bytes\"},{\"name\":\"_proof\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"submitGrace\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"supportsInterface\",\"inputs\":[{\"name\":\"interfaceId\",\"type\":\"bytes4\",\"internalType\":\"bytes4\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"token\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractIERC20\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"upgradeToAndCall\",\"inputs\":[{\"name\":\"newImplementation\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"validatorPool\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"winnerShareBps\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"Challenge\",\"inputs\":[{\"name\":\"_s\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"_round\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"},{\"name\":\"_qi\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ChallengeWindowUpdated\",\"inputs\":[{\"name\":\"newWindow\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Fake\",\"inputs\":[{\"name\":\"_s\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"LivenessPenaltyUpdated\",\"inputs\":[{\"name\":\"_p\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"MinProveSecondsUpdated\",\"inputs\":[{\"name\":\"_s\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Prove\",\"inputs\":[{\"name\":\"_s\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"_round\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"uint8\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"QueueRefund\",\"inputs\":[{\"name\":\"_s\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"_chaler\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_pos\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Queued\",\"inputs\":[{\"name\":\"_s\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"_chaler\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_sum\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"},{\"name\":\"_pos\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleAdminChanged\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"previousAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"newAdminRole\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleGranted\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RoleRevoked\",\"inputs\":[{\"name\":\"role\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"bytes32\"},{\"name\":\"account\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"sender\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetBasePenalty\",\"inputs\":[{\"name\":\"_old\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"_new\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Submit\",\"inputs\":[{\"name\":\"_s\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SubmitGraceUpdated\",\"inputs\":[{\"name\":\"_g\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SubmitV2\",\"inputs\":[{\"name\":\"_s\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"_e\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"},{\"name\":\"_com\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"},{\"name\":\"_proof\",\"type\":\"bytes\",\"indexed\":false,\"internalType\":\"bytes\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Upgraded\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"AccessControlBadConfirmation\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"AccessControlUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"neededRole\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"AddressEmptyCode\",\"inputs\":[{\"name\":\"target\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967InvalidImplementation\",\"inputs\":[{\"name\":\"implementation\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"ERC1967NonPayable\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FailedCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SafeERC20FailedOperation\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"UUPSUnauthorizedCallContext\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"UUPSUnsupportedProxiableUUID\",\"inputs\":[{\"name\":\"slot\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}]",
	Bin: "0x60a08060405234620000d157306080527ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a009081549060ff8260401c16620000c257506001600160401b036002600160401b0319828216016200007c575b6040516158959081620000d682396080518181816120d801526122fe0152f35b6001600160401b031990911681179091556040519081527fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d290602090a15f80806200005c565b63f92ee8a960e01b8152600490fd5b5f80fdfe6080604081815260049182361015610015575f80fd5b5f925f3560e01c91826301ffc9a714612a59575081630bd26cb514612a3b578163248a9ca314612a05578163266d12cb146128fd5781632f2ff15d146128b7578163347631d91461261b57816336568abe146125d7578163449f1ec51461251b57816349627b74146124a55781634f1ef286146122bf5781635001f3b5146122975781635158bfe7146121e157816351cdc4bc1461213c57816352d1902d146120c55781635712e98c146120a7578163583c2d151461203b5781635a9b427d14611ff35781635eb24b6714611fca5781636288e8a314611f3b57816362b26a7214611f145781636835288f14611ef65781637579597d14611dde5781637958bd9714611d9e5781637ecaca9814611d73578163810ed38014611d4c578163861a141214611d255781638ad65a7914611bdd578163900cf0cf14611bb557816391d1485414611b6557816395ad21dc14611b3e578163a217fddf14611b24578163a65e763414611ad6578163a6af81901461189d578163ac9380d61461187e578163ad3cb1cc14611839578163b0ddb0bd1461152c578163b54753b814611390578163bd42f4c214611143578163ccc5749014611108578163d4c6d1de146110df578163d547741f14611093578163d70754ec1461106a578163d9a65baf14610d1d578163da75c01e14610b43578163dd48931514610ac9578163df6387fa14610a74578163e70b775e14610577578163eb768aeb146104e4578163f1999e06146102ef57508063fb69ff1d146102d1578063fc0c546a146102a95763ffa1ad741461025e575f80fd5b346102a557816003193601126102a55780516102a19161027d82612b7b565b60058252640322e302e360dc1b602083015251918291602083526020830190612c67565b0390f35b5080fd5b50346102a557816003193601126102a55760025490516001600160a01b039091168152602090f35b50346102a557816003193601126102a5576020906014549051908152f35b919050346104e057600319916080368401126104995761030d612aed565b926001600160401b03906024358281116104dc5761032e9036908501612bb7565b610336612c8c565b9160643593888186116104d95788966103fd899661035a6103e89936908501612bb7565b6103648b3361498c565b3385526103ad6020809c819b60098352808920998216998a5f5283526001815f200154338a5260098452818a208b5f5284526002825f2001541092836104ae575b505050613c07565b60018060a01b038454169660ff8d519b8c9a8b998a98639b07408760e01b8a5233908a0152602489015260a0604489015260a4880190612c67565b93166064860152848303016084850152612c67565b03925af19182156104a4578592610456575b5050610450905f805160206158008339815191529261042e8533614b5f565b516001600160401b03909416845260ff16602084015233929081906040820190565b0390a280f35b90809250813d831161049d575b61046d8183612b96565b81010312610499575f805160206158008339815191529161049061045092613c3f565b9181935061040f565b8380fd5b503d610463565b83513d87823e3d90fd5b6104d19350906009600192338c52528d818b20908c5f52525f200154903361513c565b8e8e8c6103a5565b80fd5b8680fd5b8280fd5b5050346102a55760608161055161054b6001600160401b0360809661050836612c0c565b93919890928089835161051a81612b2a565b8281528260208201528285820152015260018060a01b03809a16815260156020522091165f52602052835f20613b71565b50613b9e565b908051938251168452602082015115156020850152808201519084015201516060820152f35b9050346104e05760603660031901126104e057610592612aed565b906024928335916001600160401b03928381116104dc576105b69036908301612bb7565b9060448035858111610a70576105cf9036908401612bb7565b966060845103610a45576001546001600160a01b03908a908216803b156102a557818091878a518094819363919840ad60e01b83525af18015610a3b57610a23575b505080600154169786518099639fa6a6e360e01b8252818760209c8d935afa908115610a19579089918d916109dd575b508161064c84612cf2565b911691829116111590816109ba575b501561099057338b5260098952868b2097811697885f52895260ff875f205460081c1661096157908a9181835416803b1561049957838091868b518094819363315cc01960e11b8352338d8401525af18015610957578b9291859161093e575b505489516318198ad760e01b8152338982019081526001600160401b039390931660208401529485928390036040019183919086165af19182156108fc57849188918d94610906575b50610710841515613c4d565b600354168151928380926361e728b160e01b8252338a8301526001888301525afa9081156108fc578b908c926108bc575b50156108905710610860575050507fde4d423951c4e24c416add657ed7786363fb87568b34c74b2d2d21d5ea54524393929161085161045092338952600a8652828920855f528652825f206107d6896107f68987518181885197828a01986107aa81848c612c46565b8201908152030190209460ff199560018782541617905588519384918383019687918a51928391612c46565b82016107ea82518093868085019101612c46565b01038084520182612b96565b519020338b52600b8852848b20875f528852845f20908b5287526001848b209182541617905533895260098652828920855f528652825f2061010061ff00198254161790556060835196879687528601526060850190612c67565b90838203908401523395612c67565b845162461bcd60e51b8152928301879052600c908301526b696e73756620706c6564676560a01b90820152606490fd5b865162461bcd60e51b81528086018a905260088185015267696e76206e6f646560c01b81860152606490fd5b809250888092503d83116108f5575b6108d58183612b96565b810103126108f157886108e782612fd3565b910151905f610741565b8a80fd5b503d6108cb565b87513d8d823e3d90fd5b92509250508881813d8311610937575b6109208183612b96565b810103126109335786849151925f610704565b5f80fd5b503d610916565b61094a91929350612b03565b6104e0578990835f6106bb565b89513d86823e3d90fd5b865162461bcd60e51b81528086018a9052600b818501526a1c1c9bdbd988195e1a5cdd60aa1b81860152606490fd5b865162461bcd60e51b81528086018a9052600681850152650696e762065760d41b81860152606490fd5b9050886109d46109c984612cf2565b826013541690612d0a565b1610155f61065b565b8092508b8092503d8311610a12575b6109f68183612b96565b81010312610a0e57610a088991612fed565b5f610641565b8b80fd5b503d6109ec565b88513d8e823e3d90fd5b610a2c90612b03565b610a3757895f610611565b8980fd5b88513d84823e3d90fd5b60649291600766696e7620636f6d60c81b92602088519562461bcd60e51b8752860152840152820152fd5b8880fd5b5050346102a557806003193601126102a5576020916001600160401b0382610a9a612aab565b92610aa3612ad7565b9360018060a01b03168152600986522091165f52825260ff815f20541690519015158152f35b9050346104e05760203660031901126104e057803591610ae7613c85565b61012c83101580610b36575b15610b0057505060065580f35b906020606492519162461bcd60e51b8352820152601060248201526f70726f76652074696d652072616e676560801b6044820152fd5b50621e8480831115610af3565b839150346102a557602090816003193601126104e057610b61612aed565b90610b6a613c85565b6001600160401b038092169160028310610ce75780610b8c8160135416612cc6565b168310610caf576003546001600160a01b031680151580610ca5575b610bed575b5050507fce2286f32dc51807a90ea28a2b1dfa1452124f7a449e22648bb03300c50791919293816001600160401b0319600854161760085551908152a180f35b848391885192838092630d48571f60e31b82525afa908115610c9b578691610c62575b50168211610c1f578080610bad565b845162461bcd60e51b8152908101839052601760248201527f77696e646f772061626f7665206e6f64652064656c61790000000000000000006044820152606490fd5b90508481813d8311610c94575b610c798183612b96565b81010312610c9057610c8a90612fed565b87610c10565b8580fd5b503d610c6f565b87513d88823e3d90fd5b50803b1515610ba8565b855162461bcd60e51b8152808301859052601260248201527177696e646f772062656c6f7720677261636560701b6044820152606490fd5b855162461bcd60e51b8152808301859052601060248201526f1dda5b991bddc81d1bdbc81cdb585b1b60821b6044820152606490fd5b8383346102a55760803660031901126102a557610d38612aed565b602491823594610d46612c8c565b956001600160401b0391606435838111610f1757610d679036908301612bb7565b97610d72863361498c565b338852602093600b85528589209781881698895f528652865f20858b52865260ff878b2054161561104057338a5260098652868a20895f528652610dbd6001885f2001541515612f9d565b338a5260098652868a20895f528652610de5610de06001895f2001548a3361513c565b613c07565b338a5260098652868a20895f5286526001875f200154338b5260098752878b208a5f5287526002885f200154101561100d57835487516358f5336f60e11b8152338187019081526001600160401b038b1660208201526001600160a01b0390921693909160c090839081906040010381875afa918215611003578c92610f4b575b50506060015160ff16610f1b57899a829a9798999a3b15610f17578794610ec3869260ff8e978d519a8b998a988997632a49bdaf60e01b89523390890152870152604486015216606484015260a0608484015260a4830190612c67565b03925af18015610f0d57610ef9575b50610eeb5f805160206158008339815191529433614b5f565b82519485528401523392a280f35b610f038391612b03565b6102a55786610ed2565b84513d85823e3d90fd5b8780fd5b83600c606492888a519362461bcd60e51b85528401528201526b6e6f74206b7a672067616d6560a01b6044820152fd5b90915060c0813d60c011610ffb575b81610f6760c09383612b96565b81010312610a0e5788519160c0830190811183821017610fe95791610fde60a060609360ff958d52610f9881612fed565b8452610fa58c8201612fed565b8c850152610fb48d8201613c3f565b8d850152610fc3858201613c3f565b85850152610fd360808201612fed565b608085015201613c3f565b60a082015291610e66565b83604188634e487b7160e01b5f52525ffd5b3d9150610f5a565b89513d8e823e3d90fd5b83600f606492888a519362461bcd60e51b85528401528201526e3737ba10383937bb32b9103a3ab93760891b6044820152fd5b836006606492888a519362461bcd60e51b8552840152820152651b9bc81dda5d60d21b6044820152fd5b5050346102a557816003193601126102a55760035490516001600160a01b039091168152602090f35b919050346104e057806003193601126104e0576110db91356110d660016110b8612ac1565b938387525f8051602061584083398151915260205286200154613cfe565b613f0c565b5080f35b5050346102a557816003193601126102a557600f5490516001600160a01b039091168152602090f35b5050346102a557816003193601126102a557602090517f7935bd0ae54bc31f548c14dba4d37c5c64b3f8ca900cb468fb8abd54d5894f558152f35b919050346104e05760603660031901126104e05761115f612aab565b91611168612ad7565b611170612c8c565b9261117b828661498c565b60018060a01b039283861695868852600994602095808752848a206001600160401b03871690815f52885282865f205460101c16330361135f57898b52818852858b20815f5288526002865f2001548a8c52828952868c20825f5289526001875f2001541080611335575b6111ef90613c07565b898b52818852858b20815f528852436001875f2001555f19430191438311611322578a8c528852858b205f9182528852859020600201558692869286928b906112388584614b22565b83548851635ea17a6160e11b81526001600160a01b039094169484019485526001600160401b03909516602085015260ff909616604084015290948593169183919082906060015b03925af19384156113185787946112cc575b5050516001600160401b03909116815260ff9182166020820152911660408201525f80516020615820833981519152908060608101610450565b9080929450813d8311611311575b6112e48183612b96565b81010312610c90575f805160206158208339815191529361130761045092613c3f565b9391819550611292565b503d6112da565b82513d89823e3d90fd5b634e487b7160e01b8c526011865260248cfd5b50898b52818852858b20815f5288526111ef6113586002885f200154898761513c565b90506111e6565b855162461bcd60e51b8152808601899052600b60248201526a696e76206368616c4f6e6560a81b6044820152606490fd5b919050346104e05760603660031901126104e0576113ac612aab565b916113b5612ad7565b6113bd612c8c565b926113c8828661498c565b60018060a01b039283861695868852600994602095808752848a206001600160401b03871690815f52885282865f205460101c1633036114fb57898b52818852858b20815f5288526002865f2001548a8c52828952868c20825f5289526001875f20015410806114d1575b61143c90613c07565b898b52818852858b20815f528852436001875f2001555f19430191438311611322578a8c528852858b205f9182528852859020600201558692869286928b906114858584614b22565b835488516316a8ea7760e31b81526001600160a01b039094169484019485526001600160401b03909516602085015260ff90961660408401529094859316918391908290606001611280565b50898b52818852858b20815f52885261143c6114f46002885f200154898761513c565b9050611433565b855162461bcd60e51b8152808601899052600b60248201526a696e76206368616c436f6d60a81b6044820152606490fd5b919050346104e057600319916080368401126104995761154a612aed565b926024908135926001600160401b0391828511610f175736602386011215610f17578482013590838211611827578160051b9260209688519361158f89870186612b96565b84528784018781968301019136831161182357888101915b8383106117f95750505050896115bb612c8c565b91606435948786116104e05761162d8b938b6115db8f9936908701612bb7565b986115e6813361498c565b338352600982528683209b81169b8c5f5282526001968c6001825f20015433865260098552828620825f5285526002835f2001541093846117cd575b505050509050613c07565b5f1943014381116117bb5791889997949196936116808f97948f908f908f9d8e338d5260098152838d20915f52526001825f200155338a5260098d528d818b20905f528d52600243915f20015533614b22565b60018060a01b03825416978d519b8c9a63a582725760e01b8c5260a48c019433908d01528b015260a060448b01525180925260c489019160c48160051b8b0101969288905b82821061178257505050505092869493926116f29260ff8795166064860152848303016084850152612c67565b03925af19182156104a4578592611738575b505090516001600160401b03909216825260ff16602082015233905f80516020615800833981519152908060408101610450565b90809250813d831161177b575b61174f8183612b96565b81010312610499575f805160206158008339815191529161177261045092613c3f565b91819350611704565b503d611745565b939a8c9296995083979a9c9195986117a49160c3199082030186528c51612c67565b9a0192019201938e96938c9a98958c9a97946116c5565b634e487b7160e01b8e5260118352898efd5b6001939450826117ee963381526009835220915f52525f200154903361513c565b8e908e8e8c8f611622565b823589811161181f578b9161181483928d3691870101612bb7565b8152019201916115a7565b8e80fd5b8c80fd5b634e487b7160e01b8952604183528489fd5b5050346102a557816003193601126102a55780516102a19161185a82612b7b565b60058252640352e302e360dc1b602083015251918291602083526020830190612c67565b5050346102a557816003193601126102a557602090600e549051908152f35b838334610933576118ad36612c0c565b91929060018060a01b039283851693845f52602095600987526001600160401b03855f20941693845f52875260ff855f20541615611aa857855f5260168752845f20845f528752845f205483101580611a8d575b15611a6057855f5260158752845f20845f52875261192461054b84875f20613b71565b98828a511615611a3257865f5260158852855f20855f52885261195261194c85885f20613b71565b90613bde565b8260035416868b015190803b15610933578751637eee288d60e01b81526001600160a01b0390941692840192835260208301919091525f9183919082908490829060400103925af18015611a28576119f1575b507f21a737a14d136a14d054800d70bb1e7ba2e21acf81cb21da436627473b7963fc949596976119e28260025416838351166060840151916150be565b5116958351928352820152a380f35b7f21a737a14d136a14d054800d70bb1e7ba2e21acf81cb21da436627473b7963fc95969750611a1f90612b03565b5f9695946119a5565b85513d5f823e3d90fd5b855162461bcd60e51b815290810188905260086024820152671c99599d5b99195960c21b6044820152606490fd5b845162461bcd60e51b8152808a018890526007602482015266696e7620706f7360c81b6044820152606490fd5b50855f5260158752845f20845f528752845f20548310611901565b845162461bcd60e51b8152808a0188905260086024820152676e6f742066616b6560c01b6044820152606490fd5b8234610933578060031936011261093357606090611b03611af5612aab565b611afd612ad7565b90613b01565b83929351936001600160401b03928380921686521660208501521690820152f35b8234610933575f36600319011261093357602090515f8152f35b8234610933575f366003190112610933575f5490516001600160a01b039091168152602090f35b8234610933578060031936011261093357602091611b81612ac1565b90355f525f805160206158408339815191528352815f209060018060a01b03165f52825260ff815f20541690519015158152f35b8234610933575f3660031901126109335760015490516001600160a01b039091168152602090f35b82346109335760208060031936011261093357823592611bfb613c85565b8315611cf557600354835163d3748dc360e01b8152600183820152908390829060249082906001600160a01b03165afa908115611ceb579085915f91611cba575b5010611c795750907f5a4f7713dccfa98812f9ad635126174f037d6138f8d0cb25c7318a43bccd83b89183600754918351928352820152a1600755005b915162461bcd60e51b815291820152601960248201527f70656e616c74792065786365656473206d696e207374616b65000000000000006044820152606490fd5b809250848092503d8311611ce4575b611cd38183612b96565b810103126109335784905186611c3c565b503d611cc9565b84513d5f823e3d90fd5b915162461bcd60e51b815291820152600c60248201526b7a65726f2070656e616c747960a01b6044820152606490fd5b8234610933575f366003190112610933576020906001600160401b03600854169051908152f35b8234610933575f366003190112610933576020906001600160401b03601354169051908152f35b82346109335736600319011261093357611d9c611d8e612aab565b611d96612ad7565b906135fe565b005b346109335760203660031901126109335735611db8613c85565b61138881101580611dd2575b611dcd906135c6565b600e55005b50612710811115611dc4565b8234610933578060031936011261093357611df7612aab565b9160243592611e04613c85565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a009384549260ff84861c168015611ee2575b611ed4577fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d260208688600388888861138881101580611ec8575b611e79906135c6565b600e556001600160a01b0390808216611ec3575080600554165b166bffffffffffffffffffffffff60a01b600f541617600f5568ffffffffffffffffff19161790555160038152a1005b611e93565b50612710811115611e70565b845163f92ee8a960e01b8152fd5b5060036001600160401b0385161015611e36565b8234610933575f366003190112610933576020906011549051908152f35b8234610933575f36600319011261093357905490516001600160a01b039091168152602090f35b90503461093357602036600319011261093357803590611f59613c85565b6007548211611f92577f593febc286f126feba9d8b93c56222e332843cbd3d524de87d7866e4531404a5602083858160145551908152a1005b606490602084519162461bcd60e51b8352820152601260248201527161626f766520626173652070656e616c747960701b6044820152fd5b82346109335736600319011261093357611d9c611fe5612aab565b611fed612ad7565b9061300e565b346109335760603660031901126109335761200c612aab565b612014612ad7565b6044356001600160401b03811161093357611d9c9361203591369101612bb7565b91612d5d565b8234610933578060031936011261093357612054612aab565b61205c612ad7565b9060018060a01b031690815f5260166020526001600160401b03835f20911690815f52602052825f2054915f526015602052825f20905f52602052815f205482519182526020820152f35b8234610933575f366003190112610933576020906007549051908152f35b8234610933575f366003190112610933577f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316300361212f57602090517f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc8152f35b5163703e46dd60e11b8152fd5b9050346109335760203660031901126109335780359061215a613c85565b610708821015806121d4575b1561219b577f77de373e1d75f5e9a3b6524bbf31e465d4c8a74ef8662fd0169ecab84542fb8d602083858160115551908152a1005b606490602084519162461bcd60e51b8352820152601360248201527270726f7665207365636f6e64732072616e676560681b6044820152fd5b5062093a80821115612166565b8234610933575f366003190112610933576121fa613c85565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a009182549060ff82841c168015612283575b612275577fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d260208486600286600754600d5568ffffffffffffffffff19161790555160028152a1005b825163f92ee8a960e01b8152fd5b5060026001600160401b038316101561222c565b8234610933575f3660031901126109335760055490516001600160a01b039091168152602090f35b905081600319360112610933576122d4612aab565b916024356001600160401b038111610933576122f39036908401612bb7565b906001600160a01b037f00000000000000000000000000000000000000000000000000000000000000008116308114908115612477575b5061246757612337613c85565b8416918151946352d1902d60e01b86526020868681875afa5f9681612433575b5061237357505051634c9c8ce360e01b81529182015260249150fd5b838593877f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc9081810361241d5750833b156124065780546001600160a01b0319168317905551907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b5f80a28251156123f05750611d9c925061576e565b915050346123fa57005b63b398979f60e01b8152fd5b8151634c9c8ce360e01b8152808701849052602490fd5b86602491845191632a87526960e21b8352820152fd5b9096506020813d60201161245f575b8161244f60209383612b96565b8101031261093357519587612357565b3d9150612442565b815163703e46dd60e11b81528490fd5b9050817f360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc541614158661232a565b905034610933576020366003190112610933576124c0612aab565b6124c8613c85565b6001600160a01b03169182156124ec57600f80546001600160a01b03191684179055005b906020606492519162461bcd60e51b835282015260096024820152683d32b9379030b2323960b91b6044820152fd5b90503461093357602036600319011261093357612536612aed565b61253e613c85565b61254781612cc6565b916001600160401b039283806008541691161161259f577f4a42c1434dfd3a44b0fa036e82bd76be8026bac654ddbfa9b329247e5dfb85a160208585851690816001600160401b0319601354161760135551908152a1005b606490602085519162461bcd60e51b8352820152601260248201527167726163652061626f76652077696e646f7760701b6044820152fd5b82346109335780600319360112610933576125f0612ac1565b90336001600160a01b0383160361260c5750611d9c9135613f0c565b5163334bd91960e11b81529050fd5b82346109335736600319016101208112610933576101008091126109335781516001600160401b03918101828111828210176128a457835261265b612aab565b8152612665612ac1565b60208201908152936001600160a01b0392604435908482168203610933578584019182526064359480861686036109335760608501958652608435928184168403610933576080860193845260a4359082821682036109335760a0870191825260c4359284841684036109335760c0880193845260e088019260e435845261010435978289168903610933578b977ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a009b60ff8d54809b1c16159b8c8a8c168015918261289c575b506001149081612892575b159081612889575b50612879578c8f8f6001600160401b03199d8e8116600117825560ff9361285a575b5054901c161561284a576128069c9d9e9f868094938180809551169a6bffffffffffffffffffffffff60a01b9b8c600154161760015551168a5f5416175f5551168860025416176002555116866003541617600355511684825416179055511691828260055416176005555160065569021e19e0c9bab2400000600755611f40600e55600f541617600f55511690600854161760085561280081613d2c565b50613dc9565b5061280d57005b805468ff00000000000000001916905551600181527fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d290602090a1005b8e51631afcd79f60e31b81528490fd5b68ffffffffffffffffff1916680100000000000000011781555f612761565b8e5163f92ee8a960e01b81528490fd5b9050155f61273f565b303b159150612737565b91508e61272c565b604185634e487b7160e01b5f525260245ffd5b8234610933578060031936011261093357611d9c91356128f860016128da612ac1565b93835f525f805160206158408339815191526020525f200154613cfe565b613e89565b823461093357806003193601126109335760a090612919612aab565b612921612ad7565b9061292a612c9c565b50612933612c9c565b92600180861b0380921691825f52602093600985526001600160401b03835f20911690815f52855260ff835f20541615158652835f5260098552825f20815f52855260ff835f205460081c16948087019515158652845f5260098152835f20825f52815282845f205460101c1691848801928352855f5260098252845f20815f5282526001855f20015495606089019687525f5260098252845f20905f5281526002845f2001549560808801968752845197511515885251151590870152511690840152516060830152516080820152f35b823461093357602036600319011261093357602091355f525f8051602061584083398151915282526001815f2001549051908152f35b8234610933575f366003190112610933576020906006549051908152f35b903461093357602036600319011261093357359063ffffffff60e01b821680920361093357602091637965db0b60e01b8114908115612a9a575b5015158152f35b6301ffc9a760e01b14905083612a93565b600435906001600160a01b038216820361093357565b602435906001600160a01b038216820361093357565b602435906001600160401b038216820361093357565b600435906001600160401b038216820361093357565b6001600160401b038111612b1657604052565b634e487b7160e01b5f52604160045260245ffd5b608081019081106001600160401b03821117612b1657604052565b60a081019081106001600160401b03821117612b1657604052565b606081019081106001600160401b03821117612b1657604052565b604081019081106001600160401b03821117612b1657604052565b90601f801991011681019081106001600160401b03821117612b1657604052565b81601f82011215610933578035906001600160401b038211612b165760405192612beb601f8401601f191660200185612b96565b8284526020838301011161093357815f926020809301838601378301015290565b6060906003190112610933576004356001600160a01b038116810361093357906024356001600160401b0381168103610933579060443590565b5f5b838110612c575750505f910152565b8181015183820152602001612c48565b90602091612c8081518092818552858086019101612c46565b601f01601f1916010190565b6044359060ff8216820361093357565b60405190612ca982612b45565b5f6080838281528260208201528260408201528260608201520152565b9060026001600160401b0380931601918211612cde57565b634e487b7160e01b5f52601160045260245ffd5b9060016001600160401b0380931601918211612cde57565b9190916001600160401b0380809416911601918211612cde57565b90600182811c92168015612d53575b6020831014612d3f57565b634e487b7160e01b5f52602260045260245ffd5b91607f1691612d34565b5f9060018060a01b0380821694855f52602091600a8352604093845f20966001600160401b039182821698895f52865260ff875f20878951809282612da88b84815193849201612c46565b820190815203019020541615612f705790612dc291613fca565b15612e5f575060045416803b1561093357612e0a5f929183928651948580948193635a9b427d60e01b83528d60048401528c6024840152606060448401526064830190612c67565b03925af18015612e5557915f8051602061582083398151915295939160609593612e41575b506001908251948552840152820152a2565b612e4c919350612b03565b5f916001612e2f565b83513d5f823e3d90fd5b94505095945f9491945260178452815f20905f5283525f20918451918211612b1657612e8b8354612d25565b601f8111612f2d575b5080601f8311600114612ecd5750819293945f92612ec2575b50508160011b915f199060031b1c1916179055565b015190505f80612ead565b90601f19831695845f52825f20925f905b888210612f1557505083600195969710612efd575b505050811b019055565b01515f1960f88460031b161c191690555f8080612ef3565b80600185968294968601518155019501930190612ede565b835f52815f20601f840160051c810191838510612f66575b601f0160051c01905b818110612f5b5750612e94565b5f8155600101612f4e565b9091508190612f45565b865162461bcd60e51b81526004810187905260066024820152656e6f2073756d60d01b6044820152606490fd5b15612fa457565b60405162461bcd60e51b81526020600482015260076024820152661b9bc818da185b60ca1b6044820152606490fd5b5190811515820361093357565b91908201809211612cde57565b51906001600160401b038216820361093357565b91908203918211612cde57565b90613019818361498c565b60018060a01b0382165f52600960205260405f206001600160401b03908183165f5260205260016130518160405f2001541515612f9d565b6003546040516327c830a960e01b808252916001600160a01b031690602081600481855afa9081156134a2575f9161358c575b50613584576001600160a01b0386165f908152600960209081526040808320878916845290915290208381015460029091015480850191908210612cde5714613166575b505060018060a01b0384165f52600960205260405f208284165f526020528060405f200154908101809111612cde5760018060a01b0384165f52600960205260405f208284165f52602052600260405f2001541461312557505050565b60018060a01b0383165f52600960205260405f209082165f52602052613153600260405f2001548284614ae0565b61315b575050565b61316491614b5f565b565b60018060a01b0386165f52600960205260405f208486165f526020526131938360405f2001548688614ae0565b156130c8576020600491604097969794939451928380926395435e5f60e01b82525afa9081156134a2575f9161354a575b5060018060a01b0385165f52600960205260405f208487165f52602052838260405f200154911610156134e85760018060a01b0384165f52600960205260405f208386165f5260205260018060a01b0360405f205460101c16905f8093602060018060a01b03600354169160046040518094819382525afa80156134a2575f906134ad575b613254915015613f8b565b61325e87876153cc565b9361326a858989615431565b6003549095906001600160a01b0316803b1561093357604051637eee288d60e01b81526001600160a01b038a16600482015260248101839052905f908290604490829084905af180156134a25761348f575b508383613488575b613480575b506132d381615722565b600354909291906001600160a01b0316803b1561347c576040516325d2373760e21b81526001600160a01b038b8116600483015288166024820152604481018390529085908290606490829084905af180156134715790859161345d575b50508082116133d2575b5050506001600160a01b038087168083526012602090815260408085208b8a165f81815291845282822087905593865260098352948190209285529181529220805460ff19169093179092556002547f0fcd3bb0ce91639d74185d625544f2b5714ecd14a6a6d9ccb65b2526e9ac12f5969195919491936133be939091166150be565b604051941684526001600160a01b031692a2565b6003546001600160a01b0316916133e99190613001565b91813b15610499576040516325d2373760e21b81526001600160a01b038a81166004830152919091166024820152604481019290925282908290606490829084905af180156134525761343e575b808061333b565b6134488291612b03565b6104d9575f613437565b6040513d84823e3d90fd5b61346690612b03565b61049957835f613331565b6040513d87823e3d90fd5b8480fd5b90505f6132c9565b50826132c4565b61349a919350612b03565b5f915f6132bc565b6040513d5f823e3d90fd5b506020813d6020116134e0575b816134c760209383612b96565b81010312610933576134db61325491612fd3565b613249565b3d91506134ba565b905060018060a0959493951b0382165f52600960205260405f208484165f52602052439060405f2001555f194301438111612cde576131649360018060a01b0383165f52600960205260405f209084165f52602052600260405f200155614b22565b90506020813d60201161357c575b8161356560209383612b96565b810103126109335761357690612fed565b5f6131c4565b3d9150613558565b505050505050565b90506020813d6020116135be575b816135a760209383612b96565b81010312610933576135b890612fd3565b5f613084565b3d915061359a565b156135cd57565b60405162461bcd60e51b81526020600482015260096024820152686270732072616e676560b81b6044820152606490fd5b91905f9261360c82826144ca565b15613afb57600480546001600160a01b0395919290861690813b156109335760408051634aadef2b60e01b81526001600160a01b0383168682019081526001600160401b0388166020820152919390915f918391829084908290890103925af18015612e5557613ae8575b508681169485845260209760098952838520956001600160401b0380841697885f528b5260ff865f205460081c16156136d45750505050509081815f805160206158208339815191529596976060959451948552840152820152a2565b909192939996956136f26136e786612cf2565b836013541690612d0a565b9183898660015416895192838092639fa6a6e360e01b82525afa928315613add578093613aa3575b505080831691161115613a755761374261373385612cf2565b61373c83612cf2565b90614d08565b613a32576137599061375385612cf2565b8b614fbd565b156139fe57601454986003549983885f9c858951809481936327c830a960e01b8352165afa80156139f4575f906139be575b613796915015613f8b565b6137ab6137a386846153cc565b809684615431565b948460035416803b15610933578751637eee288d60e01b81526001600160a01b0385168682019081526020810184905290915f9183919082908490829060400103925af180156139b4576139a1575b5081158015613998575b613990575b5061381381615722565b93908560035416908d823b156104d95789516325d2373760e21b8082526001600160a01b038816868301908152336020820152604081018590529094839183919082908490829060600103925af180156139865761396e575b50508084116138e7575b505050505050906138e0918389887f0fcd3bb0ce91639d74185d625544f2b5714ecd14a6a6d9ccb65b2526e9ac12f5999a9b5260128852818120875f52885280825f20558981526009885220855f528652835f20600160ff198254161790553390600254166150be565b51908152a2565b906138fb8e95949392886003541694613001565b90833b15610c905761393786928b51988997889687958652850160409194939294606082019560018060a01b0380921683521660208201520152565b03925af1801561396457613950575b8080808080613876565b61395a8991612b03565b610f17575f613946565b84513d8b823e3d90fd5b61397790612b03565b613982578d5f61386c565b8d80fd5b8b513d84823e3d90fd5b90505f613809565b50808211613804565b6139ac919c50612b03565b5f9a5f6137fa565b88513d5f823e3d90fd5b508881813d83116139ed575b6139d48183612b96565b81010312610933576139e861379691612fd3565b61378b565b503d6139ca565b87513d5f823e3d90fd5b835162461bcd60e51b8152908101869052600e60248201526d6e6f7420696e207365727669636560901b6044820152606490fd5b845162461bcd60e51b8152808301889052601860248201527f7375626d697373696f6e2077696e646f772070617573656400000000000000006044820152606490fd5b845162461bcd60e51b81528083018890526008602482015267696e20677261636560c01b6044820152606490fd5b909192508982813d8311613ad6575b613abc8183612b96565b810103126104d95750613ace90612fed565b905f8061371a565b503d613ab2565b8851903d90823e3d90fd5b613af3919350612b03565b5f915f613677565b50509050565b916040919260018060a01b03165f526012602052815f206001600160401b038094165f52602052815f20825190613b3782612b60565b549380851691828152818087871c169687602084015260801c1694859101528415613b625750929190565b6006545f955016925083919050565b8054821015613b8a575f52600360205f20910201905f90565b634e487b7160e01b5f52603260045260245ffd5b90604051613bab81612b2a565b82546001600160a01b038116825260a01c60ff161515602082015260018301546040820152600292909201546060830152565b90613bf4576002815f8093558260018201550155565b634e487b7160e01b5f525f60045260245ffd5b15613c0e57565b60405162461bcd60e51b8152602060048201526009602482015268195e18d95959081c1d60ba1b6044820152606490fd5b519060ff8216820361093357565b15613c5457565b60405162461bcd60e51b81526020600482015260096024820152686e6f2061637469766560b81b6044820152606490fd5b335f9081527f75e09417c5070057df3eafe5054d52fa0b2a87d64a235e197963b615aedee80360205260409020547f7935bd0ae54bc31f548c14dba4d37c5c64b3f8ca900cb468fb8abd54d5894f559060ff1615613ce05750565b6044906040519063e2517d3f60e01b82523360048301526024820152fd5b805f525f8051602061584083398151915260205260405f20335f5260205260ff60405f20541615613ce05750565b6001600160a01b03165f8181527fb7db2dd08fcb62d0c9e08c51941cae53c267786a0b75803fb7960902fc8ef97d60205260409020545f805160206158408339815191529060ff16613dc3575f805260205260405f20815f5260205260405f20600160ff1982541617905533905f7f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d8180a4600190565b50505f90565b6001600160a01b03165f8181527f75e09417c5070057df3eafe5054d52fa0b2a87d64a235e197963b615aedee80360205260409020547f7935bd0ae54bc31f548c14dba4d37c5c64b3f8ca900cb468fb8abd54d5894f5591905f805160206158408339815191529060ff16613e8257825f5260205260405f20815f5260205260405f20600160ff1982541617905533917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d5f80a4600190565b5050505f90565b90815f525f805160206158408339815191528060205260405f209160018060a01b031691825f5260205260ff60405f205416155f14613e8257825f5260205260405f20815f5260205260405f20600160ff1982541617905533917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d5f80a4600190565b90815f525f805160206158408339815191528060205260405f209160018060a01b031691825f5260205260ff60405f2054165f14613e8257825f5260205260405f20815f5260205260405f2060ff19815416905533917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b5f80a4600190565b15613f9257565b60405162461bcd60e51b815260206004820152601060248201526f195b595c99d95b98de481c185d5cd95960821b6044820152606490fd5b90613fd5818361498c565b6001805460408051639fa6a6e360e01b81526001600160a01b039593949360049390925f92916020919082908490889082908d165afa9283156144c0575f93614489575b506001600160401b0392838061403381600854168b612d0a565b169116116144565785828a600354168351928380926327c830a960e01b82525afa801561444c575f90614416575b61406c915015613f8b565b885f541691823b15610933575f96825163315cc01960e11b815288818d8a169687858301528160249c8d925af18015611ceb57614403575b50855483516318198ad760e01b81526001600160a01b0389168382019081526001600160401b038c1660208201529091849183918f169082908b90829060400103925af180156143f95787906143ca575b61410191501515613c4d565b600754978b8160a08b92600354168751928380926307ef7e9b60e11b82528b898301525afa9081156143c0578991614391575b5060808101511580614384575b80614377575b61436b575b508c600254168551916323b872dd60e01b8a52338552308452604452848960648180855af18d8a511481161561434d575b828752896060521561433d5750508b60035416803b15610f1757845163282d3fdf60e01b81526001600160a01b038a16848201908152602081018c90529091899183919082908490829060400103925af180156143335790889161431f575b5085905260098352838720958a1695865f5283528a845f2001546142155750505050505050614212939450600754923391615222565b90565b92965092809850859a97919499955260158452858a20895f528452855f205496888b5260158552868b208a5f528552865f20906007549388519061425882612b2a565b338252878201938985528a830195865260608301968752805490600160401b82101561430c579061428d918b82018155613b71565b9790976142fc57505051855492516001600160a81b031990931691161790151560a01b60ff60a01b1617835551848301555160029190910155825195865285015283015233917fa61026e4a190448121d1223133f6f4a5e13b8ce616a615aac0be9aaeaa6e207190606090a390565b634e487b7160e01b8f528e90528dfd5b5050634e487b7160e01b8e52604187528dfd5b61432890612b03565b6104dc57865f6141dc565b85513d8a823e3d90fd5b635274afe760e01b825281840152fd5b8d81151661436257813b15153d15161661417d565b823d8b823e3d90fd5b6060015199505f61414c565b508a606082015110614147565b5060608101511515614141565b6143b3915060a03d60a0116143b9575b6143ab8183612b96565b810190614f62565b5f614134565b503d6143a1565b86513d8b823e3d90fd5b508281813d83116143f2575b6143e08183612b96565b810103126109335761410190516140f5565b503d6143d6565b84513d89823e3d90fd5b61440e919650612b03565b5f945f6140a4565b508281813d8311614445575b61442c8183612b96565b810103126109335761444061406c91612fd3565b614061565b503d614422565b82513d5f823e3d90fd5b5162461bcd60e51b815280860191909152600d60248201526c195c1bd8da08195e1c1a5c9959609a1b6044820152606490fd5b9092508181813d83116144b9575b6144a18183612b96565b81010312610933576144b290612fed565b915f614019565b503d614497565b50513d5f823e3d90fd5b5f916144d6818361498c565b6001805460408051639fa6a6e360e01b81529294600493909290916020916001600160a01b039190839085908890829086165afa9384156144c0575f94614955575b506001600160401b0393848061453281600854168b612d0a565b1691161161492357858383600354168351928380926327c830a960e01b82525afa801561444c575f906148ed575b61456b915015613f8b565b815f541692833b15610933575f96825163315cc01960e11b81528881868a169788858301528160249c8d925af18015611ceb576148da575b506145e8828a8d8a888254169188518096819582946318198ad760e01b84528a84019092916001600160401b03602091604084019560018060a01b0316845216910152565b03925af180156148d0578c906148a1575b61460591501515613c4d565b60075497888160a087600354168751928380926307ef7e9b60e11b82528c898301525afa908115614895578e91614876575b5060808101511580614869575b8061485c575b614850575b5060025485516323b872dd60e01b8f5233855230845260449290925286168c8e868160648180875af19181511482161561482f575b8388526060521561433d5750508460035416803b1561182357845163282d3fdf60e01b81526001600160a01b038a16848201908152602081018c905290918e9183919082908490829060400103925af1801561482557908d91614811575b5086905260098352838c20968a1696875f5283528a845f2001546147185750505050505050614212939450600754923391615222565b9397919599929650938098508a5260158552858a20895f52855289865f205497898252601587528782208b5f528752875f206007549589519161475a83612b2a565b3383528983019485528a830195865260608301978852805490600160401b8210156147fe579061478e918882018155613b71565b9890986142fc57505051865492516001600160a81b031990931691161790151560a01b60ff60a01b161784555190830155516002909101558151948552840185905283015233917fa61026e4a190448121d1223133f6f4a5e13b8ce616a615aac0be9aaeaa6e207190606090a390565b5050634e487b7160e01b8e52604188528dfd5b61481a90612b03565b610a0e578b5f6146e2565b85513d8f823e3d90fd5b508d811516614846573d15823b151516168e614684565b828f3d90823e3d90fd5b6060015199505f61464f565b508a60608201511061464a565b5060608101511515614644565b61488f915060a03d60a0116143b9576143ab8183612b96565b5f614637565b8e8751903d90823e3d90fd5b508281813d83116148c9575b6148b78183612b96565b810103126109335761460590516145f9565b503d6148ad565b84513d8e823e3d90fd5b6148e5919b50612b03565b5f995f6145a3565b508381813d831161491c575b6149038183612b96565b810103126109335761491761456b91612fd3565b614560565b503d6148f9565b5162461bcd60e51b8152808601839052600d60248201526c195c1bd8da08195e1c1a5c9959609a1b6044820152606490fd5b9093508281813d8311614985575b61496d8183612b96565b810103126109335761497e90612fed565b925f614518565b503d614963565b60015490916001600160a01b03918216915f833b15610933575f80604095600487518094819363919840ad60e01b83525af18015611a2857614acf575b508160015416918451958693639fa6a6e360e01b85528460046020998a935afa938415614ac5578394614a8e575b50614a0185612cf2565b6001600160401b038080961691161015614a625790859291168152600986522091165f52825260ff815f205416614a36575050565b60649250519062461bcd60e51b82526004820152600660248201526519985a5b195960d21b6044820152fd5b855162461bcd60e51b81526004810188905260056024820152646561726c7960d81b6044820152606490fd5b9093508681813d8311614abe575b614aa68183612b96565b810103126104e057614ab790612fed565b925f6149f7565b503d614a9c565b86513d85823e3d90fd5b614ad99150612b03565b5f806149c9565b614af691614aed91615361565b92919093612fe0565b43119182614b0357505090565b80159250908215614b1357505090565b614b1d9250612fe0565b421190565b906001600160401b039160018060a01b03165f5260126020528160405f2091165f5260205260405f209042166001600160401b0319825416179055565b906003545f9160018060a01b039283926040908151906327c830a960e01b8252816004816020998a94165afa801561444c575f90614cbc575b614ba3915015613f8b565b614bad83876153cc565b94614bb9868589615431565b958560035416803b15610933578351637eee288d60e01b81526001600160a01b038a16600482015260248101929092525f908290604490829084905af18015612e555791614c7a96959391614c639593614ca9575b508589169081845260098152828420916001600160401b03861692835f528252846002855f20015580855260098252838520835f528252846001855f200155845260128152828420915f52525f205585615485565b614c6c83615722565b9290809583600254166150be565b838311614c88575b50505050565b614ca093614c9a916002541693613001565b916150be565b5f808080614c82565b614cb4919350612b03565b5f915f614c0e565b508581813d8311614ceb575b614cd28183612b96565b8101031261093357614ce6614ba391612fd3565b614b98565b503d614cc8565b9190826040910312610933576020825192015190565b6001546040805163ef050b4f60e01b8082526001600160401b03948516600480840182905293966024966020969295946001600160a01b03938416949290919088838b81895afa928315614f58575f93614f29575b508a519384521691828682015287818a81885afa908115614f1f57908892915f91614ef0575b5081151580614ee7575b614eab57505050875194630950164160e11b908187528587015288868981875afa958615614ea15789929189915f98614e81575b50835195869384928352888301525afa9182156139f45791859493916044935f92614e51575b506003541690885197889586946368bfd8f360e11b86528501528301525afa928315614e4857505f92614e1957505090565b90809250813d8311614e41575b614e308183612b96565b810103126109335761421290612fd3565b503d614e26565b513d5f823e3d90fd5b614e72919250893d8b11614e7a575b614e6a8183612b96565b810190614cf2565b50905f614de7565b503d614e60565b614e99919850843d8611614e7a57614e6a8183612b96565b50965f614dc1565b89513d5f823e3d90fd5b9250949290955060449350600354169088519788958694633fd1fe4360e01b86528501528301525afa928315614e4857505f92614e1957505090565b50801515614d8d565b83819492503d8311614f18575b614f078183612b96565b81010312610933578791515f614d83565b503d614efd565b8a513d5f823e3d90fd5b9092508881813d8311614f51575b614f418183612b96565b810103126109335751915f614d5d565b503d614f37565b8b513d5f823e3d90fd5b908160a091031261093357608060405191614f7c83612b45565b614f8581613c3f565b8352614f9360208201612fd3565b6020840152614fa460408201612fed565b6040840152606081015160608401520151608082015290565b919060018060a01b03806003541690604051946307ef7e9b60e11b86521680600486015260a085602481855afa9485156134a2575f9561509a575b5060209060246040518094819363853c11e160e01b835260048301525afa9081156134a2575f91615060575b506001600160401b0380809316911611613e82576020830151159283159361504d575b50505090565b60400151811691161090505f8080615047565b90506020813d602011615092575b8161507b60209383612b96565b810103126109335761508c90612fed565b5f615024565b3d915061506e565b60209195506150b79060a03d60a0116143b9576143ab8183612b96565b9490614ff8565b60405163a9059cbb60e01b5f9081526001600160a01b039384166004526024949094529260209060448180855af160015f511481161561511d575b836040521561510757505050565b635274afe760e01b835216600482015260249150fd5b600181151661513357813b15153d1516166150f9565b833d5f823e3d90fd5b9190918115613e825761515c9261515291615361565b9183949194612fe0565b43109283156151f7575b50508115615172575090565b6003546040516395435e5f60e01b8152919250602090829060049082906001600160a01b03165afa80156134a2575f906151b7575b6001600160401b03915016101590565b506020813d6020116151ef575b816151d160209383612b96565b81010312610933576151ea6001600160401b0391612fed565b6151a7565b3d91506151c4565b80919293501515918261520f575b5050905f80615166565b6152199250612fe0565b42105f80615205565b9390919360018060a01b031693845f52602092600c845260409280845f20966001600160401b0380941697885f52875280865f205503615348575b50855f5260098452825f20855f528452436001845f2001555f19430191438311612cde576fffffffffffffffff000000000000000092875f5260098652845f20875f5286526002855f200155865f5260098552835f20865f528552835f209081549062010000600160b01b039060101b169062010000600160b01b0319161790558060065416948160115416948451976152f689612b60565b83421689528189019788528589019687525f5260128152845f20915f5252825f209551169185549451901b16916001600160401b0360801b905160801b16926001600160401b0360c01b161717179055565b865f5260108552835f20865f528552835f20555f61525d565b9160409260018060a01b03165f526012602052825f206001600160401b038093165f52602052825f2083519061539682612b60565b5490838216938482528083871c169283602084015260801c16948591015280156153bf57929190565b5060065492505f91508190565b60018060a01b031690815f52600c6020526001600160401b0360405f20911690815f5260205260405f20549182155f14615417575050600d54905080156154105790565b5060075490565b5f52600c60205260405f20905f526020525f604081205590565b92919260018060a01b0316805f5260106020526001600160401b0360405f20921691825f5260205260405f205493841561547f57505f52601060205260405f20905f526020525f6040812055565b93505050565b5f60018060a01b0380831693845f5260209060168252604092835f20956001600160401b03831696875f528452845f205492885f5260158552855f20885f528552855f205484101561571757885f5260158552855f20885f5285526154ef61054b85885f20613b71565b91895f5260158652865f20895f52865261550e61194c86895f20613b71565b60019460018101809111612cde578a5f5260168752875f208a5f528752875f205561554784845116888501516060860151918585615222565b836004541691823b15610933578751634aadef2b60e01b81526001600160a01b039290921660048301526001600160401b03166024820152905f908290604490829084905af1801561570d576156fa575b50830151156156d6576004541686855260178352838520865f528352835f2090803b15610c90579085918551938492635a9b427d60e01b84528a600485015289602485015260606044850152849181546155f181612d25565b9283606488015260849187896001831692835f146156b157505050600114615670575b505050508383809203925af180156156635761564f575b5081519384526001908401528201525f8051602061582083398151915290606090a2565b6156598491612b03565b6104e0575f61562b565b50505051903d90823e3d90fd5b875288872087945089905b848610615697575050505050838360848193820101925f615614565b80548a87018401528c98508997509401938990830161567b565b925095925095508593506084925060ff191682840152151560051b820101925f615614565b5050815193845283018290528201525f8051602061582083398151915290606090a2565b615705919650612b03565b5f9483615598565b86513d5f823e3d90fd5b505050505050505050565b600e54806157685750611388905b818102918183041490151715612cde57600f5461271090910491906001600160a01b039081168061576357506005541690565b905090565b90615730565b905f8091602081519101845af480806157ec575b156157a25750506040513d81523d5f602083013e60203d82010160405290565b156157c957604051639996b31560e01b81526001600160a01b039091166004820152602490fd5b3d156157da576040513d5f823e3d90fd5b60405163d6bda27560e01b8152600490fd5b503d1515806157825750813b151561578256fe074353199408473b546546e1626a6b8ac62ff72784909ac8d0708a73125484af1cf322418045f261f2817d06ac5cf24890e870ce5863c6434a8893f03d6eae4c02dd7bc7dec4dceedda775e58dd541e08a116c6c53815c0bd028192f7b626800a2646970667358221220490381229837fb8bcca67cdaa14a1b4da7c85d26b4cf555e9a028fcacca4c50764736f6c63430008180033",
}

// EProofABI is the input ABI used to generate the binding from.
// Deprecated: Use EProofMetaData.ABI instead.
var EProofABI = EProofMetaData.ABI

// EProofBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use EProofMetaData.Bin instead.
var EProofBin = EProofMetaData.Bin

// DeployEProof deploys a new Ethereum contract, binding an instance of EProof to it.
func DeployEProof(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *EProof, error) {
	parsed, err := EProofMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(EProofBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &EProof{EProofCaller: EProofCaller{contract: contract}, EProofTransactor: EProofTransactor{contract: contract}, EProofFilterer: EProofFilterer{contract: contract}}, nil
}

// EProof is an auto generated Go binding around an Ethereum contract.
type EProof struct {
	EProofCaller     // Read-only binding to the contract
	EProofTransactor // Write-only binding to the contract
	EProofFilterer   // Log filterer for contract events
}

// EProofCaller is an auto generated read-only Go binding around an Ethereum contract.
type EProofCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EProofTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EProofTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EProofFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EProofFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EProofSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EProofSession struct {
	Contract     *EProof           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EProofCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EProofCallerSession struct {
	Contract *EProofCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// EProofTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EProofTransactorSession struct {
	Contract     *EProofTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EProofRaw is an auto generated low-level Go binding around an Ethereum contract.
type EProofRaw struct {
	Contract *EProof // Generic contract binding to access the raw methods on
}

// EProofCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EProofCallerRaw struct {
	Contract *EProofCaller // Generic read-only contract binding to access the raw methods on
}

// EProofTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EProofTransactorRaw struct {
	Contract *EProofTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEProof creates a new instance of EProof, bound to a specific deployed contract.
func NewEProof(address common.Address, backend bind.ContractBackend) (*EProof, error) {
	contract, err := bindEProof(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EProof{EProofCaller: EProofCaller{contract: contract}, EProofTransactor: EProofTransactor{contract: contract}, EProofFilterer: EProofFilterer{contract: contract}}, nil
}

// NewEProofCaller creates a new read-only instance of EProof, bound to a specific deployed contract.
func NewEProofCaller(address common.Address, caller bind.ContractCaller) (*EProofCaller, error) {
	contract, err := bindEProof(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EProofCaller{contract: contract}, nil
}

// NewEProofTransactor creates a new write-only instance of EProof, bound to a specific deployed contract.
func NewEProofTransactor(address common.Address, transactor bind.ContractTransactor) (*EProofTransactor, error) {
	contract, err := bindEProof(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EProofTransactor{contract: contract}, nil
}

// NewEProofFilterer creates a new log filterer instance of EProof, bound to a specific deployed contract.
func NewEProofFilterer(address common.Address, filterer bind.ContractFilterer) (*EProofFilterer, error) {
	contract, err := bindEProof(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EProofFilterer{contract: contract}, nil
}

// bindEProof binds a generic wrapper to an already deployed contract.
func bindEProof(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EProofMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EProof *EProofRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EProof.Contract.EProofCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EProof *EProofRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EProof.Contract.EProofTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EProof *EProofRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EProof.Contract.EProofTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EProof *EProofCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EProof.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EProof *EProofTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EProof.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EProof *EProofTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EProof.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_EProof *EProofCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_EProof *EProofSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _EProof.Contract.DEFAULTADMINROLE(&_EProof.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_EProof *EProofCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _EProof.Contract.DEFAULTADMINROLE(&_EProof.CallOpts)
}

// GOVERNORROLE is a free data retrieval call binding the contract method 0xccc57490.
//
// Solidity: function GOVERNOR_ROLE() view returns(bytes32)
func (_EProof *EProofCaller) GOVERNORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "GOVERNOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GOVERNORROLE is a free data retrieval call binding the contract method 0xccc57490.
//
// Solidity: function GOVERNOR_ROLE() view returns(bytes32)
func (_EProof *EProofSession) GOVERNORROLE() ([32]byte, error) {
	return _EProof.Contract.GOVERNORROLE(&_EProof.CallOpts)
}

// GOVERNORROLE is a free data retrieval call binding the contract method 0xccc57490.
//
// Solidity: function GOVERNOR_ROLE() view returns(bytes32)
func (_EProof *EProofCallerSession) GOVERNORROLE() ([32]byte, error) {
	return _EProof.Contract.GOVERNORROLE(&_EProof.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_EProof *EProofCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_EProof *EProofSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _EProof.Contract.UPGRADEINTERFACEVERSION(&_EProof.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_EProof *EProofCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _EProof.Contract.UPGRADEINTERFACEVERSION(&_EProof.CallOpts)
}

// VERSION is a free data retrieval call binding the contract method 0xffa1ad74.
//
// Solidity: function VERSION() view returns(string)
func (_EProof *EProofCaller) VERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// VERSION is a free data retrieval call binding the contract method 0xffa1ad74.
//
// Solidity: function VERSION() view returns(string)
func (_EProof *EProofSession) VERSION() (string, error) {
	return _EProof.Contract.VERSION(&_EProof.CallOpts)
}

// VERSION is a free data retrieval call binding the contract method 0xffa1ad74.
//
// Solidity: function VERSION() view returns(string)
func (_EProof *EProofCallerSession) VERSION() (string, error) {
	return _EProof.Contract.VERSION(&_EProof.CallOpts)
}

// Base is a free data retrieval call binding the contract method 0x5001f3b5.
//
// Solidity: function base() view returns(address)
func (_EProof *EProofCaller) Base(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "base")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Base is a free data retrieval call binding the contract method 0x5001f3b5.
//
// Solidity: function base() view returns(address)
func (_EProof *EProofSession) Base() (common.Address, error) {
	return _EProof.Contract.Base(&_EProof.CallOpts)
}

// Base is a free data retrieval call binding the contract method 0x5001f3b5.
//
// Solidity: function base() view returns(address)
func (_EProof *EProofCallerSession) Base() (common.Address, error) {
	return _EProof.Contract.Base(&_EProof.CallOpts)
}

// BasePenalty is a free data retrieval call binding the contract method 0x5712e98c.
//
// Solidity: function basePenalty() view returns(uint256)
func (_EProof *EProofCaller) BasePenalty(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "basePenalty")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BasePenalty is a free data retrieval call binding the contract method 0x5712e98c.
//
// Solidity: function basePenalty() view returns(uint256)
func (_EProof *EProofSession) BasePenalty() (*big.Int, error) {
	return _EProof.Contract.BasePenalty(&_EProof.CallOpts)
}

// BasePenalty is a free data retrieval call binding the contract method 0x5712e98c.
//
// Solidity: function basePenalty() view returns(uint256)
func (_EProof *EProofCallerSession) BasePenalty() (*big.Int, error) {
	return _EProof.Contract.BasePenalty(&_EProof.CallOpts)
}

// ChallengeWindow is a free data retrieval call binding the contract method 0x861a1412.
//
// Solidity: function challengeWindow() view returns(uint64)
func (_EProof *EProofCaller) ChallengeWindow(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "challengeWindow")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ChallengeWindow is a free data retrieval call binding the contract method 0x861a1412.
//
// Solidity: function challengeWindow() view returns(uint64)
func (_EProof *EProofSession) ChallengeWindow() (uint64, error) {
	return _EProof.Contract.ChallengeWindow(&_EProof.CallOpts)
}

// ChallengeWindow is a free data retrieval call binding the contract method 0x861a1412.
//
// Solidity: function challengeWindow() view returns(uint64)
func (_EProof *EProofCallerSession) ChallengeWindow() (uint64, error) {
	return _EProof.Contract.ChallengeWindow(&_EProof.CallOpts)
}

// Epoch is a free data retrieval call binding the contract method 0x900cf0cf.
//
// Solidity: function epoch() view returns(address)
func (_EProof *EProofCaller) Epoch(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "epoch")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Epoch is a free data retrieval call binding the contract method 0x900cf0cf.
//
// Solidity: function epoch() view returns(address)
func (_EProof *EProofSession) Epoch() (common.Address, error) {
	return _EProof.Contract.Epoch(&_EProof.CallOpts)
}

// Epoch is a free data retrieval call binding the contract method 0x900cf0cf.
//
// Solidity: function epoch() view returns(address)
func (_EProof *EProofCallerSession) Epoch() (common.Address, error) {
	return _EProof.Contract.Epoch(&_EProof.CallOpts)
}

// Everify is a free data retrieval call binding the contract method 0x62b26a72.
//
// Solidity: function everify() view returns(address)
func (_EProof *EProofCaller) Everify(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "everify")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Everify is a free data retrieval call binding the contract method 0x62b26a72.
//
// Solidity: function everify() view returns(address)
func (_EProof *EProofSession) Everify() (common.Address, error) {
	return _EProof.Contract.Everify(&_EProof.CallOpts)
}

// Everify is a free data retrieval call binding the contract method 0x62b26a72.
//
// Solidity: function everify() view returns(address)
func (_EProof *EProofCallerSession) Everify() (common.Address, error) {
	return _EProof.Contract.Everify(&_EProof.CallOpts)
}

// GetClock is a free data retrieval call binding the contract method 0xa65e7634.
//
// Solidity: function getClock(address _a, uint64 _ep) view returns(uint64 moveAt, uint64 blocks, uint64 secs)
func (_EProof *EProofCaller) GetClock(opts *bind.CallOpts, _a common.Address, _ep uint64) (struct {
	MoveAt uint64
	Blocks uint64
	Secs   uint64
}, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "getClock", _a, _ep)

	outstruct := new(struct {
		MoveAt uint64
		Blocks uint64
		Secs   uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.MoveAt = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.Blocks = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.Secs = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// GetClock is a free data retrieval call binding the contract method 0xa65e7634.
//
// Solidity: function getClock(address _a, uint64 _ep) view returns(uint64 moveAt, uint64 blocks, uint64 secs)
func (_EProof *EProofSession) GetClock(_a common.Address, _ep uint64) (struct {
	MoveAt uint64
	Blocks uint64
	Secs   uint64
}, error) {
	return _EProof.Contract.GetClock(&_EProof.CallOpts, _a, _ep)
}

// GetClock is a free data retrieval call binding the contract method 0xa65e7634.
//
// Solidity: function getClock(address _a, uint64 _ep) view returns(uint64 moveAt, uint64 blocks, uint64 secs)
func (_EProof *EProofCallerSession) GetClock(_a common.Address, _ep uint64) (struct {
	MoveAt uint64
	Blocks uint64
	Secs   uint64
}, error) {
	return _EProof.Contract.GetClock(&_EProof.CallOpts, _a, _ep)
}

// GetEProof is a free data retrieval call binding the contract method 0x266d12cb.
//
// Solidity: function getEProof(address _a, uint64 _e) view returns((bool,bool,address,uint256,uint256))
func (_EProof *EProofCaller) GetEProof(opts *bind.CallOpts, _a common.Address, _e uint64) (IEProofProofInfo, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "getEProof", _a, _e)

	if err != nil {
		return *new(IEProofProofInfo), err
	}

	out0 := *abi.ConvertType(out[0], new(IEProofProofInfo)).(*IEProofProofInfo)

	return out0, err

}

// GetEProof is a free data retrieval call binding the contract method 0x266d12cb.
//
// Solidity: function getEProof(address _a, uint64 _e) view returns((bool,bool,address,uint256,uint256))
func (_EProof *EProofSession) GetEProof(_a common.Address, _e uint64) (IEProofProofInfo, error) {
	return _EProof.Contract.GetEProof(&_EProof.CallOpts, _a, _e)
}

// GetEProof is a free data retrieval call binding the contract method 0x266d12cb.
//
// Solidity: function getEProof(address _a, uint64 _e) view returns((bool,bool,address,uint256,uint256))
func (_EProof *EProofCallerSession) GetEProof(_a common.Address, _e uint64) (IEProofProofInfo, error) {
	return _EProof.Contract.GetEProof(&_EProof.CallOpts, _a, _e)
}

// GetQueue is a free data retrieval call binding the contract method 0x583c2d15.
//
// Solidity: function getQueue(address _a, uint64 _ep) view returns(uint256 head, uint256 length)
func (_EProof *EProofCaller) GetQueue(opts *bind.CallOpts, _a common.Address, _ep uint64) (struct {
	Head   *big.Int
	Length *big.Int
}, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "getQueue", _a, _ep)

	outstruct := new(struct {
		Head   *big.Int
		Length *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Head = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Length = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetQueue is a free data retrieval call binding the contract method 0x583c2d15.
//
// Solidity: function getQueue(address _a, uint64 _ep) view returns(uint256 head, uint256 length)
func (_EProof *EProofSession) GetQueue(_a common.Address, _ep uint64) (struct {
	Head   *big.Int
	Length *big.Int
}, error) {
	return _EProof.Contract.GetQueue(&_EProof.CallOpts, _a, _ep)
}

// GetQueue is a free data retrieval call binding the contract method 0x583c2d15.
//
// Solidity: function getQueue(address _a, uint64 _ep) view returns(uint256 head, uint256 length)
func (_EProof *EProofCallerSession) GetQueue(_a common.Address, _ep uint64) (struct {
	Head   *big.Int
	Length *big.Int
}, error) {
	return _EProof.Contract.GetQueue(&_EProof.CallOpts, _a, _ep)
}

// GetQueued is a free data retrieval call binding the contract method 0xeb768aeb.
//
// Solidity: function getQueued(address _a, uint64 _ep, uint256 _pos) view returns((address,bool,uint256,uint256))
func (_EProof *EProofCaller) GetQueued(opts *bind.CallOpts, _a common.Address, _ep uint64, _pos *big.Int) (IEProofWaiting, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "getQueued", _a, _ep, _pos)

	if err != nil {
		return *new(IEProofWaiting), err
	}

	out0 := *abi.ConvertType(out[0], new(IEProofWaiting)).(*IEProofWaiting)

	return out0, err

}

// GetQueued is a free data retrieval call binding the contract method 0xeb768aeb.
//
// Solidity: function getQueued(address _a, uint64 _ep, uint256 _pos) view returns((address,bool,uint256,uint256))
func (_EProof *EProofSession) GetQueued(_a common.Address, _ep uint64, _pos *big.Int) (IEProofWaiting, error) {
	return _EProof.Contract.GetQueued(&_EProof.CallOpts, _a, _ep, _pos)
}

// GetQueued is a free data retrieval call binding the contract method 0xeb768aeb.
//
// Solidity: function getQueued(address _a, uint64 _ep, uint256 _pos) view returns((address,bool,uint256,uint256))
func (_EProof *EProofCallerSession) GetQueued(_a common.Address, _ep uint64, _pos *big.Int) (IEProofWaiting, error) {
	return _EProof.Contract.GetQueued(&_EProof.CallOpts, _a, _ep, _pos)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_EProof *EProofCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_EProof *EProofSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _EProof.Contract.GetRoleAdmin(&_EProof.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_EProof *EProofCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _EProof.Contract.GetRoleAdmin(&_EProof.CallOpts, role)
}

// GetStat is a free data retrieval call binding the contract method 0xdf6387fa.
//
// Solidity: function getStat(address _a, uint64 _e) view returns(bool)
func (_EProof *EProofCaller) GetStat(opts *bind.CallOpts, _a common.Address, _e uint64) (bool, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "getStat", _a, _e)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetStat is a free data retrieval call binding the contract method 0xdf6387fa.
//
// Solidity: function getStat(address _a, uint64 _e) view returns(bool)
func (_EProof *EProofSession) GetStat(_a common.Address, _e uint64) (bool, error) {
	return _EProof.Contract.GetStat(&_EProof.CallOpts, _a, _e)
}

// GetStat is a free data retrieval call binding the contract method 0xdf6387fa.
//
// Solidity: function getStat(address _a, uint64 _e) view returns(bool)
func (_EProof *EProofCallerSession) GetStat(_a common.Address, _e uint64) (bool, error) {
	return _EProof.Contract.GetStat(&_EProof.CallOpts, _a, _e)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_EProof *EProofCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_EProof *EProofSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _EProof.Contract.HasRole(&_EProof.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_EProof *EProofCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _EProof.Contract.HasRole(&_EProof.CallOpts, role, account)
}

// LivenessPenalty is a free data retrieval call binding the contract method 0xfb69ff1d.
//
// Solidity: function livenessPenalty() view returns(uint256)
func (_EProof *EProofCaller) LivenessPenalty(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "livenessPenalty")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LivenessPenalty is a free data retrieval call binding the contract method 0xfb69ff1d.
//
// Solidity: function livenessPenalty() view returns(uint256)
func (_EProof *EProofSession) LivenessPenalty() (*big.Int, error) {
	return _EProof.Contract.LivenessPenalty(&_EProof.CallOpts)
}

// LivenessPenalty is a free data retrieval call binding the contract method 0xfb69ff1d.
//
// Solidity: function livenessPenalty() view returns(uint256)
func (_EProof *EProofCallerSession) LivenessPenalty() (*big.Int, error) {
	return _EProof.Contract.LivenessPenalty(&_EProof.CallOpts)
}

// MinProveSeconds is a free data retrieval call binding the contract method 0x6835288f.
//
// Solidity: function minProveSeconds() view returns(uint256)
func (_EProof *EProofCaller) MinProveSeconds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "minProveSeconds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinProveSeconds is a free data retrieval call binding the contract method 0x6835288f.
//
// Solidity: function minProveSeconds() view returns(uint256)
func (_EProof *EProofSession) MinProveSeconds() (*big.Int, error) {
	return _EProof.Contract.MinProveSeconds(&_EProof.CallOpts)
}

// MinProveSeconds is a free data retrieval call binding the contract method 0x6835288f.
//
// Solidity: function minProveSeconds() view returns(uint256)
func (_EProof *EProofCallerSession) MinProveSeconds() (*big.Int, error) {
	return _EProof.Contract.MinProveSeconds(&_EProof.CallOpts)
}

// MinProveTime is a free data retrieval call binding the contract method 0x0bd26cb5.
//
// Solidity: function minProveTime() view returns(uint256)
func (_EProof *EProofCaller) MinProveTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "minProveTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinProveTime is a free data retrieval call binding the contract method 0x0bd26cb5.
//
// Solidity: function minProveTime() view returns(uint256)
func (_EProof *EProofSession) MinProveTime() (*big.Int, error) {
	return _EProof.Contract.MinProveTime(&_EProof.CallOpts)
}

// MinProveTime is a free data retrieval call binding the contract method 0x0bd26cb5.
//
// Solidity: function minProveTime() view returns(uint256)
func (_EProof *EProofCallerSession) MinProveTime() (*big.Int, error) {
	return _EProof.Contract.MinProveTime(&_EProof.CallOpts)
}

// Node is a free data retrieval call binding the contract method 0xd70754ec.
//
// Solidity: function node() view returns(address)
func (_EProof *EProofCaller) Node(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "node")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Node is a free data retrieval call binding the contract method 0xd70754ec.
//
// Solidity: function node() view returns(address)
func (_EProof *EProofSession) Node() (common.Address, error) {
	return _EProof.Contract.Node(&_EProof.CallOpts)
}

// Node is a free data retrieval call binding the contract method 0xd70754ec.
//
// Solidity: function node() view returns(address)
func (_EProof *EProofCallerSession) Node() (common.Address, error) {
	return _EProof.Contract.Node(&_EProof.CallOpts)
}

// Piece is a free data retrieval call binding the contract method 0x95ad21dc.
//
// Solidity: function piece() view returns(address)
func (_EProof *EProofCaller) Piece(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "piece")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Piece is a free data retrieval call binding the contract method 0x95ad21dc.
//
// Solidity: function piece() view returns(address)
func (_EProof *EProofSession) Piece() (common.Address, error) {
	return _EProof.Contract.Piece(&_EProof.CallOpts)
}

// Piece is a free data retrieval call binding the contract method 0x95ad21dc.
//
// Solidity: function piece() view returns(address)
func (_EProof *EProofCallerSession) Piece() (common.Address, error) {
	return _EProof.Contract.Piece(&_EProof.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_EProof *EProofCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_EProof *EProofSession) ProxiableUUID() ([32]byte, error) {
	return _EProof.Contract.ProxiableUUID(&_EProof.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_EProof *EProofCallerSession) ProxiableUUID() ([32]byte, error) {
	return _EProof.Contract.ProxiableUUID(&_EProof.CallOpts)
}

// SubmitGrace is a free data retrieval call binding the contract method 0x810ed380.
//
// Solidity: function submitGrace() view returns(uint64)
func (_EProof *EProofCaller) SubmitGrace(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "submitGrace")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// SubmitGrace is a free data retrieval call binding the contract method 0x810ed380.
//
// Solidity: function submitGrace() view returns(uint64)
func (_EProof *EProofSession) SubmitGrace() (uint64, error) {
	return _EProof.Contract.SubmitGrace(&_EProof.CallOpts)
}

// SubmitGrace is a free data retrieval call binding the contract method 0x810ed380.
//
// Solidity: function submitGrace() view returns(uint64)
func (_EProof *EProofCallerSession) SubmitGrace() (uint64, error) {
	return _EProof.Contract.SubmitGrace(&_EProof.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_EProof *EProofCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_EProof *EProofSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _EProof.Contract.SupportsInterface(&_EProof.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_EProof *EProofCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _EProof.Contract.SupportsInterface(&_EProof.CallOpts, interfaceId)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_EProof *EProofCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_EProof *EProofSession) Token() (common.Address, error) {
	return _EProof.Contract.Token(&_EProof.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_EProof *EProofCallerSession) Token() (common.Address, error) {
	return _EProof.Contract.Token(&_EProof.CallOpts)
}

// ValidatorPool is a free data retrieval call binding the contract method 0xd4c6d1de.
//
// Solidity: function validatorPool() view returns(address)
func (_EProof *EProofCaller) ValidatorPool(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "validatorPool")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ValidatorPool is a free data retrieval call binding the contract method 0xd4c6d1de.
//
// Solidity: function validatorPool() view returns(address)
func (_EProof *EProofSession) ValidatorPool() (common.Address, error) {
	return _EProof.Contract.ValidatorPool(&_EProof.CallOpts)
}

// ValidatorPool is a free data retrieval call binding the contract method 0xd4c6d1de.
//
// Solidity: function validatorPool() view returns(address)
func (_EProof *EProofCallerSession) ValidatorPool() (common.Address, error) {
	return _EProof.Contract.ValidatorPool(&_EProof.CallOpts)
}

// WinnerShareBps is a free data retrieval call binding the contract method 0xac9380d6.
//
// Solidity: function winnerShareBps() view returns(uint256)
func (_EProof *EProofCaller) WinnerShareBps(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _EProof.contract.Call(opts, &out, "winnerShareBps")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WinnerShareBps is a free data retrieval call binding the contract method 0xac9380d6.
//
// Solidity: function winnerShareBps() view returns(uint256)
func (_EProof *EProofSession) WinnerShareBps() (*big.Int, error) {
	return _EProof.Contract.WinnerShareBps(&_EProof.CallOpts)
}

// WinnerShareBps is a free data retrieval call binding the contract method 0xac9380d6.
//
// Solidity: function winnerShareBps() view returns(uint256)
func (_EProof *EProofCallerSession) WinnerShareBps() (*big.Int, error) {
	return _EProof.Contract.WinnerShareBps(&_EProof.CallOpts)
}

// ChalCom is a paid mutator transaction binding the contract method 0xb54753b8.
//
// Solidity: function chalCom(address _a, uint64 _ep, uint8 _qIndex) returns()
func (_EProof *EProofTransactor) ChalCom(opts *bind.TransactOpts, _a common.Address, _ep uint64, _qIndex uint8) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "chalCom", _a, _ep, _qIndex)
}

// ChalCom is a paid mutator transaction binding the contract method 0xb54753b8.
//
// Solidity: function chalCom(address _a, uint64 _ep, uint8 _qIndex) returns()
func (_EProof *EProofSession) ChalCom(_a common.Address, _ep uint64, _qIndex uint8) (*types.Transaction, error) {
	return _EProof.Contract.ChalCom(&_EProof.TransactOpts, _a, _ep, _qIndex)
}

// ChalCom is a paid mutator transaction binding the contract method 0xb54753b8.
//
// Solidity: function chalCom(address _a, uint64 _ep, uint8 _qIndex) returns()
func (_EProof *EProofTransactorSession) ChalCom(_a common.Address, _ep uint64, _qIndex uint8) (*types.Transaction, error) {
	return _EProof.Contract.ChalCom(&_EProof.TransactOpts, _a, _ep, _qIndex)
}

// ChalKZG is a paid mutator transaction binding the contract method 0x7ecaca98.
//
// Solidity: function chalKZG(address _a, uint64 _ep) returns()
func (_EProof *EProofTransactor) ChalKZG(opts *bind.TransactOpts, _a common.Address, _ep uint64) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "chalKZG", _a, _ep)
}

// ChalKZG is a paid mutator transaction binding the contract method 0x7ecaca98.
//
// Solidity: function chalKZG(address _a, uint64 _ep) returns()
func (_EProof *EProofSession) ChalKZG(_a common.Address, _ep uint64) (*types.Transaction, error) {
	return _EProof.Contract.ChalKZG(&_EProof.TransactOpts, _a, _ep)
}

// ChalKZG is a paid mutator transaction binding the contract method 0x7ecaca98.
//
// Solidity: function chalKZG(address _a, uint64 _ep) returns()
func (_EProof *EProofTransactorSession) ChalKZG(_a common.Address, _ep uint64) (*types.Transaction, error) {
	return _EProof.Contract.ChalKZG(&_EProof.TransactOpts, _a, _ep)
}

// ChalOne is a paid mutator transaction binding the contract method 0xbd42f4c2.
//
// Solidity: function chalOne(address _a, uint64 _ep, uint8 _qIndex) returns()
func (_EProof *EProofTransactor) ChalOne(opts *bind.TransactOpts, _a common.Address, _ep uint64, _qIndex uint8) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "chalOne", _a, _ep, _qIndex)
}

// ChalOne is a paid mutator transaction binding the contract method 0xbd42f4c2.
//
// Solidity: function chalOne(address _a, uint64 _ep, uint8 _qIndex) returns()
func (_EProof *EProofSession) ChalOne(_a common.Address, _ep uint64, _qIndex uint8) (*types.Transaction, error) {
	return _EProof.Contract.ChalOne(&_EProof.TransactOpts, _a, _ep, _qIndex)
}

// ChalOne is a paid mutator transaction binding the contract method 0xbd42f4c2.
//
// Solidity: function chalOne(address _a, uint64 _ep, uint8 _qIndex) returns()
func (_EProof *EProofTransactorSession) ChalOne(_a common.Address, _ep uint64, _qIndex uint8) (*types.Transaction, error) {
	return _EProof.Contract.ChalOne(&_EProof.TransactOpts, _a, _ep, _qIndex)
}

// Challenge is a paid mutator transaction binding the contract method 0x5a9b427d.
//
// Solidity: function challenge(address _a, uint64 _ep, bytes _sum) returns()
func (_EProof *EProofTransactor) Challenge(opts *bind.TransactOpts, _a common.Address, _ep uint64, _sum []byte) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "challenge", _a, _ep, _sum)
}

// Challenge is a paid mutator transaction binding the contract method 0x5a9b427d.
//
// Solidity: function challenge(address _a, uint64 _ep, bytes _sum) returns()
func (_EProof *EProofSession) Challenge(_a common.Address, _ep uint64, _sum []byte) (*types.Transaction, error) {
	return _EProof.Contract.Challenge(&_EProof.TransactOpts, _a, _ep, _sum)
}

// Challenge is a paid mutator transaction binding the contract method 0x5a9b427d.
//
// Solidity: function challenge(address _a, uint64 _ep, bytes _sum) returns()
func (_EProof *EProofTransactorSession) Challenge(_a common.Address, _ep uint64, _sum []byte) (*types.Transaction, error) {
	return _EProof.Contract.Challenge(&_EProof.TransactOpts, _a, _ep, _sum)
}

// Check is a paid mutator transaction binding the contract method 0x5eb24b67.
//
// Solidity: function check(address _a, uint64 _ep) returns()
func (_EProof *EProofTransactor) Check(opts *bind.TransactOpts, _a common.Address, _ep uint64) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "check", _a, _ep)
}

// Check is a paid mutator transaction binding the contract method 0x5eb24b67.
//
// Solidity: function check(address _a, uint64 _ep) returns()
func (_EProof *EProofSession) Check(_a common.Address, _ep uint64) (*types.Transaction, error) {
	return _EProof.Contract.Check(&_EProof.TransactOpts, _a, _ep)
}

// Check is a paid mutator transaction binding the contract method 0x5eb24b67.
//
// Solidity: function check(address _a, uint64 _ep) returns()
func (_EProof *EProofTransactorSession) Check(_a common.Address, _ep uint64) (*types.Transaction, error) {
	return _EProof.Contract.Check(&_EProof.TransactOpts, _a, _ep)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_EProof *EProofTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_EProof *EProofSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _EProof.Contract.GrantRole(&_EProof.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_EProof *EProofTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _EProof.Contract.GrantRole(&_EProof.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x347631d9.
//
// Solidity: function initialize((address,address,address,address,address,address,uint64,uint256) params, address initialOwner) returns()
func (_EProof *EProofTransactor) Initialize(opts *bind.TransactOpts, params IEProofInitParams, initialOwner common.Address) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "initialize", params, initialOwner)
}

// Initialize is a paid mutator transaction binding the contract method 0x347631d9.
//
// Solidity: function initialize((address,address,address,address,address,address,uint64,uint256) params, address initialOwner) returns()
func (_EProof *EProofSession) Initialize(params IEProofInitParams, initialOwner common.Address) (*types.Transaction, error) {
	return _EProof.Contract.Initialize(&_EProof.TransactOpts, params, initialOwner)
}

// Initialize is a paid mutator transaction binding the contract method 0x347631d9.
//
// Solidity: function initialize((address,address,address,address,address,address,uint64,uint256) params, address initialOwner) returns()
func (_EProof *EProofTransactorSession) Initialize(params IEProofInitParams, initialOwner common.Address) (*types.Transaction, error) {
	return _EProof.Contract.Initialize(&_EProof.TransactOpts, params, initialOwner)
}

// MigrateV21 is a paid mutator transaction binding the contract method 0x5158bfe7.
//
// Solidity: function migrateV2_1() returns()
func (_EProof *EProofTransactor) MigrateV21(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "migrateV2_1")
}

// MigrateV21 is a paid mutator transaction binding the contract method 0x5158bfe7.
//
// Solidity: function migrateV2_1() returns()
func (_EProof *EProofSession) MigrateV21() (*types.Transaction, error) {
	return _EProof.Contract.MigrateV21(&_EProof.TransactOpts)
}

// MigrateV21 is a paid mutator transaction binding the contract method 0x5158bfe7.
//
// Solidity: function migrateV2_1() returns()
func (_EProof *EProofTransactorSession) MigrateV21() (*types.Transaction, error) {
	return _EProof.Contract.MigrateV21(&_EProof.TransactOpts)
}

// MigrateV22 is a paid mutator transaction binding the contract method 0x7579597d.
//
// Solidity: function migrateV2_2(address _pool, uint256 _bps) returns()
func (_EProof *EProofTransactor) MigrateV22(opts *bind.TransactOpts, _pool common.Address, _bps *big.Int) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "migrateV2_2", _pool, _bps)
}

// MigrateV22 is a paid mutator transaction binding the contract method 0x7579597d.
//
// Solidity: function migrateV2_2(address _pool, uint256 _bps) returns()
func (_EProof *EProofSession) MigrateV22(_pool common.Address, _bps *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.MigrateV22(&_EProof.TransactOpts, _pool, _bps)
}

// MigrateV22 is a paid mutator transaction binding the contract method 0x7579597d.
//
// Solidity: function migrateV2_2(address _pool, uint256 _bps) returns()
func (_EProof *EProofTransactorSession) MigrateV22(_pool common.Address, _bps *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.MigrateV22(&_EProof.TransactOpts, _pool, _bps)
}

// ProveCom is a paid mutator transaction binding the contract method 0xb0ddb0bd.
//
// Solidity: function proveCom(uint64 _ep, bytes[] _com, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofTransactor) ProveCom(opts *bind.TransactOpts, _ep uint64, _com [][]byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "proveCom", _ep, _com, _ver, _proof)
}

// ProveCom is a paid mutator transaction binding the contract method 0xb0ddb0bd.
//
// Solidity: function proveCom(uint64 _ep, bytes[] _com, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofSession) ProveCom(_ep uint64, _com [][]byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.ProveCom(&_EProof.TransactOpts, _ep, _com, _ver, _proof)
}

// ProveCom is a paid mutator transaction binding the contract method 0xb0ddb0bd.
//
// Solidity: function proveCom(uint64 _ep, bytes[] _com, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofTransactorSession) ProveCom(_ep uint64, _com [][]byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.ProveCom(&_EProof.TransactOpts, _ep, _com, _ver, _proof)
}

// ProveKZG is a paid mutator transaction binding the contract method 0xd9a65baf.
//
// Solidity: function proveKZG(uint64 _ep, bytes32 _wroot, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofTransactor) ProveKZG(opts *bind.TransactOpts, _ep uint64, _wroot [32]byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "proveKZG", _ep, _wroot, _ver, _proof)
}

// ProveKZG is a paid mutator transaction binding the contract method 0xd9a65baf.
//
// Solidity: function proveKZG(uint64 _ep, bytes32 _wroot, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofSession) ProveKZG(_ep uint64, _wroot [32]byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.ProveKZG(&_EProof.TransactOpts, _ep, _wroot, _ver, _proof)
}

// ProveKZG is a paid mutator transaction binding the contract method 0xd9a65baf.
//
// Solidity: function proveKZG(uint64 _ep, bytes32 _wroot, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofTransactorSession) ProveKZG(_ep uint64, _wroot [32]byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.ProveKZG(&_EProof.TransactOpts, _ep, _wroot, _ver, _proof)
}

// ProveOne is a paid mutator transaction binding the contract method 0xf1999e06.
//
// Solidity: function proveOne(uint64 _ep, bytes _com, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofTransactor) ProveOne(opts *bind.TransactOpts, _ep uint64, _com []byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "proveOne", _ep, _com, _ver, _proof)
}

// ProveOne is a paid mutator transaction binding the contract method 0xf1999e06.
//
// Solidity: function proveOne(uint64 _ep, bytes _com, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofSession) ProveOne(_ep uint64, _com []byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.ProveOne(&_EProof.TransactOpts, _ep, _com, _ver, _proof)
}

// ProveOne is a paid mutator transaction binding the contract method 0xf1999e06.
//
// Solidity: function proveOne(uint64 _ep, bytes _com, uint8 _ver, bytes _proof) returns()
func (_EProof *EProofTransactorSession) ProveOne(_ep uint64, _com []byte, _ver uint8, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.ProveOne(&_EProof.TransactOpts, _ep, _com, _ver, _proof)
}

// RefundQueued is a paid mutator transaction binding the contract method 0xa6af8190.
//
// Solidity: function refundQueued(address _a, uint64 _ep, uint256 _pos) returns()
func (_EProof *EProofTransactor) RefundQueued(opts *bind.TransactOpts, _a common.Address, _ep uint64, _pos *big.Int) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "refundQueued", _a, _ep, _pos)
}

// RefundQueued is a paid mutator transaction binding the contract method 0xa6af8190.
//
// Solidity: function refundQueued(address _a, uint64 _ep, uint256 _pos) returns()
func (_EProof *EProofSession) RefundQueued(_a common.Address, _ep uint64, _pos *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.RefundQueued(&_EProof.TransactOpts, _a, _ep, _pos)
}

// RefundQueued is a paid mutator transaction binding the contract method 0xa6af8190.
//
// Solidity: function refundQueued(address _a, uint64 _ep, uint256 _pos) returns()
func (_EProof *EProofTransactorSession) RefundQueued(_a common.Address, _ep uint64, _pos *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.RefundQueued(&_EProof.TransactOpts, _a, _ep, _pos)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_EProof *EProofTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_EProof *EProofSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _EProof.Contract.RenounceRole(&_EProof.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_EProof *EProofTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _EProof.Contract.RenounceRole(&_EProof.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_EProof *EProofTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_EProof *EProofSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _EProof.Contract.RevokeRole(&_EProof.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_EProof *EProofTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _EProof.Contract.RevokeRole(&_EProof.TransactOpts, role, account)
}

// SetBasePenalty is a paid mutator transaction binding the contract method 0x8ad65a79.
//
// Solidity: function setBasePenalty(uint256 _p) returns()
func (_EProof *EProofTransactor) SetBasePenalty(opts *bind.TransactOpts, _p *big.Int) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setBasePenalty", _p)
}

// SetBasePenalty is a paid mutator transaction binding the contract method 0x8ad65a79.
//
// Solidity: function setBasePenalty(uint256 _p) returns()
func (_EProof *EProofSession) SetBasePenalty(_p *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetBasePenalty(&_EProof.TransactOpts, _p)
}

// SetBasePenalty is a paid mutator transaction binding the contract method 0x8ad65a79.
//
// Solidity: function setBasePenalty(uint256 _p) returns()
func (_EProof *EProofTransactorSession) SetBasePenalty(_p *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetBasePenalty(&_EProof.TransactOpts, _p)
}

// SetChallengeWindow is a paid mutator transaction binding the contract method 0xda75c01e.
//
// Solidity: function setChallengeWindow(uint64 _w) returns()
func (_EProof *EProofTransactor) SetChallengeWindow(opts *bind.TransactOpts, _w uint64) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setChallengeWindow", _w)
}

// SetChallengeWindow is a paid mutator transaction binding the contract method 0xda75c01e.
//
// Solidity: function setChallengeWindow(uint64 _w) returns()
func (_EProof *EProofSession) SetChallengeWindow(_w uint64) (*types.Transaction, error) {
	return _EProof.Contract.SetChallengeWindow(&_EProof.TransactOpts, _w)
}

// SetChallengeWindow is a paid mutator transaction binding the contract method 0xda75c01e.
//
// Solidity: function setChallengeWindow(uint64 _w) returns()
func (_EProof *EProofTransactorSession) SetChallengeWindow(_w uint64) (*types.Transaction, error) {
	return _EProof.Contract.SetChallengeWindow(&_EProof.TransactOpts, _w)
}

// SetLivenessPenalty is a paid mutator transaction binding the contract method 0x6288e8a3.
//
// Solidity: function setLivenessPenalty(uint256 _p) returns()
func (_EProof *EProofTransactor) SetLivenessPenalty(opts *bind.TransactOpts, _p *big.Int) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setLivenessPenalty", _p)
}

// SetLivenessPenalty is a paid mutator transaction binding the contract method 0x6288e8a3.
//
// Solidity: function setLivenessPenalty(uint256 _p) returns()
func (_EProof *EProofSession) SetLivenessPenalty(_p *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetLivenessPenalty(&_EProof.TransactOpts, _p)
}

// SetLivenessPenalty is a paid mutator transaction binding the contract method 0x6288e8a3.
//
// Solidity: function setLivenessPenalty(uint256 _p) returns()
func (_EProof *EProofTransactorSession) SetLivenessPenalty(_p *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetLivenessPenalty(&_EProof.TransactOpts, _p)
}

// SetMinProveSeconds is a paid mutator transaction binding the contract method 0x51cdc4bc.
//
// Solidity: function setMinProveSeconds(uint256 _s) returns()
func (_EProof *EProofTransactor) SetMinProveSeconds(opts *bind.TransactOpts, _s *big.Int) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setMinProveSeconds", _s)
}

// SetMinProveSeconds is a paid mutator transaction binding the contract method 0x51cdc4bc.
//
// Solidity: function setMinProveSeconds(uint256 _s) returns()
func (_EProof *EProofSession) SetMinProveSeconds(_s *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetMinProveSeconds(&_EProof.TransactOpts, _s)
}

// SetMinProveSeconds is a paid mutator transaction binding the contract method 0x51cdc4bc.
//
// Solidity: function setMinProveSeconds(uint256 _s) returns()
func (_EProof *EProofTransactorSession) SetMinProveSeconds(_s *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetMinProveSeconds(&_EProof.TransactOpts, _s)
}

// SetMinProveTime is a paid mutator transaction binding the contract method 0xdd489315.
//
// Solidity: function setMinProveTime(uint256 _t) returns()
func (_EProof *EProofTransactor) SetMinProveTime(opts *bind.TransactOpts, _t *big.Int) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setMinProveTime", _t)
}

// SetMinProveTime is a paid mutator transaction binding the contract method 0xdd489315.
//
// Solidity: function setMinProveTime(uint256 _t) returns()
func (_EProof *EProofSession) SetMinProveTime(_t *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetMinProveTime(&_EProof.TransactOpts, _t)
}

// SetMinProveTime is a paid mutator transaction binding the contract method 0xdd489315.
//
// Solidity: function setMinProveTime(uint256 _t) returns()
func (_EProof *EProofTransactorSession) SetMinProveTime(_t *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetMinProveTime(&_EProof.TransactOpts, _t)
}

// SetSubmitGrace is a paid mutator transaction binding the contract method 0x449f1ec5.
//
// Solidity: function setSubmitGrace(uint64 _g) returns()
func (_EProof *EProofTransactor) SetSubmitGrace(opts *bind.TransactOpts, _g uint64) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setSubmitGrace", _g)
}

// SetSubmitGrace is a paid mutator transaction binding the contract method 0x449f1ec5.
//
// Solidity: function setSubmitGrace(uint64 _g) returns()
func (_EProof *EProofSession) SetSubmitGrace(_g uint64) (*types.Transaction, error) {
	return _EProof.Contract.SetSubmitGrace(&_EProof.TransactOpts, _g)
}

// SetSubmitGrace is a paid mutator transaction binding the contract method 0x449f1ec5.
//
// Solidity: function setSubmitGrace(uint64 _g) returns()
func (_EProof *EProofTransactorSession) SetSubmitGrace(_g uint64) (*types.Transaction, error) {
	return _EProof.Contract.SetSubmitGrace(&_EProof.TransactOpts, _g)
}

// SetValidatorPool is a paid mutator transaction binding the contract method 0x49627b74.
//
// Solidity: function setValidatorPool(address _p) returns()
func (_EProof *EProofTransactor) SetValidatorPool(opts *bind.TransactOpts, _p common.Address) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setValidatorPool", _p)
}

// SetValidatorPool is a paid mutator transaction binding the contract method 0x49627b74.
//
// Solidity: function setValidatorPool(address _p) returns()
func (_EProof *EProofSession) SetValidatorPool(_p common.Address) (*types.Transaction, error) {
	return _EProof.Contract.SetValidatorPool(&_EProof.TransactOpts, _p)
}

// SetValidatorPool is a paid mutator transaction binding the contract method 0x49627b74.
//
// Solidity: function setValidatorPool(address _p) returns()
func (_EProof *EProofTransactorSession) SetValidatorPool(_p common.Address) (*types.Transaction, error) {
	return _EProof.Contract.SetValidatorPool(&_EProof.TransactOpts, _p)
}

// SetWinnerShareBps is a paid mutator transaction binding the contract method 0x7958bd97.
//
// Solidity: function setWinnerShareBps(uint256 _bps) returns()
func (_EProof *EProofTransactor) SetWinnerShareBps(opts *bind.TransactOpts, _bps *big.Int) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "setWinnerShareBps", _bps)
}

// SetWinnerShareBps is a paid mutator transaction binding the contract method 0x7958bd97.
//
// Solidity: function setWinnerShareBps(uint256 _bps) returns()
func (_EProof *EProofSession) SetWinnerShareBps(_bps *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetWinnerShareBps(&_EProof.TransactOpts, _bps)
}

// SetWinnerShareBps is a paid mutator transaction binding the contract method 0x7958bd97.
//
// Solidity: function setWinnerShareBps(uint256 _bps) returns()
func (_EProof *EProofTransactorSession) SetWinnerShareBps(_bps *big.Int) (*types.Transaction, error) {
	return _EProof.Contract.SetWinnerShareBps(&_EProof.TransactOpts, _bps)
}

// Submit is a paid mutator transaction binding the contract method 0xe70b775e.
//
// Solidity: function submit(uint64 _ep, bytes _com, bytes _proof) returns()
func (_EProof *EProofTransactor) Submit(opts *bind.TransactOpts, _ep uint64, _com []byte, _proof []byte) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "submit", _ep, _com, _proof)
}

// Submit is a paid mutator transaction binding the contract method 0xe70b775e.
//
// Solidity: function submit(uint64 _ep, bytes _com, bytes _proof) returns()
func (_EProof *EProofSession) Submit(_ep uint64, _com []byte, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.Submit(&_EProof.TransactOpts, _ep, _com, _proof)
}

// Submit is a paid mutator transaction binding the contract method 0xe70b775e.
//
// Solidity: function submit(uint64 _ep, bytes _com, bytes _proof) returns()
func (_EProof *EProofTransactorSession) Submit(_ep uint64, _com []byte, _proof []byte) (*types.Transaction, error) {
	return _EProof.Contract.Submit(&_EProof.TransactOpts, _ep, _com, _proof)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_EProof *EProofTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _EProof.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_EProof *EProofSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _EProof.Contract.UpgradeToAndCall(&_EProof.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_EProof *EProofTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _EProof.Contract.UpgradeToAndCall(&_EProof.TransactOpts, newImplementation, data)
}

// EProofChallengeIterator is returned from FilterChallenge and is used to iterate over the raw logs and unpacked data for Challenge events raised by the EProof contract.
type EProofChallengeIterator struct {
	Event *EProofChallenge // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofChallengeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofChallenge)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofChallenge)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofChallengeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofChallengeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofChallenge represents a Challenge event raised by the EProof contract.
type EProofChallenge struct {
	S     common.Address
	E     uint64
	Round uint8
	Qi    uint8
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterChallenge is a free log retrieval operation binding the contract event 0x1cf322418045f261f2817d06ac5cf24890e870ce5863c6434a8893f03d6eae4c.
//
// Solidity: event Challenge(address indexed _s, uint64 _e, uint8 _round, uint8 _qi)
func (_EProof *EProofFilterer) FilterChallenge(opts *bind.FilterOpts, _s []common.Address) (*EProofChallengeIterator, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "Challenge", _sRule)
	if err != nil {
		return nil, err
	}
	return &EProofChallengeIterator{contract: _EProof.contract, event: "Challenge", logs: logs, sub: sub}, nil
}

// WatchChallenge is a free log subscription operation binding the contract event 0x1cf322418045f261f2817d06ac5cf24890e870ce5863c6434a8893f03d6eae4c.
//
// Solidity: event Challenge(address indexed _s, uint64 _e, uint8 _round, uint8 _qi)
func (_EProof *EProofFilterer) WatchChallenge(opts *bind.WatchOpts, sink chan<- *EProofChallenge, _s []common.Address) (event.Subscription, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "Challenge", _sRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofChallenge)
				if err := _EProof.contract.UnpackLog(event, "Challenge", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseChallenge is a log parse operation binding the contract event 0x1cf322418045f261f2817d06ac5cf24890e870ce5863c6434a8893f03d6eae4c.
//
// Solidity: event Challenge(address indexed _s, uint64 _e, uint8 _round, uint8 _qi)
func (_EProof *EProofFilterer) ParseChallenge(log types.Log) (*EProofChallenge, error) {
	event := new(EProofChallenge)
	if err := _EProof.contract.UnpackLog(event, "Challenge", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofChallengeWindowUpdatedIterator is returned from FilterChallengeWindowUpdated and is used to iterate over the raw logs and unpacked data for ChallengeWindowUpdated events raised by the EProof contract.
type EProofChallengeWindowUpdatedIterator struct {
	Event *EProofChallengeWindowUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofChallengeWindowUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofChallengeWindowUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofChallengeWindowUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofChallengeWindowUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofChallengeWindowUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofChallengeWindowUpdated represents a ChallengeWindowUpdated event raised by the EProof contract.
type EProofChallengeWindowUpdated struct {
	NewWindow uint64
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterChallengeWindowUpdated is a free log retrieval operation binding the contract event 0xce2286f32dc51807a90ea28a2b1dfa1452124f7a449e22648bb03300c5079191.
//
// Solidity: event ChallengeWindowUpdated(uint64 newWindow)
func (_EProof *EProofFilterer) FilterChallengeWindowUpdated(opts *bind.FilterOpts) (*EProofChallengeWindowUpdatedIterator, error) {

	logs, sub, err := _EProof.contract.FilterLogs(opts, "ChallengeWindowUpdated")
	if err != nil {
		return nil, err
	}
	return &EProofChallengeWindowUpdatedIterator{contract: _EProof.contract, event: "ChallengeWindowUpdated", logs: logs, sub: sub}, nil
}

// WatchChallengeWindowUpdated is a free log subscription operation binding the contract event 0xce2286f32dc51807a90ea28a2b1dfa1452124f7a449e22648bb03300c5079191.
//
// Solidity: event ChallengeWindowUpdated(uint64 newWindow)
func (_EProof *EProofFilterer) WatchChallengeWindowUpdated(opts *bind.WatchOpts, sink chan<- *EProofChallengeWindowUpdated) (event.Subscription, error) {

	logs, sub, err := _EProof.contract.WatchLogs(opts, "ChallengeWindowUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofChallengeWindowUpdated)
				if err := _EProof.contract.UnpackLog(event, "ChallengeWindowUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseChallengeWindowUpdated is a log parse operation binding the contract event 0xce2286f32dc51807a90ea28a2b1dfa1452124f7a449e22648bb03300c5079191.
//
// Solidity: event ChallengeWindowUpdated(uint64 newWindow)
func (_EProof *EProofFilterer) ParseChallengeWindowUpdated(log types.Log) (*EProofChallengeWindowUpdated, error) {
	event := new(EProofChallengeWindowUpdated)
	if err := _EProof.contract.UnpackLog(event, "ChallengeWindowUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofFakeIterator is returned from FilterFake and is used to iterate over the raw logs and unpacked data for Fake events raised by the EProof contract.
type EProofFakeIterator struct {
	Event *EProofFake // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofFakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofFake)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofFake)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofFakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofFakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofFake represents a Fake event raised by the EProof contract.
type EProofFake struct {
	S   common.Address
	E   uint64
	Raw types.Log // Blockchain specific contextual infos
}

// FilterFake is a free log retrieval operation binding the contract event 0x0fcd3bb0ce91639d74185d625544f2b5714ecd14a6a6d9ccb65b2526e9ac12f5.
//
// Solidity: event Fake(address indexed _s, uint64 _e)
func (_EProof *EProofFilterer) FilterFake(opts *bind.FilterOpts, _s []common.Address) (*EProofFakeIterator, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "Fake", _sRule)
	if err != nil {
		return nil, err
	}
	return &EProofFakeIterator{contract: _EProof.contract, event: "Fake", logs: logs, sub: sub}, nil
}

// WatchFake is a free log subscription operation binding the contract event 0x0fcd3bb0ce91639d74185d625544f2b5714ecd14a6a6d9ccb65b2526e9ac12f5.
//
// Solidity: event Fake(address indexed _s, uint64 _e)
func (_EProof *EProofFilterer) WatchFake(opts *bind.WatchOpts, sink chan<- *EProofFake, _s []common.Address) (event.Subscription, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "Fake", _sRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofFake)
				if err := _EProof.contract.UnpackLog(event, "Fake", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFake is a log parse operation binding the contract event 0x0fcd3bb0ce91639d74185d625544f2b5714ecd14a6a6d9ccb65b2526e9ac12f5.
//
// Solidity: event Fake(address indexed _s, uint64 _e)
func (_EProof *EProofFilterer) ParseFake(log types.Log) (*EProofFake, error) {
	event := new(EProofFake)
	if err := _EProof.contract.UnpackLog(event, "Fake", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the EProof contract.
type EProofInitializedIterator struct {
	Event *EProofInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofInitialized represents a Initialized event raised by the EProof contract.
type EProofInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EProof *EProofFilterer) FilterInitialized(opts *bind.FilterOpts) (*EProofInitializedIterator, error) {

	logs, sub, err := _EProof.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &EProofInitializedIterator{contract: _EProof.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EProof *EProofFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *EProofInitialized) (event.Subscription, error) {

	logs, sub, err := _EProof.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofInitialized)
				if err := _EProof.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EProof *EProofFilterer) ParseInitialized(log types.Log) (*EProofInitialized, error) {
	event := new(EProofInitialized)
	if err := _EProof.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofLivenessPenaltyUpdatedIterator is returned from FilterLivenessPenaltyUpdated and is used to iterate over the raw logs and unpacked data for LivenessPenaltyUpdated events raised by the EProof contract.
type EProofLivenessPenaltyUpdatedIterator struct {
	Event *EProofLivenessPenaltyUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofLivenessPenaltyUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofLivenessPenaltyUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofLivenessPenaltyUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofLivenessPenaltyUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofLivenessPenaltyUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofLivenessPenaltyUpdated represents a LivenessPenaltyUpdated event raised by the EProof contract.
type EProofLivenessPenaltyUpdated struct {
	P   *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterLivenessPenaltyUpdated is a free log retrieval operation binding the contract event 0x593febc286f126feba9d8b93c56222e332843cbd3d524de87d7866e4531404a5.
//
// Solidity: event LivenessPenaltyUpdated(uint256 _p)
func (_EProof *EProofFilterer) FilterLivenessPenaltyUpdated(opts *bind.FilterOpts) (*EProofLivenessPenaltyUpdatedIterator, error) {

	logs, sub, err := _EProof.contract.FilterLogs(opts, "LivenessPenaltyUpdated")
	if err != nil {
		return nil, err
	}
	return &EProofLivenessPenaltyUpdatedIterator{contract: _EProof.contract, event: "LivenessPenaltyUpdated", logs: logs, sub: sub}, nil
}

// WatchLivenessPenaltyUpdated is a free log subscription operation binding the contract event 0x593febc286f126feba9d8b93c56222e332843cbd3d524de87d7866e4531404a5.
//
// Solidity: event LivenessPenaltyUpdated(uint256 _p)
func (_EProof *EProofFilterer) WatchLivenessPenaltyUpdated(opts *bind.WatchOpts, sink chan<- *EProofLivenessPenaltyUpdated) (event.Subscription, error) {

	logs, sub, err := _EProof.contract.WatchLogs(opts, "LivenessPenaltyUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofLivenessPenaltyUpdated)
				if err := _EProof.contract.UnpackLog(event, "LivenessPenaltyUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLivenessPenaltyUpdated is a log parse operation binding the contract event 0x593febc286f126feba9d8b93c56222e332843cbd3d524de87d7866e4531404a5.
//
// Solidity: event LivenessPenaltyUpdated(uint256 _p)
func (_EProof *EProofFilterer) ParseLivenessPenaltyUpdated(log types.Log) (*EProofLivenessPenaltyUpdated, error) {
	event := new(EProofLivenessPenaltyUpdated)
	if err := _EProof.contract.UnpackLog(event, "LivenessPenaltyUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofMinProveSecondsUpdatedIterator is returned from FilterMinProveSecondsUpdated and is used to iterate over the raw logs and unpacked data for MinProveSecondsUpdated events raised by the EProof contract.
type EProofMinProveSecondsUpdatedIterator struct {
	Event *EProofMinProveSecondsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofMinProveSecondsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofMinProveSecondsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofMinProveSecondsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofMinProveSecondsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofMinProveSecondsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofMinProveSecondsUpdated represents a MinProveSecondsUpdated event raised by the EProof contract.
type EProofMinProveSecondsUpdated struct {
	S   *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterMinProveSecondsUpdated is a free log retrieval operation binding the contract event 0x77de373e1d75f5e9a3b6524bbf31e465d4c8a74ef8662fd0169ecab84542fb8d.
//
// Solidity: event MinProveSecondsUpdated(uint256 _s)
func (_EProof *EProofFilterer) FilterMinProveSecondsUpdated(opts *bind.FilterOpts) (*EProofMinProveSecondsUpdatedIterator, error) {

	logs, sub, err := _EProof.contract.FilterLogs(opts, "MinProveSecondsUpdated")
	if err != nil {
		return nil, err
	}
	return &EProofMinProveSecondsUpdatedIterator{contract: _EProof.contract, event: "MinProveSecondsUpdated", logs: logs, sub: sub}, nil
}

// WatchMinProveSecondsUpdated is a free log subscription operation binding the contract event 0x77de373e1d75f5e9a3b6524bbf31e465d4c8a74ef8662fd0169ecab84542fb8d.
//
// Solidity: event MinProveSecondsUpdated(uint256 _s)
func (_EProof *EProofFilterer) WatchMinProveSecondsUpdated(opts *bind.WatchOpts, sink chan<- *EProofMinProveSecondsUpdated) (event.Subscription, error) {

	logs, sub, err := _EProof.contract.WatchLogs(opts, "MinProveSecondsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofMinProveSecondsUpdated)
				if err := _EProof.contract.UnpackLog(event, "MinProveSecondsUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMinProveSecondsUpdated is a log parse operation binding the contract event 0x77de373e1d75f5e9a3b6524bbf31e465d4c8a74ef8662fd0169ecab84542fb8d.
//
// Solidity: event MinProveSecondsUpdated(uint256 _s)
func (_EProof *EProofFilterer) ParseMinProveSecondsUpdated(log types.Log) (*EProofMinProveSecondsUpdated, error) {
	event := new(EProofMinProveSecondsUpdated)
	if err := _EProof.contract.UnpackLog(event, "MinProveSecondsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofProveIterator is returned from FilterProve and is used to iterate over the raw logs and unpacked data for Prove events raised by the EProof contract.
type EProofProveIterator struct {
	Event *EProofProve // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofProveIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofProve)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofProve)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofProveIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofProveIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofProve represents a Prove event raised by the EProof contract.
type EProofProve struct {
	S     common.Address
	E     uint64
	Round uint8
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterProve is a free log retrieval operation binding the contract event 0x074353199408473b546546e1626a6b8ac62ff72784909ac8d0708a73125484af.
//
// Solidity: event Prove(address indexed _s, uint64 _e, uint8 _round)
func (_EProof *EProofFilterer) FilterProve(opts *bind.FilterOpts, _s []common.Address) (*EProofProveIterator, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "Prove", _sRule)
	if err != nil {
		return nil, err
	}
	return &EProofProveIterator{contract: _EProof.contract, event: "Prove", logs: logs, sub: sub}, nil
}

// WatchProve is a free log subscription operation binding the contract event 0x074353199408473b546546e1626a6b8ac62ff72784909ac8d0708a73125484af.
//
// Solidity: event Prove(address indexed _s, uint64 _e, uint8 _round)
func (_EProof *EProofFilterer) WatchProve(opts *bind.WatchOpts, sink chan<- *EProofProve, _s []common.Address) (event.Subscription, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "Prove", _sRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofProve)
				if err := _EProof.contract.UnpackLog(event, "Prove", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProve is a log parse operation binding the contract event 0x074353199408473b546546e1626a6b8ac62ff72784909ac8d0708a73125484af.
//
// Solidity: event Prove(address indexed _s, uint64 _e, uint8 _round)
func (_EProof *EProofFilterer) ParseProve(log types.Log) (*EProofProve, error) {
	event := new(EProofProve)
	if err := _EProof.contract.UnpackLog(event, "Prove", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofQueueRefundIterator is returned from FilterQueueRefund and is used to iterate over the raw logs and unpacked data for QueueRefund events raised by the EProof contract.
type EProofQueueRefundIterator struct {
	Event *EProofQueueRefund // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofQueueRefundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofQueueRefund)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofQueueRefund)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofQueueRefundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofQueueRefundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofQueueRefund represents a QueueRefund event raised by the EProof contract.
type EProofQueueRefund struct {
	S      common.Address
	E      uint64
	Chaler common.Address
	Pos    *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterQueueRefund is a free log retrieval operation binding the contract event 0x21a737a14d136a14d054800d70bb1e7ba2e21acf81cb21da436627473b7963fc.
//
// Solidity: event QueueRefund(address indexed _s, uint64 _e, address indexed _chaler, uint256 _pos)
func (_EProof *EProofFilterer) FilterQueueRefund(opts *bind.FilterOpts, _s []common.Address, _chaler []common.Address) (*EProofQueueRefundIterator, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	var _chalerRule []interface{}
	for _, _chalerItem := range _chaler {
		_chalerRule = append(_chalerRule, _chalerItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "QueueRefund", _sRule, _chalerRule)
	if err != nil {
		return nil, err
	}
	return &EProofQueueRefundIterator{contract: _EProof.contract, event: "QueueRefund", logs: logs, sub: sub}, nil
}

// WatchQueueRefund is a free log subscription operation binding the contract event 0x21a737a14d136a14d054800d70bb1e7ba2e21acf81cb21da436627473b7963fc.
//
// Solidity: event QueueRefund(address indexed _s, uint64 _e, address indexed _chaler, uint256 _pos)
func (_EProof *EProofFilterer) WatchQueueRefund(opts *bind.WatchOpts, sink chan<- *EProofQueueRefund, _s []common.Address, _chaler []common.Address) (event.Subscription, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	var _chalerRule []interface{}
	for _, _chalerItem := range _chaler {
		_chalerRule = append(_chalerRule, _chalerItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "QueueRefund", _sRule, _chalerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofQueueRefund)
				if err := _EProof.contract.UnpackLog(event, "QueueRefund", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseQueueRefund is a log parse operation binding the contract event 0x21a737a14d136a14d054800d70bb1e7ba2e21acf81cb21da436627473b7963fc.
//
// Solidity: event QueueRefund(address indexed _s, uint64 _e, address indexed _chaler, uint256 _pos)
func (_EProof *EProofFilterer) ParseQueueRefund(log types.Log) (*EProofQueueRefund, error) {
	event := new(EProofQueueRefund)
	if err := _EProof.contract.UnpackLog(event, "QueueRefund", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofQueuedIterator is returned from FilterQueued and is used to iterate over the raw logs and unpacked data for Queued events raised by the EProof contract.
type EProofQueuedIterator struct {
	Event *EProofQueued // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofQueuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofQueued)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofQueued)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofQueuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofQueuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofQueued represents a Queued event raised by the EProof contract.
type EProofQueued struct {
	S      common.Address
	E      uint64
	Chaler common.Address
	Sum    bool
	Pos    *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterQueued is a free log retrieval operation binding the contract event 0xa61026e4a190448121d1223133f6f4a5e13b8ce616a615aac0be9aaeaa6e2071.
//
// Solidity: event Queued(address indexed _s, uint64 _e, address indexed _chaler, bool _sum, uint256 _pos)
func (_EProof *EProofFilterer) FilterQueued(opts *bind.FilterOpts, _s []common.Address, _chaler []common.Address) (*EProofQueuedIterator, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	var _chalerRule []interface{}
	for _, _chalerItem := range _chaler {
		_chalerRule = append(_chalerRule, _chalerItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "Queued", _sRule, _chalerRule)
	if err != nil {
		return nil, err
	}
	return &EProofQueuedIterator{contract: _EProof.contract, event: "Queued", logs: logs, sub: sub}, nil
}

// WatchQueued is a free log subscription operation binding the contract event 0xa61026e4a190448121d1223133f6f4a5e13b8ce616a615aac0be9aaeaa6e2071.
//
// Solidity: event Queued(address indexed _s, uint64 _e, address indexed _chaler, bool _sum, uint256 _pos)
func (_EProof *EProofFilterer) WatchQueued(opts *bind.WatchOpts, sink chan<- *EProofQueued, _s []common.Address, _chaler []common.Address) (event.Subscription, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	var _chalerRule []interface{}
	for _, _chalerItem := range _chaler {
		_chalerRule = append(_chalerRule, _chalerItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "Queued", _sRule, _chalerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofQueued)
				if err := _EProof.contract.UnpackLog(event, "Queued", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseQueued is a log parse operation binding the contract event 0xa61026e4a190448121d1223133f6f4a5e13b8ce616a615aac0be9aaeaa6e2071.
//
// Solidity: event Queued(address indexed _s, uint64 _e, address indexed _chaler, bool _sum, uint256 _pos)
func (_EProof *EProofFilterer) ParseQueued(log types.Log) (*EProofQueued, error) {
	event := new(EProofQueued)
	if err := _EProof.contract.UnpackLog(event, "Queued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the EProof contract.
type EProofRoleAdminChangedIterator struct {
	Event *EProofRoleAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofRoleAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofRoleAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofRoleAdminChanged represents a RoleAdminChanged event raised by the EProof contract.
type EProofRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_EProof *EProofFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*EProofRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &EProofRoleAdminChangedIterator{contract: _EProof.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_EProof *EProofFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *EProofRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofRoleAdminChanged)
				if err := _EProof.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_EProof *EProofFilterer) ParseRoleAdminChanged(log types.Log) (*EProofRoleAdminChanged, error) {
	event := new(EProofRoleAdminChanged)
	if err := _EProof.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the EProof contract.
type EProofRoleGrantedIterator struct {
	Event *EProofRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofRoleGranted represents a RoleGranted event raised by the EProof contract.
type EProofRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_EProof *EProofFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*EProofRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &EProofRoleGrantedIterator{contract: _EProof.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_EProof *EProofFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *EProofRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofRoleGranted)
				if err := _EProof.contract.UnpackLog(event, "RoleGranted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_EProof *EProofFilterer) ParseRoleGranted(log types.Log) (*EProofRoleGranted, error) {
	event := new(EProofRoleGranted)
	if err := _EProof.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the EProof contract.
type EProofRoleRevokedIterator struct {
	Event *EProofRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofRoleRevoked represents a RoleRevoked event raised by the EProof contract.
type EProofRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_EProof *EProofFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*EProofRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &EProofRoleRevokedIterator{contract: _EProof.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_EProof *EProofFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *EProofRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofRoleRevoked)
				if err := _EProof.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_EProof *EProofFilterer) ParseRoleRevoked(log types.Log) (*EProofRoleRevoked, error) {
	event := new(EProofRoleRevoked)
	if err := _EProof.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofSetBasePenaltyIterator is returned from FilterSetBasePenalty and is used to iterate over the raw logs and unpacked data for SetBasePenalty events raised by the EProof contract.
type EProofSetBasePenaltyIterator struct {
	Event *EProofSetBasePenalty // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofSetBasePenaltyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofSetBasePenalty)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofSetBasePenalty)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofSetBasePenaltyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofSetBasePenaltyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofSetBasePenalty represents a SetBasePenalty event raised by the EProof contract.
type EProofSetBasePenalty struct {
	Old *big.Int
	New *big.Int
	Raw types.Log // Blockchain specific contextual infos
}

// FilterSetBasePenalty is a free log retrieval operation binding the contract event 0x5a4f7713dccfa98812f9ad635126174f037d6138f8d0cb25c7318a43bccd83b8.
//
// Solidity: event SetBasePenalty(uint256 _old, uint256 _new)
func (_EProof *EProofFilterer) FilterSetBasePenalty(opts *bind.FilterOpts) (*EProofSetBasePenaltyIterator, error) {

	logs, sub, err := _EProof.contract.FilterLogs(opts, "SetBasePenalty")
	if err != nil {
		return nil, err
	}
	return &EProofSetBasePenaltyIterator{contract: _EProof.contract, event: "SetBasePenalty", logs: logs, sub: sub}, nil
}

// WatchSetBasePenalty is a free log subscription operation binding the contract event 0x5a4f7713dccfa98812f9ad635126174f037d6138f8d0cb25c7318a43bccd83b8.
//
// Solidity: event SetBasePenalty(uint256 _old, uint256 _new)
func (_EProof *EProofFilterer) WatchSetBasePenalty(opts *bind.WatchOpts, sink chan<- *EProofSetBasePenalty) (event.Subscription, error) {

	logs, sub, err := _EProof.contract.WatchLogs(opts, "SetBasePenalty")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofSetBasePenalty)
				if err := _EProof.contract.UnpackLog(event, "SetBasePenalty", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSetBasePenalty is a log parse operation binding the contract event 0x5a4f7713dccfa98812f9ad635126174f037d6138f8d0cb25c7318a43bccd83b8.
//
// Solidity: event SetBasePenalty(uint256 _old, uint256 _new)
func (_EProof *EProofFilterer) ParseSetBasePenalty(log types.Log) (*EProofSetBasePenalty, error) {
	event := new(EProofSetBasePenalty)
	if err := _EProof.contract.UnpackLog(event, "SetBasePenalty", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofSubmitIterator is returned from FilterSubmit and is used to iterate over the raw logs and unpacked data for Submit events raised by the EProof contract.
type EProofSubmitIterator struct {
	Event *EProofSubmit // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofSubmitIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofSubmit)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofSubmit)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofSubmitIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofSubmitIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofSubmit represents a Submit event raised by the EProof contract.
type EProofSubmit struct {
	S   common.Address
	E   uint64
	Raw types.Log // Blockchain specific contextual infos
}

// FilterSubmit is a free log retrieval operation binding the contract event 0x98e23f0b72b943d75df730f1b4c0fbb9baffa041d18e1819f2d851a5c2c1c444.
//
// Solidity: event Submit(address indexed _s, uint64 _e)
func (_EProof *EProofFilterer) FilterSubmit(opts *bind.FilterOpts, _s []common.Address) (*EProofSubmitIterator, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "Submit", _sRule)
	if err != nil {
		return nil, err
	}
	return &EProofSubmitIterator{contract: _EProof.contract, event: "Submit", logs: logs, sub: sub}, nil
}

// WatchSubmit is a free log subscription operation binding the contract event 0x98e23f0b72b943d75df730f1b4c0fbb9baffa041d18e1819f2d851a5c2c1c444.
//
// Solidity: event Submit(address indexed _s, uint64 _e)
func (_EProof *EProofFilterer) WatchSubmit(opts *bind.WatchOpts, sink chan<- *EProofSubmit, _s []common.Address) (event.Subscription, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "Submit", _sRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofSubmit)
				if err := _EProof.contract.UnpackLog(event, "Submit", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSubmit is a log parse operation binding the contract event 0x98e23f0b72b943d75df730f1b4c0fbb9baffa041d18e1819f2d851a5c2c1c444.
//
// Solidity: event Submit(address indexed _s, uint64 _e)
func (_EProof *EProofFilterer) ParseSubmit(log types.Log) (*EProofSubmit, error) {
	event := new(EProofSubmit)
	if err := _EProof.contract.UnpackLog(event, "Submit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofSubmitGraceUpdatedIterator is returned from FilterSubmitGraceUpdated and is used to iterate over the raw logs and unpacked data for SubmitGraceUpdated events raised by the EProof contract.
type EProofSubmitGraceUpdatedIterator struct {
	Event *EProofSubmitGraceUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofSubmitGraceUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofSubmitGraceUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofSubmitGraceUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofSubmitGraceUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofSubmitGraceUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofSubmitGraceUpdated represents a SubmitGraceUpdated event raised by the EProof contract.
type EProofSubmitGraceUpdated struct {
	G   uint64
	Raw types.Log // Blockchain specific contextual infos
}

// FilterSubmitGraceUpdated is a free log retrieval operation binding the contract event 0x4a42c1434dfd3a44b0fa036e82bd76be8026bac654ddbfa9b329247e5dfb85a1.
//
// Solidity: event SubmitGraceUpdated(uint64 _g)
func (_EProof *EProofFilterer) FilterSubmitGraceUpdated(opts *bind.FilterOpts) (*EProofSubmitGraceUpdatedIterator, error) {

	logs, sub, err := _EProof.contract.FilterLogs(opts, "SubmitGraceUpdated")
	if err != nil {
		return nil, err
	}
	return &EProofSubmitGraceUpdatedIterator{contract: _EProof.contract, event: "SubmitGraceUpdated", logs: logs, sub: sub}, nil
}

// WatchSubmitGraceUpdated is a free log subscription operation binding the contract event 0x4a42c1434dfd3a44b0fa036e82bd76be8026bac654ddbfa9b329247e5dfb85a1.
//
// Solidity: event SubmitGraceUpdated(uint64 _g)
func (_EProof *EProofFilterer) WatchSubmitGraceUpdated(opts *bind.WatchOpts, sink chan<- *EProofSubmitGraceUpdated) (event.Subscription, error) {

	logs, sub, err := _EProof.contract.WatchLogs(opts, "SubmitGraceUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofSubmitGraceUpdated)
				if err := _EProof.contract.UnpackLog(event, "SubmitGraceUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSubmitGraceUpdated is a log parse operation binding the contract event 0x4a42c1434dfd3a44b0fa036e82bd76be8026bac654ddbfa9b329247e5dfb85a1.
//
// Solidity: event SubmitGraceUpdated(uint64 _g)
func (_EProof *EProofFilterer) ParseSubmitGraceUpdated(log types.Log) (*EProofSubmitGraceUpdated, error) {
	event := new(EProofSubmitGraceUpdated)
	if err := _EProof.contract.UnpackLog(event, "SubmitGraceUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofSubmitV2Iterator is returned from FilterSubmitV2 and is used to iterate over the raw logs and unpacked data for SubmitV2 events raised by the EProof contract.
type EProofSubmitV2Iterator struct {
	Event *EProofSubmitV2 // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofSubmitV2Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofSubmitV2)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofSubmitV2)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofSubmitV2Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofSubmitV2Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofSubmitV2 represents a SubmitV2 event raised by the EProof contract.
type EProofSubmitV2 struct {
	S     common.Address
	E     uint64
	Com   []byte
	Proof []byte
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterSubmitV2 is a free log retrieval operation binding the contract event 0xde4d423951c4e24c416add657ed7786363fb87568b34c74b2d2d21d5ea545243.
//
// Solidity: event SubmitV2(address indexed _s, uint64 _e, bytes _com, bytes _proof)
func (_EProof *EProofFilterer) FilterSubmitV2(opts *bind.FilterOpts, _s []common.Address) (*EProofSubmitV2Iterator, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "SubmitV2", _sRule)
	if err != nil {
		return nil, err
	}
	return &EProofSubmitV2Iterator{contract: _EProof.contract, event: "SubmitV2", logs: logs, sub: sub}, nil
}

// WatchSubmitV2 is a free log subscription operation binding the contract event 0xde4d423951c4e24c416add657ed7786363fb87568b34c74b2d2d21d5ea545243.
//
// Solidity: event SubmitV2(address indexed _s, uint64 _e, bytes _com, bytes _proof)
func (_EProof *EProofFilterer) WatchSubmitV2(opts *bind.WatchOpts, sink chan<- *EProofSubmitV2, _s []common.Address) (event.Subscription, error) {

	var _sRule []interface{}
	for _, _sItem := range _s {
		_sRule = append(_sRule, _sItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "SubmitV2", _sRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofSubmitV2)
				if err := _EProof.contract.UnpackLog(event, "SubmitV2", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSubmitV2 is a log parse operation binding the contract event 0xde4d423951c4e24c416add657ed7786363fb87568b34c74b2d2d21d5ea545243.
//
// Solidity: event SubmitV2(address indexed _s, uint64 _e, bytes _com, bytes _proof)
func (_EProof *EProofFilterer) ParseSubmitV2(log types.Log) (*EProofSubmitV2, error) {
	event := new(EProofSubmitV2)
	if err := _EProof.contract.UnpackLog(event, "SubmitV2", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EProofUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the EProof contract.
type EProofUpgradedIterator struct {
	Event *EProofUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *EProofUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EProofUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(EProofUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *EProofUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EProofUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EProofUpgraded represents a Upgraded event raised by the EProof contract.
type EProofUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_EProof *EProofFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*EProofUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _EProof.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &EProofUpgradedIterator{contract: _EProof.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_EProof *EProofFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *EProofUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _EProof.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EProofUpgraded)
				if err := _EProof.contract.UnpackLog(event, "Upgraded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_EProof *EProofFilterer) ParseUpgraded(log types.Log) (*EProofUpgraded, error) {
	event := new(EProofUpgraded)
	if err := _EProof.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
