package contract

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	com "github.com/unibaseio/da-sdk-go/contract/common"
	"github.com/unibaseio/da-sdk-go/contract/v2/go/node"
	"github.com/unibaseio/da-sdk-go/contract/v2/go/plonk/rsone"
	"github.com/unibaseio/da-sdk-go/contract/v2/go/token"
	"github.com/unibaseio/da-sdk-go/lib/bls"
	"github.com/unibaseio/da-sdk-go/lib/types"
	"github.com/unibaseio/da-sdk-go/lib/utils"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	etypes "github.com/ethereum/go-ethereum/core/types"
)

// CurrentProofVersion is the proof-format version this client generates (V6-B2).
// It is passed to the on-chain prove functions, which dispatch to the verifier
// registered for that version — so a future circuit upgrade bumps this + registers
// a new verifier, while proofs from old clients keep verifying against version 1.
const CurrentProofVersion uint8 = 1

// waitForAllowance polls until the RPC observes owner's token allowance for
// spender to be at least min. Guards against RPC read-after-write lag on
// load-balanced endpoints (e.g. Alchemy on base-sepolia): an Approve tx can be
// mined (CheckTx confirms it) yet the very next estimateGas / eth_call land on
// a replica that hasn't caught up, read a stale allowance of 0, and revert the
// in-contract safeTransferFrom with "execution reverted". CheckTx confirms the
// tx is mined; this confirms the read side caught up. Mirrors waitForCode in
// contract/deploy/deploy_v2.go, which fixed the same race for a fresh proxy.
func (c *ContractManage) waitForAllowance(ctx context.Context, ti *token.Token, owner, spender common.Address, min *big.Int) error {
	for i := 0; i < 30; i++ {
		cur, err := ti.Allowance(&bind.CallOpts{Context: ctx, From: owner}, owner, spender)
		if err == nil && cur.Cmp(min) >= 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for allowance %s -> %s aborted: %w", owner.Hex(), spender.Hex(), ctx.Err())
		case <-time.After(2 * time.Second):
		}
	}
	return fmt.Errorf("timed out waiting for allowance %s -> %s >= %s", owner.Hex(), spender.Hex(), min.String())
}

// Attest records this validator's on-chain liveness for the given epoch in the
// reward pool (FixB+A2). No-op if the pool address isn't configured.
func (c *ContractManage) Attest(epoch uint64) error {
	if c.ValidatorRewardAddr == (common.Address{}) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancel()
	vi, err := c.NewValidatorReward(ctx)
	if err != nil {
		return err
	}
	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return vi.Attest(au, epoch)
	})
	if err != nil {
		return err
	}
	return c.CheckTx(tx.Hash())
}

// Claim pulls this validator's allocated reward from the pool. No-op if the
// pool address isn't configured.
func (c *ContractManage) Claim() error {
	if c.ValidatorRewardAddr == (common.Address{}) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancel()
	vi, err := c.NewValidatorReward(ctx)
	if err != nil {
		return err
	}
	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return vi.Claim(au)
	})
	if err != nil {
		return err
	}
	return c.CheckTx(tx.Hash())
}

// AddPieceCost is the exact token amount AddPiece locks (IncreaseAllowance) for
// a piece, in wei. Single source of truth shared by AddPiece (v1) and the hub
// /api/seal v2 path (which must return a cost matching what the contract locks,
// or the client's IncreaseAllowance underfunds and addPiece reverts). pc.Start/
// Expire/Price must already be resolved (non-zero).
func AddPieceCost(pc types.PieceCore) *big.Int {
	_size := 1 + (pc.Size-1)/(31*int64(pc.Policy.K))
	_size = 1 + (_size-1)/(32*1024)

	val := big.NewInt(int64(pc.Expire-pc.Start) * _size)
	val.Mul(val, pc.Price)
	val.Add(val, big.NewInt(int64(com.DefaultStreamPrice)))
	val.Mul(val, big.NewInt(int64(pc.Policy.N)))
	return val
}

