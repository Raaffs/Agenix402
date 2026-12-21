package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"qore402/common/crypto"
	"qore402/common/wallet"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/accounts"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

func TestSessionServerMLKEMFlow(t *testing.T) {
	sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")

	serverMnemonic, err := accounts.GenerateMnemonic(128)
	if err != nil {
		t.Fatalf("GenerateMnemonic (server): %v", err)
	}
	clientMnemonic, err := accounts.GenerateMnemonic(128)
	if err != nil {
		t.Fatalf("GenerateMnemonic (client): %v", err)
	}

	srv, err := NewSessionServer("", "", "", 1_000_000, 5*time.Minute, serverMnemonic, 1)
	if err != nil {
		t.Fatalf("NewSessionServer: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/sketchycnn", srv.HandleSketchyCNN)
	httpSrv := httptest.NewServer(mux)
	defer httpSrv.Close()

	restSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"account":{"account_number":"1","sequence":"0"}}`))
	}))
	defer restSrv.Close()

	wlt, err := wallet.NewAgentWallet(wallet.Config{
		Mnemonic: clientMnemonic,
		ChainID:  "qorechain-1",
		RestURL:  restSrv.URL,
	})
	if err != nil {
		t.Fatalf("NewAgentWallet: %v", err)
	}

	// Step 1: initial unauthenticated request -> 402 with server ML-KEM public key
	resp, err := httpSrv.Client().Post(httpSrv.URL+"/sketchycnn", "application/json", bytes.NewReader([]byte(`{"input":"hello"}`)))
	if err != nil {
		t.Fatalf("initial POST: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusPaymentRequired {
		t.Fatalf("expected 402, got %d", resp.StatusCode)
	}

	rawCh, err := base64.StdEncoding.DecodeString(resp.Header.Get("PAYMENT-REQUIRED"))
	if err != nil {
		t.Fatalf("decode PAYMENT-REQUIRED: %v", err)
	}
	var ch struct {
		MlkemPublicKey string `json:"mlkemPublicKey"`
		ChainID        string `json:"chainId"`
		Amount         string `json:"amount"`
	}
	if err := json.Unmarshal(rawCh, &ch); err != nil {
		t.Fatalf("unmarshal challenge: %v", err)
	}
	serverKEMPub, err := base64.StdEncoding.DecodeString(ch.MlkemPublicKey)
	if err != nil || len(serverKEMPub) == 0 {
		t.Fatalf("invalid server mlkemPublicKey: %v", err)
	}

	// Step 2: encrypt PAYMENT-SIGNATURE and request body with server ML-KEM public key.
	// Include the client's ML-KEM public key inside the sealed payment payload so the
	// server can encrypt the response without out-of-band headers.
	mldsaPub, ecdsaPub := wlt.GetMLDSAAndECDSAPublicKey()
	payJSON, _ := json.Marshal(map[string]any{
		"sessionId":       "",
		"txId":            "tx-srv-mlkem",
		"callCount":       1,
		"amount":          ch.Amount,
		"denom":           "uqor",
		"sequence":        0,
		"hybridTx":        json.RawMessage(`{"dummy":true}`),
		"MLDSPublicKey":   mldsaPub,
		"ECDSAPublicKey":  ecdsaPub,
		"mlkemPublicKey":  base64.StdEncoding.EncodeToString(wlt.KEMPublicKey()),
	})
	encPay, err := crypto.Encrypt([][]byte{serverKEMPub}, payJSON, crypto.X402Purpose, ch.ChainID)
	if err != nil {
		t.Fatalf("encrypt payment: %v", err)
	}
	encBody, err := crypto.Encrypt([][]byte{serverKEMPub}, []byte(`{"input":"hello-mlkem"}`), crypto.X402Purpose, ch.ChainID)
	if err != nil {
		t.Fatalf("encrypt body: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, httpSrv.URL+"/sketchycnn", bytes.NewReader(encBody))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("PAYMENT-SIGNATURE", base64.StdEncoding.EncodeToString(encPay))

	resp2, err := httpSrv.Client().Do(req)
	if err != nil {
		t.Fatalf("paid POST: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp2.Body)
		t.Fatalf("expected 200, got %d: %s", resp2.StatusCode, string(b))
	}

	encResp, err := io.ReadAll(resp2.Body)
	if err != nil {
		t.Fatalf("read encrypted response: %v", err)
	}
	if !crypto.IsEnvelope(encResp) {
		t.Fatalf("expected QoreSeal envelope response")
	}
	plainResp, err := crypto.Decrypt(wlt.KEMKeyPair(), encResp, crypto.X402Purpose, ch.ChainID)
	if err != nil {
		t.Fatalf("decrypt response: %v", err)
	}
	var out SignedOutput
	if err := json.Unmarshal(plainResp, &out); err != nil {
		t.Fatalf("unmarshal SignedOutput: %v", err)
	}
	if out.Result != "sketchy(hello-mlkem)" {
		t.Fatalf("Result = %q, want %q", out.Result, "sketchy(hello-mlkem)")
	}
	pubBytes, _ := hex.DecodeString(out.ServerPubKey)
	sigBytes, _ := hex.DecodeString(out.ServerSigHex)
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s", out.SessionID, out.TxID, out.CallCount, out.Amount, out.Denom, out.Result, out.Address))
	if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
		t.Fatal("invalid server PQC signature")
	}
}
