package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"auditornode/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

type fakeAuditChain struct {
	reg        *chain.AgentRegistration
	regErr     error
	chainID    *big.Int
	chainIDErr error
}

func (f *fakeAuditChain) GetAgentRegistration(
	_ context.Context,
	_, _ common.Address,
	_ uint64,
) (*chain.AgentRegistration, error) {
	if f.regErr != nil {
		return nil, f.regErr
	}
	return f.reg, nil
}

func (f *fakeAuditChain) EVMChainID(_ context.Context) (*big.Int, error) {
	if f.chainIDErr != nil {
		return nil, f.chainIDErr
	}
	return f.chainID, nil
}

var (
	testKeypairOnce sync.Once
	testKeypair     pqc.Keypair
	testKeypairErr  error
)

func getTestKeypair(t *testing.T) pqc.Keypair {
	t.Helper()
	testKeypairOnce.Do(func() {
		testKeypair, testKeypairErr = pqc.GeneratePQCKeypair()
	})
	if testKeypairErr != nil {
		t.Fatalf("generate PQC keypair: %v", testKeypairErr)
	}
	return testKeypair
}

func signedReply(t *testing.T) (ServerReply, []byte) {
	t.Helper()
	kp := getTestKeypair(t)
	reply := ServerReply{
		SessionID: "sess_1",
		TxID:      "0xabc",
		CallCount: 1,
		Amount:    "1000000",
		Denom:     "uqor",
		Result:    "yes (0.99)",
	}
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s",
		reply.SessionID, reply.TxID, reply.CallCount, reply.Amount, reply.Denom, reply.Result))
	sig, err := pqc.PQCSign(kp.SecretKey, msg)
	if err != nil {
		t.Fatalf("sign reply: %v", err)
	}
	reply.ServerPubKey = hex.EncodeToString(kp.PublicKey)
	reply.ServerSigHex = hex.EncodeToString(sig)
	return reply, kp.PublicKey
}

func TestRebuildSigHash(t *testing.T) {
	contract := common.HexToAddress("0x00000000000000000000000000000000000000bb")
	account := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	chainID := big.NewInt(402)

	packed := make([]byte, 0, 72)
	packed = append(packed, contract.Bytes()...)
	packed = append(packed, account.Bytes()...)
	packed = append(packed, common.LeftPadBytes(chainID.Bytes(), 32)...)
	want := crypto.Keccak256Hash(packed)

	got := rebuildSigHash(contract, account, chainID)
	if got != want {
		t.Fatalf("rebuildSigHash = %x, want %x", got, want)
	}
}

func TestHandleAuditSuccess(t *testing.T) {
	reply, pub := signedReply(t)
	account := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	registry := common.HexToAddress("0x00000000000000000000000000000000000000bb")
	chainID := big.NewInt(402)
	reg := &chain.AgentRegistration{
		Agent:           account,
		MldsaPubKeyHash: crypto.Keccak256Hash(pub),
		MldsaSigHash:    rebuildSigHash(registry, account, chainID),
	}
	srv := &AuditorServer{
		auditChain:        &fakeAuditChain{reg: reg, chainID: chainID},
		agentRegistryAddr: registry,
	}

	body, err := json.Marshal(AuditRequest{Account: account.Hex(), ServerReply: reply})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var got AuditResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.Verified {
		t.Fatalf("verified = false, want true: %+v", got)
	}
	if want := int64(len(reply.Result)); got.Score != want {
		t.Fatalf("score = %d, want %d", got.Score, want)
	}
}

func TestHandleAuditRejectsPubKeyMismatch(t *testing.T) {
	reply, _ := signedReply(t)
	account := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	registry := common.HexToAddress("0x00000000000000000000000000000000000000bb")
	reg := &chain.AgentRegistration{
		Agent:           account,
		MldsaPubKeyHash: crypto.Keccak256Hash([]byte("different-key")),
		MldsaSigHash:    rebuildSigHash(registry, account, big.NewInt(402)),
	}
	srv := &AuditorServer{
		auditChain:        &fakeAuditChain{reg: reg, chainID: big.NewInt(402)},
		agentRegistryAddr: registry,
	}

	body, _ := json.Marshal(AuditRequest{Account: account.Hex(), ServerReply: reply})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestHandleAuditRejectsBadSignature(t *testing.T) {
	reply, pub := signedReply(t)
	reply.ServerSigHex = hex.EncodeToString([]byte("not-a-signature"))
	account := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	registry := common.HexToAddress("0x00000000000000000000000000000000000000bb")
	reg := &chain.AgentRegistration{
		Agent:           account,
		MldsaPubKeyHash: crypto.Keccak256Hash(pub),
		MldsaSigHash:    rebuildSigHash(registry, account, big.NewInt(402)),
	}
	srv := &AuditorServer{
		auditChain:        &fakeAuditChain{reg: reg, chainID: big.NewInt(402)},
		agentRegistryAddr: registry,
	}

	body, _ := json.Marshal(AuditRequest{Account: account.Hex(), ServerReply: reply})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestHandleAuditRejectsRebuiltSigHashMismatch(t *testing.T) {
	oldSkip := devSkipSigHashCheck
	devSkipSigHashCheck = false
	defer func() { devSkipSigHashCheck = oldSkip }()

	reply, pub := signedReply(t)
	account := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	registry := common.HexToAddress("0x00000000000000000000000000000000000000bb")
	reg := &chain.AgentRegistration{
		Agent:           account,
		MldsaPubKeyHash: crypto.Keccak256Hash(pub),
		MldsaSigHash:    crypto.Keccak256Hash([]byte("on-chain-registration-signature")),
	}
	srv := &AuditorServer{
		auditChain:        &fakeAuditChain{reg: reg, chainID: big.NewInt(402)},
		agentRegistryAddr: registry,
	}

	body, _ := json.Marshal(AuditRequest{Account: account.Hex(), ServerReply: reply})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}

func TestHandleAuditAgentNotRegistered(t *testing.T) {
	reply, _ := signedReply(t)
	account := common.HexToAddress("0x00000000000000000000000000000000000000aa")
	srv := &AuditorServer{
		auditChain: &fakeAuditChain{regErr: chain.ErrAgentNotRegistered},
	}

	body, _ := json.Marshal(AuditRequest{Account: account.Hex(), ServerReply: reply})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}