func (c *ContractManage) UpdateEpoch() (uint64, error) {
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	ei, err := c.NewEpoch(ctx)
	if err != nil {
		return 0, err
	}

	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return ei.Check(au)
	})
	if err != nil {
		return 0, err
	}
	err = c.CheckTx(tx.Hash())
	if err != nil {
		return 0, err
	}

	return ei.Current(&bind.CallOpts{From: c.From(), Context: ctx})
}

func (c *ContractManage) RegisterNode(_typ uint8, val *big.Int) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()
	ni, err := c.NewNode(ctx)
	if err != nil {
		return err
	}

	ti, err := c.NewToken(ctx)
	if err != nil {
		return err
	}

	// Decide whether a tx is needed before reserving a nonce: an early return
	// after reserving a nonce left a gap that stalled every later tx (every store
	// startup took this path on an already-active node).
	from := c.From()
	if val == nil {
		isActive, _, err := ni.Check(&bind.CallOpts{From: from, Context: ctx}, from, _typ)
		if err == nil && isActive {
			com.Logger.Debugf("%s already pledge enough money in type %d", from, _typ)
			return nil
		}

		pval, err := ni.MinStakeOf(&bind.CallOpts{From: from, Context: ctx}, _typ)
		if err != nil {
			return err
		}
		pinfo, err := ni.NodeInfoOf(&bind.CallOpts{From: from, Context: ctx}, from)
		if err != nil {
			return err
		}

		pinfo.StakedAmount.Sub(pinfo.StakedAmount, pinfo.LockedAmount)

		if pval.Cmp(pinfo.StakedAmount) > 0 {
			pval.Sub(pval, pinfo.StakedAmount)
			val = pval
		} else {
			// Enough stake but inactive (terminated, or the minimum was lowered
			// after a slash): Node only (re)activates inside stake(), so stake
			// zero to flip it back instead of returning with the node still off.
			com.Logger.Debug("stake already covers the minimum; re-activating")
			val = big.NewInt(0)
		}
	}

	if val.Cmp(big.NewInt(0)) < 0 {
		return fmt.Errorf("negative value")
	}

	com.Logger.Debug("register node: ", from, val)
	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return ti.Approve(au, c.NodeAddr, val)
	})
	if err != nil {
		return err
	}
	err = c.CheckTx(tx.Hash())
	if err != nil {
		return err
	}
	// Wait for the RPC to observe the approve before Stake reads the allowance
	// on a possibly-stale replica. See waitForAllowance.
	if err = c.waitForAllowance(ctx, ti, from, c.NodeAddr, val); err != nil {
		return err
	}
	tx, err = c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return ni.Stake(au, _typ, val)
	})
	if err != nil {
		return err
	}
	err = c.CheckTx(tx.Hash())
	if err != nil {
		return err
	}
	return c.waitForActive(ctx, ni, from, _typ)
}

// waitForActive polls Node.check after a stake until the node reads active.
// Right after the stake is mined a lagging RPC replica can still report the
// old (inactive) state; deciding on the first read logged false failures.
func (c *ContractManage) waitForActive(ctx context.Context, ni *node.Node, addr common.Address, _typ uint8) error {
	var lastErr error
	for i := 0; i < 15; i++ {
		active, _, err := ni.Check(&bind.CallOpts{Context: ctx, From: addr}, addr, _typ)
		if err == nil && active {
			return nil
		}
		if err != nil {
			lastErr = err
		} else {
			lastErr = nodeStatusErr(false, addr, _typ)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for node active: %w (last: %v)", ctx.Err(), lastErr)
		case <-time.After(2 * time.Second):
		}
	}
	return lastErr
}

// AddPiece registers a piece on-chain (IncreaseAllowance + addPiece) under the
// default 3-minute budget. See AddPieceCtx for a caller-supplied deadline.
func (c *ContractManage) AddPiece(pc types.PieceCore) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return c.addPieceImpl(ctx, pc, nil)
}

