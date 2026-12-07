package a2a

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"qore402/common/wallet"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/authenticator"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

const (
	benchClientMnemonic = "obvious fatal bless orphan goddess lawn grape city bench glad feel heart client theme cannon royal hole claw include rule leaf melt ask pitch"
	benchServerMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	benchChainID        = "qorechain-1"
)

var benchSDKOnce sync.Once

func initBenchSDKConfig() {
	benchSDKOnce.Do(func() {
		sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")
	})
}

func newBenchWallet(b *testing.B) (*wallet.AgentWallet, func()) {
	b.Helper()
	initBenchSDKConfig()

	restSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"account":{"account_number":"1","sequence":"0"}}`))
	}))

	w, err := wallet.NewAgentWallet(wallet.Config{
		Mnemonic: benchClientMnemonic,
		ChainID:  benchChainID,
		RestURL:  restSrv.URL,
	})
	if err != nil {
		restSrv.Close()
		b.Fatalf("NewAgentWallet: %v", err)
	}

	return w, restSrv.Close
}

func BenchmarkClientBuildOfflineHybridTx(b *testing.B) {
	w, cleanup := newBenchWallet(b)
	defer cleanup()

	toAddr := w.Address()
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := w.BuildOfflineHybridTx(toAddr, "1000000", 0); err != nil {
			b.Fatalf("BuildOfflineHybridTx: %v", err)
		}
	}
}

func BenchmarkClientSignHybridTxBase64(b *testing.B) {
	w, cleanup := newBenchWallet(b)
	defer cleanup()

	toAddr := w.Address()
	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := w.SignHybridTxBase64(toAddr, "1000000", 0); err != nil {
			b.Fatalf("SignHybridTxBase64: %v", err)
		}
	}
}

func BenchmarkClientVerifyServerSignature(b *testing.B) {
	initBenchSDKConfig()

	acc, err := accounts.DeriveNativeAccount(benchServerMnemonic, 1)
	if err != nil {
		b.Fatalf("DeriveNativeAccount: %v", err)
	}
	kp, err := authenticator.DerivePQCCanonical(acc.Address, benchServerMnemonic)
	if err != nil {
		b.Fatalf("DerivePQCCanonical: %v", err)
	}

	reply := ServerReply{
		SessionID: "sess-bench-1",
		TxID:      "tx-bench-1",
		CallCount: 1,
		Amount:    "1000000",
		Denom:     "uqor",
		Result:    "sketchy(bench-input)",
		Address:   acc.Address,
	}
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
		reply.SessionID, reply.TxID, reply.CallCount, reply.Amount, reply.Denom, reply.Result, reply.Address))
	sig, err := pqc.PQCSign(kp.SecretKey, msg)
	if err != nil {
		b.Fatalf("PQCSign: %v", err)
	}
	reply.ServerPubKey = hex.EncodeToString(kp.PublicKey)
	reply.ServerSigHex = hex.EncodeToString(sig)

	b.Run("RawPQCVerify", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if !pqc.PQCVerify(kp.PublicKey, msg, sig) {
				b.Fatal("PQCVerify returned false")
			}
		}
	})

	b.Run("DecodeAndPQCVerify", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			pubBytes, err := hex.DecodeString(reply.ServerPubKey)
			if err != nil {
				b.Fatalf("decode pubkey: %v", err)
			}
			sigBytes, err := hex.DecodeString(reply.ServerSigHex)
			if err != nil {
				b.Fatalf("decode sig: %v", err)
			}
			verifyMsg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
				reply.SessionID, reply.TxID, reply.CallCount, reply.Amount, reply.Denom, reply.Result, reply.Address))
			if !pqc.PQCVerify(pubBytes, verifyMsg, sigBytes) {
				b.Fatal("PQCVerify returned false")
			}
		}
	})
}

func BenchmarkClientEndToEndSendCall(b *testing.B) {
	w, cleanup := newBenchWallet(b)
	defer cleanup()

	acc, err := accounts.DeriveNativeAccount(benchServerMnemonic, 1)
	if err != nil {
		b.Fatalf("DeriveNativeAccount: %v", err)
	}
	kp, err := authenticator.DerivePQCCanonical(acc.Address, benchServerMnemonic)
	if err != nil {
		b.Fatalf("DerivePQCCanonical: %v", err)
	}
	serverPubHex := hex.EncodeToString(kp.PublicKey)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Input string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		payment := r.Header.Get("PAYMENT-SIGNATURE")
		if payment == "" {
			challenge, _ := json.Marshal(map[string]string{
				"sessionId": r.Header.Get("X-Session-ID"),
				"payTo":     acc.Address,
			})
			w.Header().Set("PAYMENT-REQUIRED", base64.StdEncoding.EncodeToString(challenge))
			w.WriteHeader(http.StatusPaymentRequired)
			return
		}

		raw, err := base64.StdEncoding.DecodeString(payment)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var paid struct {
			SessionID string `json:"sessionId"`
			TxID      string `json:"txId"`
			CallCount int64  `json:"callCount"`
			Amount    string `json:"amount"`
		}
		if err := json.Unmarshal(raw, &paid); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		sid := paid.SessionID
		if sid == "" {
			sid = "sess-bench"
		}
		const denom = "uqor"
		result := "sketchy(" + body.Input + ")"
		msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s", sid, paid.TxID, paid.CallCount, paid.Amount, denom, result, acc.Address))
		sig, err := pqc.PQCSign(kp.SecretKey, msg)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Session-ID", sid)
		_ = json.NewEncoder(w).Encode(ServerReply{
			SessionID:    sid,
			TxID:         paid.TxID,
			CallCount:    paid.CallCount,
			Amount:       paid.Amount,
			Denom:        denom,
			Result:       result,
			ServerPubKey: serverPubHex,
			ServerSigHex: hex.EncodeToString(sig),
			Address:      acc.Address,
		})
	}))
	defer srv.Close()

	client := NewSessionClient(srv.Client(), w, srv.URL, acc.Address, "tx-bench-001")
	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		reply, expired, err := client.SendCall(ctx, "bench-input", 1_000_000)
		if err != nil {
			b.Fatalf("SendCall: %v", err)
		}
		if expired || reply.Result == "" {
			b.Fatalf("unexpected reply: expired=%v reply=%+v", expired, reply)
		}
	}
}
