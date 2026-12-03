package chain

import (
	"context"
	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"qore402/common/contracts/txchannel"
)

type OpenTxResult struct {
	TxHash  common.Hash
	TxID    [32]byte
	Receipt *types.Receipt
}

func (q *connClient) newTxChannel(ctx context.Context, txChannelAddr common.Address) (*txchannel.TxChannel, *ethclient.Client, error) {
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

// OpenTx calls openTx(agent, inputHash, mode) on TxChannel, waits for mining,
// and returns the transaction hash, emitted txId, and receipt.
func (q *connClient) OpenTx(
	ctx context.Context,
	txChannelAddr common.Address,
	privateKey *ecdsa.PrivateKey,
	agent common.Address,
	inputHash [32]byte,
	mode uint8,
) (*OpenTxResult, error) {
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

	tx, err := ch.OpenTx(opts, agent, inputHash, mode)
	if err != nil {
		return nil, fmt.Errorf("send openTx: %w", err)
	}

	receipt, err := bind.WaitMined(ctx, ethClient, tx)
	if err != nil {
		return nil, fmt.Errorf("wait for openTx %s: %w", tx.Hash().Hex(), err)
	}
	if receipt.Status != types.ReceiptStatusSuccessful {
		return nil, fmt.Errorf("openTx %s reverted (status=%d)", tx.Hash().Hex(), receipt.Status)
	}

	var txID [32]byte
	for _, lg := range receipt.Logs {
		if lg.Address != txChannelAddr {
			continue
		}
		ev, err := ch.ParseTxOpened(*lg)
		if err == nil {
			txID = ev.TxId
			break
		}
	}

	return &OpenTxResult{
		TxHash:  tx.Hash(),
		TxID:    txID,
		Receipt: receipt,
	}, nil
}