// AddPieceCtx is AddPiece with a caller-supplied context. ctx bounds the whole
// flow — the contract-binding calls AND the two CheckTx receipt waits (which
// previously escaped AddPiece's own timeout). A synchronous HTTP handler passes
// a short ctx so a stuck tx can't hold the request open; on ctx expiry the blob
// is already staged, so the (idempotent) seal can be retried to confirm.
func (c *ContractManage) AddPieceCtx(ctx context.Context, pc types.PieceCore) (string, error) {
	return c.addPieceImpl(ctx, pc, nil)
}

// AddPieceFor submits a piece sponsored by this account (the payer / relayer)
// but attributed on-chain to `owner` (the end user) via the contract's
// addPieceFor. This account must hold RELAYER_ROLE on the Piece contract. Used
// by the hub's sponsored /api/seal path so piece.owner reflects the real user.
func (c *ContractManage) AddPieceFor(pc types.PieceCore, owner common.Address) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	return c.addPieceImpl(ctx, pc, &owner)
}

// addPieceImpl is the shared body: owner==nil -> addPiece (self), owner!=nil ->
// addPieceFor (sponsored, attributed to *owner). ctx bounds the binding calls +
// both CheckTx receipt waits. Payment is always pulled from this account.
func (c *ContractManage) addPieceImpl(ctx context.Context, pc types.PieceCore, owner *common.Address) (string, error) {
	com.Logger.Debug("add piece: ", pc)

	ce, err := c.GetEpoch()
	if err != nil {
		return "", err
	}

	if pc.Expire == 0 {
		pc.Start = ce
		pc.Expire = ce + uint64(com.DefaultStoreEpoch)
	}
	if pc.Price == nil {
		pc.Price = big.NewInt(int64(com.DefaultReplicaPrice))
	}

	val := AddPieceCost(pc)
	com.Logger.Debug("submitpiece val: ", utils.FormatEth(val))

	from := c.From()
	ti, err := c.NewToken(ctx)
	if err != nil {
		return "", err
	}

	gtoken := c.BalanceOf(from)
	com.Logger.Debug("submitpiece0: ", gtoken)

	// Hold payMu until the addPiece has mined, not just been sent: a nonce
	// released by a failed send can be reused below ours, so mining order alone
	// does not keep another approve from landing between ours and our addPiece.
	// ponytail: Lock is not ctx-aware; the wait is bounded by the holder's ctx
	// (3 min default), and a ctx that expired while waiting stops here unsent.
	c.payMu.Lock()
	defer c.payMu.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}

	// ctx reaches the send too: a cancelled ctx aborts its EstimateGas
	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return ti.Approve(au, c.PieceAddr, val)
	})
	if err != nil {
		return "", err
	}
	err = c.CheckTxCtx(ctx, tx.Hash())
	if err != nil {
		return "", err
	}
	// Wait for the RPC's read side to observe the approve before addPiece's
	// estimateGas reads the allowance (else a stale replica reverts the
	// in-contract safeTransferFrom). See waitForAllowance.
	if err = c.waitForAllowance(ctx, ti, from, c.PieceAddr, val); err != nil {
		return "", err
	}

	fi, err := c.NewPiece(ctx)
	if err != nil {
		return "", err
	}

	pb, err := com.G1StringInSolidity(pc.Name)
	if err != nil {
		return "", err
	}

	com.Logger.Debug("add piece: ", pc)
	com.Logger.Debug("submitpiece1: ", c.BalanceOf(from))
	tx, err = c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		if owner != nil {
			return fi.AddPieceFor(au, *owner, pb, pc.Price, uint64(pc.Size), pc.Expire, pc.Policy.N, pc.Policy.K, pc.Streamer)
		}
		return fi.AddPiece(au, pb, pc.Price, uint64(pc.Size), pc.Expire, pc.Policy.N, pc.Policy.K, pc.Streamer)
	})
	if err != nil {
		return "", err
	}
	err = c.CheckTxCtx(ctx, tx.Hash())
	if err != nil {
		return "", err
	}
	com.Logger.Debug("submitpiece2: ", c.BalanceOf(from))
	com.Logger.Debug("submitpiece cost: ", utils.FormatEth(gtoken.Sub(gtoken, c.BalanceOf(from))))

	return tx.Hash().String(), nil
}

