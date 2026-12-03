package chain

import (
	"context"
	"fmt"
	"math/big"

	"qore402/common/contracts/txchannel"
	"qore402/common/connection"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/tx"
)

// AuditResult holds the outcome of a TxChannel.audit transaction.
type AuditResult struct {
	TxHash  common.Hash
	Receipt *types.Receipt
}

type Config struct {
	Target   string // "localnet" or "testnet"
	REST     string
	RPC      string
	EVM      string
	EVMWS    string
	Mnemonic string
}


type ClientConn struct{
	*connection.QoreConn
}

// TxAudits holds the auditors and scores recorded for a transaction.
type TxAudits struct {
	Auditors []common.Address
	Scores   []*big.Int
}

func (q *ClientConn) newTxChannel(ctx context.Context, txChannelAddr common.Address) (*txchannel.TxChannel, *ethclient.Client, error) {
	ethClient, err := ethclient.DialContext(ctx, q.Cfg.EVM)
	if err != nil {
		return nil, nil, fmt.Errorf("dial evm %s: %w", q.Cfg.EVM, err)
	}
	ch, err := txchannel.NewTxChannel(txChannelAddr, ethClient)
	if err != nil {
		ethClient.Close()
		return nil, nil, fmt.Errorf("bind TxChannel %s: %w", txChannelAddr.Hex(), err)
	}
	return ch, ethClient, nil
}

// Audit opens an EVM window using the mnemonic's native + ML-DSA keys, derives the
// EVM key from the mnemonic, and calls audit(txId, score) on TxChannel.
func (q *ClientConn) Audit(
	ctx context.Context,
	txChannelAddr common.Address,
	txID [32]byte,
	score *big.Int,
) (*AuditResult, error) {
	if q.Cfg.Mnemonic == "" {
		return nil, fmt.Errorf("QORE_MNEMONIC is required")
	}

	acc, err := accounts.DeriveNativeAccount(q.Cfg.Mnemonic, 0)
	if err != nil {
		return nil, fmt.Errorf("derive native account: %w", err)
	}
	evmAcc, err := accounts.DeriveEVMAccount(q.Cfg.Mnemonic, 0)
	if err != nil {
		return nil, fmt.Errorf("derive evm account: %w", err)
	}
	privateKey, err := crypto.ToECDSA(evmAcc.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("parse evm private key: %w", err)
	}

	if _, err := q.OpenEVMWindow(ctx, acc.Address, 100, 10, "100000", tx.BroadcastHybridParams{}); err != nil {
		return nil, fmt.Errorf("open evm window: %w", err)
	}

	ch, ethClient, err := q.newTxChannel(ctx, txChannelAddr)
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

	txn, err := ch.Audit(opts, txID, score)
	if err != nil {
		return nil, fmt.Errorf("send audit: %w", err)
	}
	receipt, err := bind.WaitMined(ctx, ethClient, txn)
	if err != nil {
		return nil, fmt.Errorf("wait for audit %s: %w", txn.Hash().Hex(), err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return nil, fmt.Errorf("audit %s reverted (status=%d)", txn.Hash().Hex(), receipt.Status)
	}
	return &AuditResult{
		TxHash:  txn.Hash(),
		Receipt: receipt,
	}, nil
}

// GetTxAudits calls getTxAudits(txId) on TxChannel and returns the recorded auditors and scores.
func (q *ClientConn) GetTxAudits(
	ctx context.Context,
	txChannelAddr common.Address,
	txID [32]byte,
) (*TxAudits, error) {
	ch, ethClient, err := q.newTxChannel(ctx, txChannelAddr)
	if err != nil {
		return nil, err
	}
	defer ethClient.Close()

	out, err := ch.GetTxAudits(&bind.CallOpts{Context: ctx}, txID)
	if err != nil {
		return nil, fmt.Errorf("getTxAudits for %x: %w", txID, err)
	}
	return &TxAudits{
		Auditors: out.AuditorsList,
		Scores:   out.ScoresList,
	}, nil
}
