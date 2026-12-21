package a2a

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"qore402/common/crypto"
	"qore402/common/wallet"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

const testMnemonic = "obvious fatal bless orphan goddess lawn grape city bench glad feel heart client theme cannon royal hole claw include rule leaf melt ask pitch"

func TestSessionClient_SketchyCNN(t *testing.T) {
	sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")

	restSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "" && len(r.URL.Path) > 20 && r.URL.Path[:20] == "/qorechain/pqc/v1/ke" {
			_, _ = w.Write([]byte(`{"found":true,"kem_key":{"address":"qor1test","public_key":"AAAA"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"account":{"account_number":"1","sequence":"0"}}`))
	}))
	defer restSrv.Close()

	wallet, err := wallet.NewAgentWallet(wallet.Config{
		Mnemonic: testMnemonic,
		ChainID:  "qorechain-1",
		RestURL:  restSrv.URL,
	})
	if err != nil {
		t.Fatalf("NewAgentWallet: %v", err)
	}

	client := NewSessionClient(nil, wallet, "http://localhost:4021/sketchycnn", wallet.Address(), "tx-client-001")
	inputs := []string{"1", "2"}
	replies, err := client.RunSession(context.Background(), 1_000_000, inputs)
	if err != nil {
		t.Fatalf("RunSession: %v", err)
	}
	if len(replies) != len(inputs) {
		t.Fatalf("RunSession returned %d replies, want %d", len(replies), len(inputs))
	}
}

func TestRunSessionCollectsReplies(t *testing.T) {
	sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")

	restSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "" && len(r.URL.Path) > 20 && r.URL.Path[:20] == "/qorechain/pqc/v1/ke" {
			_, _ = w.Write([]byte(`{"found":true,"kem_key":{"address":"qor1test","public_key":"AAAA"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"account":{"account_number":"1","sequence":"0"}}`))
	}))
	defer restSrv.Close()

	wallet, err := wallet.NewAgentWallet(wallet.Config{
		Mnemonic: testMnemonic,
		ChainID:  "qorechain-1",
		RestURL:  restSrv.URL,
	})
	if err != nil {
		t.Fatalf("NewAgentWallet: %v", err)
	}

	kp, err := pqc.GeneratePQCKeypair()
	if err != nil {
		t.Fatalf("GeneratePQCKeypair: %v", err)
	}

	a, _ := accounts.DeriveEVMAccount(testMnemonic, 0)
	fmt.Println(a.Address)
	p, _ := accounts.DeriveNativeAccount(testMnemonic, 0)
	fmt.Println(p.Address, p.PrivateKey, p.PublicKey)
	const txID = "tx-client-test"
	var mu sync.Mutex
	expiredSent := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		var body struct {
			Input string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}

		if !expiredSent {
			expiredSent = true
			w.WriteHeader(http.StatusGone)
			return
		}

		payment := r.Header.Get("PAYMENT-SIGNATURE")
		if payment == "" {
			challenge, _ := json.Marshal(map[string]string{"sessionId": "sess-1", "payTo": wallet.Address()})
			w.Header().Set("PAYMENT-REQUIRED", base64.StdEncoding.EncodeToString(challenge))
			w.WriteHeader(http.StatusPaymentRequired)
			return
		}

		raw, err := base64.StdEncoding.DecodeString(payment)
		if err != nil {
			t.Errorf("decode payment: %v", err)
			return
		}
		var paid struct {
			SessionID string `json:"sessionId"`
			TxID      string `json:"txId"`
			CallCount int64  `json:"callCount"`
			Amount    string `json:"amount"`
		}
		if err := json.Unmarshal(raw, &paid); err != nil {
			t.Errorf("unmarshal payment: %v", err)
			return
		}

		const denom = "uqor"
		const serverAddr = "qor1testserver"
		result := "reply:" + body.Input
		msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s", paid.SessionID, paid.TxID, paid.CallCount, paid.Amount, denom, result, serverAddr))
		sig, err := pqc.PQCSign(kp.SecretKey, msg)
		if err != nil {
			t.Errorf("PQCSign: %v", err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Session-ID", "sess-1")
		_ = json.NewEncoder(w).Encode(ServerReply{
			SessionID:    paid.SessionID,
			TxID:         paid.TxID,
			CallCount:    paid.CallCount,
			Amount:       paid.Amount,
			Denom:        denom,
			Result:       result,
			ServerPubKey: hex.EncodeToString(kp.PublicKey),
			ServerSigHex: hex.EncodeToString(sig),
			Address:      serverAddr,
		})
	}))
	defer srv.Close()

	client := NewSessionClient(nil, wallet, srv.URL, wallet.Address(), txID)
	inputs := []string{"alpha", "beta"}
	replies, err := client.RunSession(context.Background(), 1_000, inputs)
	if err != nil {
		t.Fatalf("RunSession: %v", err)
	}
	if len(replies) != len(inputs) {
		t.Fatalf("RunSession returned %d replies, want %d", len(replies), len(inputs))
	}
	for i, in := range inputs {
		if want := "reply:" + in; replies[i].Result != want {
			t.Errorf("reply %d result = %q, want %q", i, replies[i].Result, want)
		}
		if want := int64(i + 1); replies[i].CallCount != want {
			t.Errorf("reply %d call count = %d, want %d", i, replies[i].CallCount, want)
		}
	}
}