func (c *ContractManage) AddReplica(rc types.ReplicaCore, pf []byte) error {
	com.Logger.Debug("add replica: ", rc)
	rb, err := com.G1StringInSolidity(rc.Name)
	if err != nil {
		return err
	}
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()
	fi, err := c.NewPiece(ctx)
	if err != nil {
		return err
	}

	from := c.From()
	pbyte, err := com.G1StringInSolidity(rc.Piece)
	if err != nil {
		return err
	}
	_pi, err := fi.GetPIndex(&bind.CallOpts{From: from, Context: ctx}, pbyte)
	if err != nil {
		return err
	}

	if _pi == 0 {
		return fmt.Errorf("%s is not on chain", rc.Piece)
	}

	_ri, err := fi.GetRIndex(&bind.CallOpts{From: from, Context: ctx}, rb)
	if err != nil {
		return err
	}

	if _ri > 0 {
		return fmt.Errorf("%s is already on chain", rc.Name)
	}

	gtoken := c.BalanceOf(from)
	com.Logger.Debug("add replica: ", _pi, rc)
	com.Logger.Debug("submitreplica0: ", gtoken)
	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return fi.AddReplica(au, rb, _pi, rc.Index, pf)
	})
	if err != nil {
		return err
	}
	err = c.CheckTx(tx.Hash())
	if err != nil {
		return err
	}
	com.Logger.Debug("submitreplica1: ", c.BalanceOf(from))
	com.Logger.Debug("submitreplica cost: ", utils.FormatEth(gtoken.Sub(gtoken, c.BalanceOf(from))))

	return nil
}

func (c *ContractManage) UpdateStore(store common.Address) error {
	com.Logger.Debug("update store: ", store)

	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	fi, err := c.NewPiece(ctx)
	if err != nil {
		return err
	}

	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return fi.CheckStore(au, store)
	})
	if err != nil {
		return err
	}

	err = c.CheckTx(tx.Hash())
	if err != nil {
		return err
	}

	return nil
}

// g1OrHex decodes a G1 name to its Solidity encoding, accepting raw hex too.
func g1OrHex(s string) ([]byte, error) {
	b, err := com.G1StringInSolidity(s)
	if err == nil {
		return b, nil
	}
	return hex.DecodeString(s)
}

// approvePenalty approves spender for the challenge stake (its basePenalty, read
// from the chain) and waits until the
// RPC's read side sees the allowance (else a stale replica reverts the
// challenge's safeTransferFrom). See waitForAllowance.
func (c *ContractManage) approvePenalty(ctx context.Context, spender common.Address) error {
	stake, err := c.challengeStake(ctx, spender)
	if err != nil {
		return err
	}
	ti, err := c.NewToken(ctx)
	if err != nil {
		return err
	}
	tx, err := c.sendTx(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return ti.Approve(au, spender, stake)
	})
	if err != nil {
		return err
	}
	if err = c.CheckTx(tx.Hash()); err != nil {
		return err
	}
	return c.waitForAllowance(ctx, ti, c.From(), spender, stake)
}

// sendAndWait sends one transaction through sendTx and waits for it to be mined.
func (c *ContractManage) sendAndWait(ctx context.Context, build func(*bind.TransactOpts) (*etypes.Transaction, error)) error {
	tx, err := c.sendTx(ctx, build)
	if err != nil {
		return err
	}
	return c.CheckTx(tx.Hash())
}

