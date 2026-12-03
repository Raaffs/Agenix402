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

	"qore402/auditor-node/chain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

type fakeAuditChain struct {
	auditRes  *chain.AuditResult
	auditErr  error
	txAudits  *chain.TxAudits
	auditsErr error

	auditCalled bool
	lastTxID    [32]byte
	lastScore   *big.Int
}

func (f *fakeAuditChain) Audit(
	_ context.Context,
	_ common.Address,
	txID [32]byte,
	score *big.Int,
) (*chain.AuditResult, error) {
	f.auditCalled = true
	f.lastTxID = txID
	f.lastScore = new(big.Int).Set(score)
	if f.auditErr != nil {
		return nil, f.auditErr
	}
	if f.auditRes != nil {
		return f.auditRes, nil
	}
	return &chain.AuditResult{TxHash: common.HexToHash("0x1234")}, nil
}

func (f *fakeAuditChain) GetTxAudits(
	_ context.Context,
	_ common.Address,
	_ [32]byte,
) (*chain.TxAudits, error) {
	if f.auditsErr != nil {
		return nil, f.auditsErr
	}
	return f.txAudits, nil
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

func signedOutputForTest(t *testing.T, result string) SignedOutput {
	t.Helper()
	kp := getTestKeypair(t)
	so := SignedOutput{
		SessionID: "sess_1",
		TxID:      "0x0101010101010101010101010101010101010101010101010101010101010101",
		CallCount: 1,
		Amount:    "1000000",
		Denom:     "uqor",
		Result:    result,
		Address:   "0x00000000000000000000000000000000000000aa",
	}
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
		so.SessionID, so.TxID, so.CallCount, so.Amount, so.Denom, so.Result, so.Address))
	sig, err := pqc.PQCSign(kp.SecretKey, msg)
	if err != nil {
		t.Fatalf("sign output: %v", err)
	}
	so.ServerPubKey = hex.EncodeToString(kp.PublicKey)
	so.ServerSigHex = hex.EncodeToString(sig)
	return so
}

func newTestServer(t *testing.T, fc *fakeAuditChain) *AuditorServer {
	t.Helper()
	return &AuditorServer{
		auditChain:    fc,
		txChannelAddr: common.HexToAddress("0x00000000000000000000000000000000000000cc"),
	}
}

func TestHandleAuditWithinTolerance(t *testing.T) {
	so := signedOutputForTest(t, `{"confidence":85,"bool":true}`)
	fc := &fakeAuditChain{}
	srv := newTestServer(t, fc)

	body, _ := json.Marshal(AuditRequest{SignedOutput: so})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var got AuditResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.Verified || got.Audited || fc.auditCalled {
		t.Fatalf("expected verified=true, audited=false, auditCalled=false; got %+v (called=%v)", got, fc.auditCalled)
	}
}

func TestHandleAuditBoolMismatchSubmitsAudit(t *testing.T) {
	so := signedOutputForTest(t, `{"confidence":90,"bool":false}`)
	fc := &fakeAuditChain{}
	srv := newTestServer(t, fc)

	body, _ := json.Marshal(AuditRequest{SignedOutput: so})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var got AuditResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.Verified || !got.Audited || !fc.auditCalled {
		t.Fatalf("expected verified=true, audited=true, auditCalled=true; got %+v (called=%v)", got, fc.auditCalled)
	}
	if fc.lastScore.Int64() != dummyEval().Confidence {
		t.Fatalf("submitted score = %d, want %d", fc.lastScore.Int64(), dummyEval().Confidence)
	}
}

func TestHandleAuditConfidenceTooFarSubmitsAudit(t *testing.T) {
	so := signedOutputForTest(t, `{"confidence":40,"bool":true}`)
	fc := &fakeAuditChain{}
	srv := newTestServer(t, fc)

	body, _ := json.Marshal(AuditRequest{SignedOutput: so})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var got AuditResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if !got.Verified || !got.Audited || !fc.auditCalled {
		t.Fatalf("expected verified=true, audited=true, auditCalled=true; got %+v (called=%v)", got, fc.auditCalled)
	}
}

func TestHandleAuditRejectsBadSignature(t *testing.T) {
	so := signedOutputForTest(t, `{"confidence":90,"bool":true}`)
	so.ServerSigHex = hex.EncodeToString([]byte("not-a-signature"))
	srv := newTestServer(t, &fakeAuditChain{})

	body, _ := json.Marshal(AuditRequest{SignedOutput: so})
	rec := httptest.NewRecorder()
	srv.handleAudit(rec, httptest.NewRequest(http.MethodPost, "/audit", bytes.NewReader(body)))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d: %s", rec.Code, http.StatusUnauthorized, rec.Body.String())
	}
}
