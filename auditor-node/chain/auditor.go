package chain

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"auditornode/chain/auditorregistry"
)

// RegisterAuditorResult holds the outcome of a registerAuditor transaction.
type RegisterAuditorResult struct {
	TxHash  common.Hash
	Receipt *types.Receipt
}

func (q *QoreConn) newAuditorRegistry(ctx context.Context, registryAddr common.Address) (*auditorregistry.AuditorRegistry, *ethclient.Client, error) {
	ethClient, err := ethclient.DialContext(ctx, q.cfg.EVM)
	if err != nil {
		return nil, nil, fmt.Errorf("dial evm %s: %w", q.cfg.EVM, err)
	}
	reg, err := auditorregistry.NewAuditorRegistry(registryAddr, ethClient)
	if err != nil {
		ethClient.Close()
		return nil, nil, fmt.Errorf("bind AuditorRegistry %s: %w", registryAddr.Hex(), err)
	}
	return reg, ethClient, nil
}

// RegisterAuditor calls registerAuditor(baseModel) on the AuditorRegistry contract,
// waits for the transaction to be mined, and returns the receipt.
func (q *QoreConn) RegisterAuditor(
	ctx context.Context,
	registryAddr common.Address,
	privateKey *ecdsa.PrivateKey,
	baseModel string,
) (*RegisterAuditorResult, error) {
	reg, ethClient, err := q.newAuditorRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	chainID, err := ethClient.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch chain id: %w", err)
	}
	opts, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("create transactor: %w", err)
	}
	opts.Context = ctx

	txn, err := reg.RegisterAuditor(opts, baseModel)
	if err != nil {
		return nil, fmt.Errorf("send registerAuditor: %w", err)
	}
	receipt, err := bind.WaitMined(ctx, ethClient, txn)
	if err != nil {
		return nil, fmt.Errorf("wait for registerAuditor %s: %w", txn.Hash().Hex(), err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return nil, fmt.Errorf("registerAuditor %s reverted (status=%d)", txn.Hash().Hex(), receipt.Status)
	}
	return &RegisterAuditorResult{
		TxHash:  txn.Hash(),
		Receipt: receipt,
	}, nil
}

// SlashScoreResult holds the outcome of a slashscore transaction.
type SlashScoreResult struct {
	TxHash  common.Hash
	Receipt *types.Receipt
}

// SlashScore calls slashscore(txId, auditorList, scores, mode) on the AuditorRegistry contract.
// Only the txChannel address can call this; the caller must supply the matching private key.
func (q *QoreConn) SlashScore(
	ctx context.Context,
	registryAddr common.Address,
	privateKey *ecdsa.PrivateKey,
	txID [32]byte,
	auditorList []common.Address,
	scores []*big.Int,
	mode uint8,
) (*SlashScoreResult, error) {
	reg, ethClient, err := q.newAuditorRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	chainID, err := ethClient.ChainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("fetch chain id: %w", err)
	}
	opts, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("create transactor: %w", err)
	}
	opts.Context = ctx

	txn, err := reg.Slashscore(opts, txID, auditorList, scores, mode)
	if err != nil {
		return nil, fmt.Errorf("send slashscore: %w", err)
	}
	receipt, err := bind.WaitMined(ctx, ethClient, txn)
	if err != nil {
		return nil, fmt.Errorf("wait for slashscore %s: %w", txn.Hash().Hex(), err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return nil, fmt.Errorf("slashscore %s reverted (status=%d)", txn.Hash().Hex(), receipt.Status)
	}
	return &SlashScoreResult{
		TxHash:  txn.Hash(),
		Receipt: receipt,
	}, nil
}

// GetTrustScore reads the current trust score for an auditor address (view call, no gas).
func (q *QoreConn) GetTrustScore(
	ctx context.Context,
	registryAddr common.Address,
	auditorAddr common.Address,
) (*big.Int, error) {
	reg, ethClient, err := q.newAuditorRegistry(ctx, registryAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	score, err := reg.GetTrustScore(&bind.CallOpts{Context: ctx}, auditorAddr)
	if err != nil {
		return nil, fmt.Errorf("getTrustScore for %s: %w", auditorAddr.Hex(), err)
	}
	return score, nil
}

// IsActiveAuditor returns whether the auditor is currently active (view call).
func (q *QoreConn) IsActiveAuditor(
	ctx context.Context,
	registryAddr common.Address,
	auditorAddr common.Address,
) (bool, error) {
	reg, ethClient, err := q.newAuditorRegistry(ctx, registryAddr)
	if err != nil {
		return false, err
	}
	defer ethClient.Close()

	active, err := reg.IsActiveAuditor(&bind.CallOpts{Context: ctx}, auditorAddr)
	if err != nil {
		return false, fmt.Errorf("isActiveAuditor for %s: %w", auditorAddr.Hex(), err)
	}
	return active, nil
}