func (c *ContractManage) ChallengeRS(_pn, _rn string, _pri uint8) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()

	pname, err := g1OrHex(_pn)
	if err != nil {
		return err
	}
	rname, err := g1OrHex(_rn)
	if err != nil {
		return err
	}
	rsp, err := c.NewRSProof(ctx)
	if err != nil {
		return err
	}

	if err := c.approvePenalty(ctx, c.RSProofAddr); err != nil {
		return err
	}

	com.Logger.Debug("challenge rs proof: ", _rn, _pn, _pri)
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return rsp.Challenge(au, pname, rname, _pri)
	})
}

// ProveRS answers an RS challenge with an outer proof of RSOne version ver —
// the version the replica's stored inner proof was made with.
func (c *ContractManage) ProveRS(ver uint8, _pn, _rn string, _pri uint8, _pf []byte) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()
	rsp, err := c.NewRSProof(ctx)
	if err != nil {
		return err
	}

	pname, err := com.G1StringInSolidity(_pn)
	if err != nil {
		return err
	}

	rname, err := com.G1StringInSolidity(_rn)
	if err != nil {
		return err
	}

	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return rsp.Prove(au, pname, rname, _pri, ver, _pf)
	})
}

func (c *ContractManage) CheckRSChallenge(_pn, _rn string, _pri uint8) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	rsp, err := c.NewRSProof(ctx)
	if err != nil {
		return err
	}

	pname, err := g1OrHex(_pn)
	if err != nil {
		return err
	}
	rname, err := g1OrHex(_rn)
	if err != nil {
		return err
	}

	piece, err := c.NewPiece(ctx)
	if err != nil {
		return err
	}

	from := c.From()
	_pi, err := piece.GetPIndex(&bind.CallOpts{From: from, Context: ctx}, pname)
	if err != nil {
		return err
	}

	_ri, err := piece.GetRIndex(&bind.CallOpts{From: from, Context: ctx}, rname)
	if err != nil {
		return err
	}

	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return rsp.Check(au, _pi, _ri, _pri)
	})
}

func (c *ContractManage) SubmitProof(_ep uint64, _pf bls.EpochProof) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	pi, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	_sum := com.G1InSolidity(_pf.Sum)
	_pfb := com.G1InSolidity(_pf.H)
	_frb := com.FrInSolidity(_pf.ClaimedValue)
	_pfb = append(_pfb, _frb...)

	from := c.From()
	gtoken := c.BalanceOf(from)
	com.Logger.Debug("submit epoch proof: ", from, _ep)
	com.Logger.Debug("submitproof0: ", gtoken)
	err = c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.Submit(au, _ep, _sum, _pfb)
	})
	if err != nil {
		return err
	}
	com.Logger.Debug("submitproof1: ", c.BalanceOf(from))
	com.Logger.Debug("submitproof cost: ", utils.FormatEth(gtoken.Sub(gtoken, c.BalanceOf(from))))
	return nil
}

func (c *ContractManage) ChallengeKZG(addr common.Address, _ep uint64) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()

	pi, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	if err := c.approvePenalty(ctx, c.EProofAddr); err != nil {
		return err
	}

	com.Logger.Debug("challenge eproof: ", addr, _ep)
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.ChalKZG(au, addr, _ep)
	})
}

func (c *ContractManage) ProveKZG(_ep uint64, _wroot []byte, _pf []byte) error {
	if len(_wroot) != 32 {
		return fmt.Errorf("invalid witness root length")
	}

	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()
	pi, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	var _wt [32]byte
	copy(_wt[:], _wroot)

	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.ProveKZG(au, _ep, _wt, CurrentProofVersion, _pf)
	})
}

func (c *ContractManage) ChallengeSum(addr common.Address, _ep uint64, _qIndex uint8, sum string) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()

	pi, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	if len(sum) > 0 {
		_sum, err := g1OrHex(sum)
		if err != nil {
			return err
		}
		if err := c.approvePenalty(ctx, c.EProofAddr); err != nil {
			return err
		}
		com.Logger.Debug("challenge eproof sum0: ", addr, _ep)
		return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
			return pi.Challenge(au, addr, _ep, _sum)
		})
	}

	com.Logger.Debug("challenge eproof sum: ", addr, _ep, _qIndex)
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.ChalCom(au, addr, _ep, _qIndex)
	})
}

