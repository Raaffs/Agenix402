package sign

import (
	"encoding/base64"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/signbytes"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/tx"
)

type Config struct {
	Mnemonic         string
	AccountIndex     uint32
	ChainID          string
	FeeDenom         string
	DefaultFeeAmount string
	DefaultGasLimit  string
}

type AgentWallet struct {
	chainID          string
	account          accounts.Secp256k1Account
	pqcKey           pqc.Keypair
	signBytesVersion signbytes.Version
	feeDenom         string
	defaultFeeAmount string
	defaultGasLimit  string
}

type SignTxParams struct {
	Messages      []sdk.Msg
	AccountNumber uint64
	Sequence      uint64
	Memo          string
	FeeAmount     string
	GasLimit      string
}

func NewAgentWallet(cfg Config) (*AgentWallet, error) {
	if cfg.Mnemonic == "" {
		return nil, fmt.Errorf("agent wallet mnemonic is required")
	}
	if cfg.ChainID == "" {
		return nil, fmt.Errorf("chain ID is required")
	}

	acc, err := accounts.DeriveNativeAccount(cfg.Mnemonic, cfg.AccountIndex)
	if err != nil {
		return nil, fmt.Errorf("derive native account: %w", err)
	}

	pqcKey, err := authenticator.DerivePQCCanonical(acc.Address, cfg.Mnemonic)
	if err != nil {
		return nil, fmt.Errorf("derive pqc keypair: %w", err)
	}

	sbVersion, err := signbytes.ResolveOffline(cfg.ChainID, signbytes.Auto)
	if err != nil {
		return nil, fmt.Errorf("resolve signbytes version: %w", err)
	}

	feeDenom := cfg.FeeDenom
	if feeDenom == "" {
		feeDenom = "uqor"
	}
	feeAmount := cfg.DefaultFeeAmount
	if feeAmount == "" {
		feeAmount = "35000"
	}
	gasLimit := cfg.DefaultGasLimit
	if gasLimit == "" {
		gasLimit = "220000"
	}

	return &AgentWallet{
		chainID:          cfg.ChainID,
		account:          acc,
		pqcKey:           pqcKey,
		signBytesVersion: sbVersion,
		feeDenom:         feeDenom,
		defaultFeeAmount: feeAmount,
		defaultGasLimit:  gasLimit,
	}, nil
}

func (w *AgentWallet) Address() string {
	return w.account.Address
}

func (w *AgentWallet) ChainID() string {
	return w.chainID
}

func (w *AgentWallet) BuildOfflineHybridTx(params SignTxParams) ([]byte, error) {
	if len(params.Messages) == 0 {
		return nil, fmt.Errorf("at least one sdk.Msg is required")
	}

	feeAmount := params.FeeAmount
	if feeAmount == "" {
		feeAmount = w.defaultFeeAmount
	}
	gasLimit := params.GasLimit
	if gasLimit == "" {
		gasLimit = w.defaultGasLimit
	}

	built, err := tx.BuildHybridMessages(tx.BuildHybridMessagesParams{
		Account:          w.account,
		PQCKeypair:       w.pqcKey,
		Messages:         params.Messages,
		Fee:              tx.Fee{Amount: []tx.Coin{{Denom: w.feeDenom, Amount: feeAmount}}, Gas: gasLimit},
		Memo:             params.Memo,
		ChainID:          w.chainID,
		AccountNumber:    params.AccountNumber,
		Sequence:         params.Sequence,
		SignBytesVersion: w.signBytesVersion,
	})
	if err != nil {
		return nil, fmt.Errorf("build hybrid tx: %w", err)
	}

	return built.TxRawBytes, nil
}

func (w *AgentWallet) SignHybridTxBase64(params SignTxParams) (string, error) {
	raw, err := w.BuildOfflineHybridTx(params)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}