func TestRunSessionEncryptedMLKEM(t *testing.T) {
	sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")

	restSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "" && len(r.URL.Path) > 20 && r.URL.Path[:20] == "/qorechain/pqc/v1/ke" {
			_, _ = w.Write([]byte(`{"found":true,"kem_key":{"address":"qor1test","public_key":"AAAA"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"account":{"account_number":"1","sequence":"0"}}`))
	}))
	defer restSrv.Close()

	wlt, err := wallet.NewAgentWallet(wallet.Config{
		Mnemonic: testMnemonic,
		ChainID:  "qorechain-1",
		RestURL:  restSrv.URL,
	})
	if err != nil {
		t.Fatalf("NewAgentWallet: %v", err)
	}

	serverMnemonic, err := accounts.GenerateMnemonic(128)
	if err != nil {
		t.Fatalf("GenerateMnemonic: %v", err)
	}
	serverKEM, err := crypto.DeriveKEMKeys(serverMnemonic, 1)
	if err != nil {
		t.Fatalf("DeriveKEMKeys: %v", err)
	}
	kp, err := pqc.GeneratePQCKeypair()
	if err != nil {
		t.Fatalf("GeneratePQCKeypair: %v", err)
	}

	const txID = "tx-mlkem-test"
	const chainID = "qorechain-1"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payment := r.Header.Get("PAYMENT-SIGNATURE")
		if payment == "" {
			challenge, _ := json.Marshal(map[string]string{
				"sessionId":      "sess-enc-1",
				"payTo":          wlt.Address(),
				"mlkemPublicKey": base64.StdEncoding.EncodeToString(serverKEM.MlkemPublicKey),
				"chainId":        chainID,
			})
			w.Header().Set("PAYMENT-REQUIRED", base64.StdEncoding.EncodeToString(challenge))
			w.WriteHeader(http.StatusPaymentRequired)
			return
		}

		encSig, err := base64.StdEncoding.DecodeString(payment)
		if err != nil {
			t.Errorf("decode payment: %v", err)
			return
		}
		if !crypto.IsEnvelope(encSig) {
			t.Errorf("expected PAYMENT-SIGNATURE to be a QoreSeal envelope")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		plainSig, err := crypto.Decrypt(serverKEM, encSig, crypto.X402Purpose, chainID)
		if err != nil {
			t.Errorf("decrypt payment header: %v", err)
			return
		}
		var paid struct {
			SessionID      string `json:"sessionId"`
			TxID           string `json:"txId"`
			CallCount      int64  `json:"callCount"`
			Amount         string `json:"amount"`
			MLKEMPublicKey string `json:"mlkemPublicKey"`
		}
		if err := json.Unmarshal(plainSig, &paid); err != nil {
			t.Errorf("unmarshal payment: %v", err)
			return
		}

		encBody, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			return
		}
		if !crypto.IsEnvelope(encBody) {
			t.Errorf("expected encrypted request body")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		plainBody, err := crypto.Decrypt(serverKEM, encBody, crypto.X402Purpose, chainID)
		if err != nil {
			t.Errorf("decrypt body: %v", err)
			return
		}
		var body struct {
			Input string `json:"input"`
		}
		if err := json.Unmarshal(plainBody, &body); err != nil {
			t.Errorf("unmarshal body: %v", err)
			return
		}

		clientKEMPub, err := base64.StdEncoding.DecodeString(paid.MLKEMPublicKey)
		if err != nil || len(clientKEMPub) == 0 {
			t.Errorf("missing or invalid mlkemPublicKey in payment: %v", err)
			return
		}

		const denom = "uqor"
		const serverAddr = "qor1testserver"
		result := "enc-reply:" + body.Input
		msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s", paid.SessionID, paid.TxID, paid.CallCount, paid.Amount, denom, result, serverAddr))
		sig, err := pqc.PQCSign(kp.SecretKey, msg)
		if err != nil {
			t.Errorf("PQCSign: %v", err)
			return
		}

		respBytes, _ := json.Marshal(ServerReply{
			SessionID:    paid.SessionID,
			TxID:         paid.TxID,
			CallCount:    paid.CallCount,
			Amount:       paid.Amount,
			Denom:        denom,
			Result:       result,
			ServerPubKey: hex.EncodeToString(kp.PublicKey),
			ServerSigHex: hex.EncodeToString(sig),
			Address:      serverAddr,
		})
		encResp, err := crypto.Encrypt([][]byte{clientKEMPub}, respBytes, crypto.X402Purpose, chainID)
		if err != nil {
			t.Errorf("encrypt response: %v", err)
			return
		}

		w.Header().Set("X-Session-ID", "sess-enc-1")
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(encResp)
	}))
	defer srv.Close()

	client := NewSessionClient(nil, wlt, srv.URL, wlt.Address(), txID)
	inputs := []string{"cat-1", "cat-2"}
	replies, err := client.RunSession(context.Background(), 1_000, inputs)
	if err != nil {
		t.Fatalf("RunSession: %v", err)
	}
	if len(replies) != len(inputs) {
		t.Fatalf("RunSession returned %d replies, want %d", len(replies), len(inputs))
	}
	for i, in := range inputs {
		if want := "enc-reply:" + in; replies[i].Result != want {
			t.Errorf("reply %d result = %q, want %q", i, replies[i].Result, want)
		}
		if want := int64(i + 1); replies[i].CallCount != want {
			t.Errorf("reply %d call count = %d, want %d", i, replies[i].CallCount, want)
		}
	}
}