func (c *ContractManage) ProveSum(_ep uint64, coms []bls.G1, _pf []byte) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()

	pi, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	_coms := make([][]byte, len(coms))
	for i := 0; i < len(coms); i++ {
		_coms[i] = com.G1InSolidity(coms[i])
	}

	// No approve: EProof.proveCom / EVerify.proveCom move no tokens. It used to
	// send one anyway — a second tx per bisection round that could fail or
	// stall the answer inside its window (audit 2026-10-13 F7).
	com.Logger.Debug("prove eproof sum: ", c.From(), _ep)
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.ProveCom(au, _ep, _coms, CurrentProofVersion, _pf)
	})
}

func (c *ContractManage) ChallengeOne(addr common.Address, _ep uint64, _qIndex uint8) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()

	pi, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	com.Logger.Debug("challenge eproof one: ", addr, _ep, _qIndex)
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.ChalOne(au, addr, _ep, _qIndex)
	})
}

func (c *ContractManage) ProveOne(_ep uint64, _com bls.G1, _pf []byte) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 3*time.Minute)
	defer cancle()

	pi, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	_commit := com.G1InSolidity(_com)
	com.Logger.Debug("prove eproof one: ", c.From(), _ep)
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return pi.ProveOne(au, _ep, _commit, CurrentProofVersion, _pf)
	})
}

func (c *ContractManage) CheckEpochChallenge(addr common.Address, _ep uint64) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()

	ep, err := c.NewEProof(ctx)
	if err != nil {
		return err
	}

	com.Logger.Debug("check eproof: ", addr, _ep)
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return ep.Check(au, addr, _ep)
	})
}

// TestProveRS dry-runs an RS answer of RSOne version ver against that
// version's on-chain VK root and verifier, before spending gas on it.
func (c *ContractManage) TestProveRS(ver, rsn, rsk uint8, pub []*big.Int, _pf []byte) error {
	if len(pub) != 3 {
		return fmt.Errorf("invalid public length")
	}
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	rsp, err := c.NewRSProof(ctx)
	if err != nil {
		return err
	}
	opts := &bind.CallOpts{From: com.Base, Context: ctx}

	vt, err := rsp.GetVKRootV(opts, ver, rsn, rsk)
	if err != nil {
		return err
	}

	if vt.Cmp(pub[0]) != 0 {
		return fmt.Errorf("unequal vkroot")
	}

	vaddr, err := rsp.RsoneOf(opts, ver)
	if err != nil {
		return err
	}
	if vaddr == (common.Address{}) {
		return fmt.Errorf("no RSOne verifier for version %d", ver)
	}
	client, err := c.Client(ctx)
	if err != nil {
		return err
	}
	rsv, err := rsone.NewPlonkVerifier(vaddr, client)
	if err != nil {
		return err
	}

	ok, err := rsv.Verify(&bind.CallOpts{From: com.Base, Context: ctx}, _pf, pub)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("invalid rs proof")
	}

	return nil
}

