package chain

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/client"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/messages"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/tx"
)

// Config holds all runtime configuration for the auditor-node.
type Config struct {
	Target   string // "localnet" or "testnet"
	REST     string
	RPC      string
	EVM      string
	EVMWS    string
	Mnemonic string
}

// Conn is the minimal interface callers need.
type Conn interface {
	ChainID() string
	Ping(ctx context.Context) error
	Config() Config
}

// QoreConn wraps the QoreChain SDK client and an HTTP client.
type QoreConn struct {
	cfg  Config
	sdk  *client.Client
	http *http.Client
	Acc  accounts.Secp256k1Account
}

// Dial creates a new QoreConn from cfg.
func Dial(cfg Config) (Conn, error) {
	c, err := client.CreateClient(client.Options{
		Network: cfg.Target,
		Endpoints: client.EndpointOverrides{
			REST:  cfg.REST,
			RPC:   cfg.RPC,
			EVMWS: cfg.EVMWS,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", cfg.Target, err)
	}
	return &QoreConn{
		cfg:  cfg,
		sdk:  c,
		http: &http.Client{Timeout: 5 * time.Second},
	}, nil
}

func (q *QoreConn) Config() Config { return q.cfg }

func (q *QoreConn) ChainID() string { return q.sdk.Network.ChainID }

func (q *QoreConn) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.cfg.RPC+"/status", nil)
	if err != nil {
		return err
	}
	resp, err := q.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("rpc /status returned %d", resp.StatusCode)
	}
	return nil
}

// OpenEVMWindow broadcasts an OpenEVMWindow hybrid message on the Cosmos side.
func (q *QoreConn) OpenEVMWindow(
	ctx context.Context,
	sender string,
	blocks uint64,
	maxTxs uint64,
	maxValueUQOR string,
	hybridParams tx.BroadcastHybridParams,
) ([]byte, error) {
	acc, err := accounts.DeriveNativeAccount(q.cfg.Mnemonic, 0)
	if err != nil {
		return nil, fmt.Errorf("derive native account: %w", err)
	}
	q.Acc=acc;
	pqcKey, err := authenticator.DerivePQCCanonical(acc.Address, q.cfg.Mnemonic)
	if err != nil {
		return nil, fmt.Errorf("derive pqc key pair: %w", err)
	}
	msg, err := messages.NewOpenEVMWindow(sender, blocks, maxTxs, maxValueUQOR)
	if err != nil {
		return nil, fmt.Errorf("invalid open evm window params: %w", err)
	}
	accountNumber, sequenceNumber, err := GetAccountDetails(ctx, acc.Address, q.cfg.REST)
	if err != nil {
		return nil, fmt.Errorf("fetch account: %w", err)
	}
	receipt, err := tx.BuildHybridMessages(tx.BuildHybridMessagesParams{
		Account:       acc,
		PQCKeypair:    pqcKey,
		Messages:      []sdk.Msg{msg},
		Fee:           tx.Fee{Gas: tx.GasAuto},
		ChainID:       q.ChainID(),
		AccountNumber: accountNumber,
		Sequence:      sequenceNumber,
	})
	if err != nil {
		return nil, fmt.Errorf("build hybrid messages: %w", err)
	}

	resp,err:=tx.Broadcast(q.sdk.Network.Endpoints.REST,receipt.PQCSignedMessage,tx.BroadcastSync,q.http);if err!=nil{
		return nil,fmt.Errorf("Failed to open evm window %w",err)
	}
	return resp, nil
}

// GetAccountDetails fetches account_number and sequence from the Cosmos REST API.
func GetAccountDetails(ctx context.Context, acc string, rest string) (uint64, uint64, error) {
	url := fmt.Sprintf("%s/cosmos/auth/v1beta1/accounts/%s", rest, acc)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("build account request for %s: %w", acc, err)
	}
	h := http.Client{}
	resp, err := h.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("query account %s: %w", acc, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return 0, 0, fmt.Errorf("account %s not found on-chain yet (fund the address first)", acc)
	}
	if resp.StatusCode != http.StatusOK {
		return 0, 0, fmt.Errorf("query account %s: unexpected status %d", acc, resp.StatusCode)
	}
	var parsed authAccountResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return 0, 0, fmt.Errorf("decode account %s response: %w", acc, err)
	}
	accountNumber, err := strconv.ParseUint(parsed.Account.AccountNumber, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("parse account_number %q for %s: %w", parsed.Account.AccountNumber, acc, err)
	}
	sequence, err := strconv.ParseUint(parsed.Account.Sequence, 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("parse sequence %q for %s: %w", parsed.Account.Sequence, acc, err)
	}
	return accountNumber, sequence, nil
}

type authAccountResponse struct {
	Account struct {
		Address       string `json:"address"`
		AccountNumber string `json:"account_number"`
		Sequence      string `json:"sequence"`
	} `json:"account"`
}
