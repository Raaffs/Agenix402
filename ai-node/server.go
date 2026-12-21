package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"qore402/common/crypto"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
	qoreseal "github.com/qorechain/qoreseal/go"
)

const (
	defaultTTL   = 15 * time.Minute
	paymentDenom = "uqor"
)

type PaymentHeaderPayload struct {
	SessionID         string `json:"sessionId"`
	TxID              string `json:"txId"`
	CallCount         int64  `json:"callCount"`
	Amount            string `json:"amount"`
	Denom             string `json:"denom"`
	Sequence          uint64 `json:"sequence"`
	HybridTx          any    `json:"hybridTx"`
	MLDSAPublicKey    string `json:"MLDSPublicKey"`
	ECDSAPublicKey    string `json:"ECDSAPublicKey"`
	ClientKEMPublicKey string `json:"mlkemPublicKey,omitempty"`
}

type SessionState struct {
	ID          string
	MLDSAPubKey string
	CallCount   int64
	LastTx      any
	ExpiresAt   time.Time
}

type SignedOutput struct {
	SessionID    string `json:"sessionId"`
	TxID         string `json:"txId"`
	CallCount    int64  `json:"callCount"`
	Amount       string `json:"amount"`
	Denom        string `json:"denom"`
	Result       string `json:"result"`
	ServerPubKey string `json:"serverPubKey"`
	ServerSigHex string `json:"serverSigHex"`
	Address      string `json:"address"`
}

type SessionServer struct {
	mu       sync.RWMutex
	acc      string
	sessions map[string]*SessionState
	ttl      time.Duration
	payTo    string
	denom    string
	basePay  int64
	hfToken  string
	hfModel  string
	httpCli  *http.Client
	keypair  pqc.Keypair
	kemKeys  qoreseal.SealKeyPair
	chainID  string
}

func NewSessionServer(payTo, hfToken, hfModel string, basePay int64, ttl time.Duration, mnemomic string, index uint) (*SessionServer, error) {
	if ttl <= 0 {
		ttl = defaultTTL
	}
	if basePay <= 0 {
		basePay = 1_000_000
	}

	acc, err := accounts.DeriveNativeAccount(mnemomic, uint32(index))
	if err != nil {
		return nil, err
	}

	kp, err := authenticator.DerivePQCCanonical(acc.Address, mnemomic)
	if err != nil {
		return nil, fmt.Errorf("init PQC keypair: %w", err)
	}

	kemKeys, err := crypto.DeriveKEMKeys(mnemomic, uint32(index))
	if err != nil {
		return nil, fmt.Errorf("init ML-KEM keypair: %w", err)
	}

	return &SessionServer{
		sessions: make(map[string]*SessionState),
		ttl:      ttl,
		payTo:    payTo,
		denom:    paymentDenom,
		basePay:  basePay,
		hfToken:  hfToken,
		hfModel:  hfModel,
		httpCli:  &http.Client{Timeout: 30 * time.Second},
		keypair:  kp,
		acc:      acc.Address,
		kemKeys:  kemKeys,
		chainID:  envOrDefault("QORE_CHAIN_ID", "qorechain-1"),
	}, nil
}
