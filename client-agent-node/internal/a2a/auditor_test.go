package a2a

import (
	"context"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

func auditorTestURL() string {
	if u := os.Getenv("AUDITOR_URL"); u != "" {
		return u
	}
	return "http://localhost:8082"
}

func signedTestServerReply(t *testing.T) ServerReply {
	t.Helper()

	kp, err := pqc.GeneratePQCKeypair()
	if err != nil {
		t.Fatalf("GeneratePQCKeypair: %v", err)
	}

	reply := ServerReply{
		SessionID: "sess-audit-1",
		TxID:      "0xabc",
		CallCount: 1,
		Amount:    "1000000",
		Denom:     "uqor",
		Result:    "yes (0.99)",
		Address:   "qor1testserver",
	}
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
		reply.SessionID, reply.TxID, reply.CallCount, reply.Amount, reply.Denom, reply.Result, reply.Address))
	sig, err := pqc.PQCSign(kp.SecretKey, msg)
	if err != nil {
		t.Fatalf("PQCSign: %v", err)
	}

	reply.ServerPubKey = hex.EncodeToString(kp.PublicKey)
	reply.ServerSigHex = hex.EncodeToString(sig)
	return reply
}

func TestForwardServerReplyToAuditor(t *testing.T) {
	const account = "0x00000000000000000000000000000000000000aa"
	reply := signedTestServerReply(t)

	resp, err := ForwardServerReplyToAuditor(context.Background(), nil, auditorTestURL(), account, reply)
	if err != nil {
		t.Fatalf("ForwardServerReplyToAuditor: %v", err)
	}
	if !resp.Verified {
		t.Fatalf("Verified = false, want true (resp=%+v)", resp)
	}
	if want := int64(len(reply.Result)); resp.Score != want {
		t.Fatalf("Score = %d, want %d", resp.Score, want)
	}
}

func TestForwardServerReplyToAuditor_RejectsBadSignature(t *testing.T) {
	const account = "0x00000000000000000000000000000000000000aa"
	reply := signedTestServerReply(t)
	reply.ServerSigHex = hex.EncodeToString([]byte("not-a-valid-signature"))

	resp, err := ForwardServerReplyToAuditor(context.Background(), nil, auditorTestURL(), account, reply)
	if err == nil {
		t.Fatalf("expected error for invalid signature, got nil (resp=%+v)", resp)
	}
	if !strings.Contains(err.Error(), "status 401") {
		t.Fatalf("expected status 401 error, got: %v", err)
	}
	if resp.Verified {
		t.Fatalf("Verified = true, want false")
	}
}
