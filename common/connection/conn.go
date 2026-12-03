package connection

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"qore402/common/config"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/client"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/messages"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/tx"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/query"
)

type Conn interface {
	ChainID() string
	Ping(ctx context.Context) error
	Config() config.Config
}

type QoreConn struct {
	Cfg  config.Config
	Sdk  *client.Client
	Http *http.Client
}

func Dial(Cfg config.Config) (Conn, error) {
	c, err := client.CreateClient(client.Options{
		Network: Cfg.Target,
		Endpoints: client.EndpointOverrides{
			REST:  Cfg.REST,
			RPC:   Cfg.RPC,
			EVMWS: Cfg.EVMWS,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", Cfg.Target, err)
	}

	return &QoreConn{
		Cfg:  Cfg,
		Sdk:  c,
		Http: &http.Client{Timeout: 5 * time.Second},
	}, nil
}

func (q *QoreConn) Config() config.Config {
	return q.Cfg
}

func (q *QoreConn) ChainID() string {
	return q.Sdk.Network.ChainID
}

func (q *QoreConn) Ping(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, q.Cfg.RPC+"/status", nil)
	if err != nil {
		return err
	}
	resp, err := q.Http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("rpc /status returned %d", resp.StatusCode)
	}
	return nil
}

func (q *QoreConn) OpenEVMWindow(
	ctx context.Context,
	sender string,
	blocks uint64,
	maxTxs uint64,
	maxValueUQOR string,
	hybridParams tx.BroadcastHybridParams,
) ([]byte, error) {
	acc, err := accounts.DeriveNativeAccount(q.Cfg.Mnemonic, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to derive native account %w", err)
	}
	pqcKey, err := authenticator.DerivePQCCanonical(acc.Address, q.Cfg.Mnemonic)
	if err != nil {
		return nil, fmt.Errorf("failed to derive pqc key pair %w", err)
	}
	msg, err := messages.NewOpenEVMWindow(sender, blocks, maxTxs, maxValueUQOR)
	if err != nil {
		return nil, fmt.Errorf("invalid open evm window params: %w", err)
	}

	accountNumber, sequenceNumber, err := GetAccountDetails(ctx, acc.Address, q.Cfg.REST)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch account: %v", err)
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
		return nil, fmt.Errorf("failed to build hybrid messages: %w", err)
	}
	
	payload, err := json.Marshal(receipt)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal built tx: %w", err)
	}
	return payload, nil
}

func GetAccountDetails(ctx context.Context, acc string, rest string) (uint64, uint64, error) {
	url := fmt.Sprintf("%s/cosmos/auth/v1beta1/accounts/%s", rest, acc)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("build account request for %s: %w", acc, err)
	}
	h:=http.Client{}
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

func (q *QoreConn)MLKEMRegistrationStatus(address string)(bool,error){
	c:=query.NewRestClient(q.Cfg.REST,q.Http)
	res,err:=c.GetKEMKey(address);if err!=nil{
		return false, fmt.Errorf("error getting kem key status %w",err)
	}
	if res.Found{
		return true,nil
	}
	return false, nil
}


type authAccountResponse struct {
	Account struct {
		Address       string `json:"address"`
		AccountNumber string `json:"account_number"`
		Sequence      string `json:"sequence"`
	} `json:"account"`
}