func (c *ContractManage) TestProveEpoch(_key string, pub []*big.Int, _pf []byte) error {
	if len(pub) != 2 {
		return fmt.Errorf("invalid public length")
	}
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	ev, err := c.NewEVerify(ctx)
	if err != nil {
		return err
	}

	vt := new(big.Int)
	switch _key {
	case "kzg":
		vt, err = ev.INKZGVK(&bind.CallOpts{From: com.Base, Context: ctx})
	case "mul":
		vt, err = ev.INMULVK(&bind.CallOpts{From: com.Base, Context: ctx})
	case "add":
		vt, err = ev.INADDVK(&bind.CallOpts{From: com.Base, Context: ctx})
	default:
		return fmt.Errorf("unsupported inner circuit: %s", _key)
	}
	if err != nil {
		return err
	}

	if vt.Cmp(pub[0]) != 0 {
		return fmt.Errorf("unequal vkroot")
	}

	switch _key {
	case "kzg":
		pv, err := c.NewKZGPlonk(ctx)
		if err != nil {
			return err
		}
		ok, err := pv.Verify(&bind.CallOpts{From: com.Base, Context: ctx}, _pf, pub)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("invalid rs proof kzg")
		}
	case "add":
		pv, err := c.NewAddPlonk(ctx)
		if err != nil {
			return err
		}
		ok, err := pv.Verify(&bind.CallOpts{From: com.Base, Context: ctx}, _pf, pub)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("invalid rs proof add")
		}
	case "mul":
		pv, err := c.NewMulPlonk(ctx)
		if err != nil {
			return err
		}
		ok, err := pv.Verify(&bind.CallOpts{From: com.Base, Context: ctx}, _pf, pub)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("invalid rs proof mul")
		}
	default:
		return fmt.Errorf("unsupported key")
	}

	return nil
}

func (c *ContractManage) Settle(_money *big.Int) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	fi, err := c.NewPiece(ctx)
	if err != nil {
		return err
	}
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return fi.Settle(au, _money)
	})
}

func (c *ContractManage) WithdrawRevenue(_money *big.Int) error {
	ctx, cancle := context.WithTimeout(context.TODO(), 1*time.Minute)
	defer cancle()
	fi, err := c.NewPiece(ctx)
	if err != nil {
		return err
	}
	return c.sendAndWait(ctx, func(au *bind.TransactOpts) (*etypes.Transaction, error) {
		return fi.Withdraw(au, _money)
	})
}

// RSOneVersionFor is the RSOne version to prove a NEW replica of (rsn, rsk)
// with: v2 once the chain has its verifier and this policy's v2 VK root,
// else v1. Proving v2 before the chain can verify it would leave the replica
// unanswerable when challenged.
func (c *ContractManage) RSOneVersionFor(rsn, rsk uint8) (uint8, error) {
	ctx, cancle := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancle()
	rsp, err := c.NewRSProof(ctx)
	if err != nil {
		return 0, err
	}
	opts := &bind.CallOpts{From: com.Base, Context: ctx}
	v2, err := rsp.RsoneOf(opts, 2)
	if err != nil {
		return 0, err
	}
	if v2 == (common.Address{}) {
		return 1, nil
	}
	root, err := rsp.GetVKRootV(opts, 2, rsn, rsk)
	if err != nil {
		return 0, err
	}
	if root.Sign() == 0 {
		return 1, nil
	}
	return 2, nil
}

// RSOneRequiredVersion returns the lowest RSOne proof version RSProof
// accepts for replica index ri (each version's cutoff counts, not only the
// highest one's).
func (c *ContractManage) RSOneRequiredVersion(ri uint64) (uint8, error) {
	ctx, cancle := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancle()
	rsp, err := c.NewRSProof(ctx)
	if err != nil {
		return 0, err
	}
	return rsp.RequiredVersion(&bind.CallOpts{From: com.Base, Context: ctx}, ri)
}

// RSOneCutoff returns RSProof's version cutoff: replicas with index >= from
// must be proven with version >= minVer (minVer 0: no cutoff).
func (c *ContractManage) RSOneCutoff() (minVer uint8, from uint64, err error) {
	ctx, cancle := context.WithTimeout(context.TODO(), readCallTimeout())
	defer cancle()
	rsp, err := c.NewRSProof(ctx)
	if err != nil {
		return 0, 0, err
	}
	opts := &bind.CallOpts{From: com.Base, Context: ctx}
	if minVer, err = rsp.MinVersion(opts); err != nil {
		return 0, 0, err
	}
	if from, err = rsp.MinVersionFrom(opts); err != nil {
		return 0, 0, err
	}
	return minVer, from, nil
}
