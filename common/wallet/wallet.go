package wallet

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"qore402/common/connection"
	"qore402/common/crypto"

	"cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/messages"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/signbytes"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/tx"
	qoreseal "github.com/qorechain/qoreseal/go"
)

type Config struct {
	Mnemonic         string
	AccountIndex     uint32
	ChainID          string
	FeeDenom         string
	DefaultFeeAmount string
	DefaultGasLimit  string
	RestURL          string
}

type AgentWallet struct {
	chainID          string
	account          accounts.Secp256k1Account
	pqcKey           pqc.Keypair
	signBytesVersion signbytes.Version
	kemKeys          qoreseal.SealKeyPair
	kemPubKey        []byte
	feeDenom         string
	defaultFeeAmount string
	defaultGasLimit  string
	AccountNumber    uint64
	REST             string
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

	kemKeys, err := crypto.DeriveKEMKeys(cfg.Mnemonic, cfg.AccountIndex)
	if err != nil {
		return nil, fmt.Errorf("derive kem keypair: %w", err)
	}

	// Testnet chain IDs can map to more than one sign-bytes version, so resolve
	// against REST when available and fall back to the offline mapping.
	sbVersion, err := signbytes.Resolve(context.Background(), cfg.RestURL, cfg.ChainID, signbytes.Auto)
	if err != nil && cfg.RestURL != "" {
		return nil, fmt.Errorf("resolve signbytes version: %w", err)
	}
	if err != nil {
		sbVersion, err = signbytes.ResolveOffline(cfg.ChainID, signbytes.Auto)
		if err != nil {
			return nil, fmt.Errorf("resolve signbytes version: %w", err)
		}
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

	accNo, _, err := GetAccountDetails(context.Background(), acc.Address, cfg.RestURL)
	if err != nil {
		return nil, fmt.Errorf("failed initializing wallet : %w", err)
	}

	return &AgentWallet{
		chainID:          cfg.ChainID,
		account:          acc,
		pqcKey:           pqcKey,
		signBytesVersion: sbVersion,
		kemKeys:          kemKeys,
		kemPubKey:        kemKeys.MlkemPublicKey,
		feeDenom:         feeDenom,
		defaultFeeAmount: feeAmount,
		defaultGasLimit:  gasLimit,
		AccountNumber:    accNo,
		REST:             cfg.RestURL,
	}, nil
}

func (w *AgentWallet) Address() string {
	return w.account.Address
}

func (w *AgentWallet) ChainID() string {
	return w.chainID
}
func (w *AgentWallet) GetMLDSAAndECDSAPublicKey() ([]byte, []byte) {
	return w.pqcKey.PublicKey, w.account.PublicKey
}

func (w *AgentWallet) KEMPublicKey() []byte {
	return w.kemPubKey
}

func (w *AgentWallet) KEMKeyPair() qoreseal.SealKeyPair {
	return w.kemKeys
}

func (w *AgentWallet) BuildOfflineHybridTx(
	to string,
	amount string,
	sequence uint64,

) ([]byte, error) {

	feeAmount := w.defaultFeeAmount

	gasLimit := w.defaultGasLimit

	fromAddr, err := sdk.AccAddressFromBech32(w.Address())
	if err != nil {
		return nil, err
	}
	toAddr, err := sdk.AccAddressFromBech32(to) // <-- Your "to" address
	if err != nil {
		return nil, err
	}
	amt, err := parseAmount(w.feeDenom, amount)
	if err != nil {
		return nil, fmt.Errorf("failed to parse amount %w", err)
	}

	sendMsg := banktypes.NewMsgSend(fromAddr, toAddr, amt)

	built, err := tx.BuildHybridMessages(tx.BuildHybridMessagesParams{
		Account:          w.account,
		PQCKeypair:       w.pqcKey,
		Messages:         []sdk.Msg{sendMsg},
		Fee:              tx.Fee{Amount: []tx.Coin{{Denom: w.feeDenom, Amount: feeAmount}}, Gas: gasLimit},
		ChainID:          w.chainID,
		AccountNumber:    w.AccountNumber,
		Sequence:         sequence,
		SignBytesVersion: w.signBytesVersion,
	})

	if err != nil {
		return nil, fmt.Errorf("build hybrid tx: %w", err)
	}
	payload, err := json.Marshal(built)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal built tx: %w", err)
	}

	return payload, nil

}

func(w *AgentWallet)RegisterMLKEM()(error){
	msg,err:=messages.NewRegisterKEMKey(w.account.Address,w.kemPubKey);
	if err!=nil{
		return fmt.Errorf("failed to register kem public key :%w",err)
	}
	log.Println("ml kem registration message: %w",msg)
	return nil 
}

func (w *AgentWallet) SignHybridTxBase64(to string, amount string, seq uint64) (string, error) {
	raw, err := w.BuildOfflineHybridTx(to, amount, seq)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(raw), nil
}

func GetAccountDetails(ctx context.Context, addr string, url string) (uint64, uint64, error) {
	accNo, seqNo, err := connection.GetAccountDetails(ctx, addr, url)
	if err != nil {
		return 0, 0, err
	}
	return accNo, seqNo, nil
}

func parseAmount(denom, amountStr string) (sdk.Coins, error) {
	// Returns (math.Int, bool)
	amt, ok := math.NewIntFromString(amountStr)
	if !ok || !amt.IsPositive() {
		return nil, fmt.Errorf("invalid amount: %s", amountStr)
	}
	// sdk.NewCoin expects (denom string, amount math.Int)
	return sdk.NewCoins(sdk.NewCoin(denom, amt)), nil
}
