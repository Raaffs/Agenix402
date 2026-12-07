package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"qore402/common/wallet"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/qorechain/qorechain-sdk/packages/go/qorechain/pqc"
)

const (
	benchAINodeMnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	benchClientMnemonic = "obvious fatal bless orphan goddess lawn grape city bench glad feel heart client theme cannon royal hole claw include rule leaf melt ask pitch"
	benchChainID        = "qorechain-1"
)

var benchSDKOnce sync.Once

func initBenchSDKConfig() {
	benchSDKOnce.Do(func() {
		sdk.GetConfig().SetBech32PrefixForAccount("qor", "qorpub")
	})
}

func newBenchSessionServer(b *testing.B) *SessionServer {
	b.Helper()
	initBenchSDKConfig()

	srv, err := NewSessionServer("", "", "", 1_000_000, time.Hour, benchAINodeMnemonic, 1)
	if err != nil {
		b.Fatalf("NewSessionServer: %v", err)
	}
	return srv
}

func newBenchClientWallet(b *testing.B) (*wallet.AgentWallet, func()) {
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

func BenchmarkAINodeSignOutput(b *testing.B) {
	srv := newBenchSessionServer(b)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if _, err := srv.signOutput("sess-bench", "tx-bench-1", int64(i+1), "1000000", "uqor", "sketchy(bench-input)"); err != nil {
			b.Fatalf("signOutput: %v", err)
		}
	}
}

func BenchmarkAINodeVerifyOutput(b *testing.B) {
	srv := newBenchSessionServer(b)

	out, err := srv.signOutput("sess-bench", "tx-bench-1", 1, "1000000", "uqor", "sketchy(bench-input)")
	if err != nil {
		b.Fatalf("signOutput: %v", err)
	}

	pubBytes, err := hex.DecodeString(out.ServerPubKey)
	if err != nil {
		b.Fatalf("decode pubkey: %v", err)
	}
	sigBytes, err := hex.DecodeString(out.ServerSigHex)
	if err != nil {
		b.Fatalf("decode sig: %v", err)
	}
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
		out.SessionID, out.TxID, out.CallCount, out.Amount, out.Denom, out.Result, out.Address))

	b.Run("RawPQCVerify", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
				b.Fatal("PQCVerify returned false")
			}
		}
	})

	b.Run("DecodeAndPQCVerify", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			p, err := hex.DecodeString(out.ServerPubKey)
			if err != nil {
				b.Fatalf("decode pubkey: %v", err)
			}
			s, err := hex.DecodeString(out.ServerSigHex)
			if err != nil {
				b.Fatalf("decode sig: %v", err)
			}
			m := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
				out.SessionID, out.TxID, out.CallCount, out.Amount, out.Denom, out.Result, out.Address))
			if !pqc.PQCVerify(p, m, s) {
				b.Fatal("PQCVerify returned false")
			}
		}
	})
}

func BenchmarkAINodeHandleSketchyCNN(b *testing.B) {
	srv := newBenchSessionServer(b)
	w, cleanup := newBenchClientWallet(b)
	defer cleanup()

	receipt, err := w.BuildOfflineHybridTx(srv.acc, "1000000", 0)
	if err != nil {
		b.Fatalf("BuildOfflineHybridTx: %v", err)
	}
	mldsaPubKey, ecdsaPubKey := w.GetMLDSAAndECDSAPublicKey()
	payloadBytes, err := json.Marshal(map[string]any{
		"sessionId":      "",
		"txId":           "tx-bench-1",
		"callCount":      int64(1),
		"amount":         "1000000",
		"denom":          "uqor",
		"sequence":       uint64(0),
		"hybridTx":       receipt,
		"MLDSPublicKey":  mldsaPubKey,
		"ECDSAPublicKey": ecdsaPubKey,
	})
	if err != nil {
		b.Fatalf("json.Marshal: %v", err)
	}
	sigHeader := base64.StdEncoding.EncodeToString(payloadBytes)
	reqBody := []byte(`{"input":"bench-input"}`)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/sketchycnn", bytes.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("PAYMENT-SIGNATURE", sigHeader)

		rec := httptest.NewRecorder()
		srv.HandleSketchyCNN(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("unexpected status %d: %s", rec.Code, rec.Body.String())
		}
	}
}

type benchE2EClient struct {
	httpCli   *http.Client
	wallet    *wallet.AgentWallet
	endpoint  string
	payTo     string
	txID      string
	sessionID string
	callCount int64
}

func (c *benchE2EClient) sendCall(ctx context.Context, input string, basePay int64) (SignedOutput, error) {
	nextCall := c.callCount + 1
	amountUQOR := fmt.Sprintf("%d", nextCall*basePay)

	doReq := func(paymentHeader string) (*http.Response, error) {
		body, err := json.Marshal(map[string]string{"input": input})
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		if c.sessionID != "" {
			req.Header.Set("X-Session-ID", c.sessionID)
		}
		if paymentHeader != "" {
			req.Header.Set("PAYMENT-SIGNATURE", paymentHeader)
		}
		return c.httpCli.Do(req)
	}

	resp, err := doReq("")
	if err != nil {
		return SignedOutput{}, err
	}
	if resp.StatusCode == http.StatusPaymentRequired {
		_ = resp.Body.Close()

		receipt, err := c.wallet.BuildOfflineHybridTx(c.payTo, amountUQOR, 0)
		if err != nil {
			return SignedOutput{}, fmt.Errorf("BuildOfflineHybridTx: %w", err)
		}
		mldsaPubKey, ecdsaPubKey := c.wallet.GetMLDSAAndECDSAPublicKey()
		payload, err := json.Marshal(map[string]any{
			"sessionId":      c.sessionID,
			"txId":           c.txID,
			"callCount":      nextCall,
			"amount":         amountUQOR,
			"denom":          "uqor",
			"sequence":       uint64(0),
			"hybridTx":       receipt,
			"MLDSPublicKey":  mldsaPubKey,
			"ECDSAPublicKey": ecdsaPubKey,
		})
		if err != nil {
			return SignedOutput{}, err
		}

		resp, err = doReq(base64.StdEncoding.EncodeToString(payload))
		if err != nil {
			return SignedOutput{}, err
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return SignedOutput{}, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}

	var out SignedOutput
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return SignedOutput{}, err
	}

	pubBytes, err := hex.DecodeString(out.ServerPubKey)
	if err != nil {
		return SignedOutput{}, err
	}
	sigBytes, err := hex.DecodeString(out.ServerSigHex)
	if err != nil {
		return SignedOutput{}, err
	}
	msg := []byte(fmt.Sprintf("%s:%s:%d:%s:%s:%s:%s",
		out.SessionID, out.TxID, out.CallCount, out.Amount, out.Denom, out.Result, out.Address))
	if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
		return SignedOutput{}, fmt.Errorf("invalid server PQC signature")
	}

	if sid := resp.Header.Get("X-Session-ID"); sid != "" {
		c.sessionID = sid
	}
	c.callCount = nextCall
	return out, nil
}

func BenchmarkEndToEnd_ClientToAINode(b *testing.B) {
	srv := newBenchSessionServer(b)
	w, cleanup := newBenchClientWallet(b)
	defer cleanup()

	mux := http.NewServeMux()
	mux.HandleFunc("/sketchycnn", srv.HandleSketchyCNN)
	httpSrv := httptest.NewServer(mux)
	defer httpSrv.Close()

	ctx := context.Background()

	b.Run("ReuseSession", func(b *testing.B) {
		client := &benchE2EClient{
			httpCli:  httpSrv.Client(),
			wallet:   w,
			endpoint: httpSrv.URL + "/sketchycnn",
			payTo:    srv.acc,
			txID:     "tx-e2e-reuse",
		}
		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			reply, err := client.sendCall(ctx, "bench-input", 1_000_000)
			if err != nil {
				b.Fatalf("sendCall: %v", err)
			}
			if reply.Result == "" {
				b.Fatalf("empty reply result")
			}
		}
	})

	b.Run("FreshSessionPerCall", func(b *testing.B) {
		client := &benchE2EClient{
			httpCli:  httpSrv.Client(),
			wallet:   w,
			endpoint: httpSrv.URL + "/sketchycnn",
			payTo:    srv.acc,
			txID:     "tx-e2e-fresh",
		}
		b.ReportAllocs()
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			client.sessionID = ""
			client.callCount = 0
			reply, err := client.sendCall(ctx, "bench-input", 1_000_000)
			if err != nil {
				b.Fatalf("sendCall: %v", err)
			}
			if reply.Result == "" {
				b.Fatalf("empty reply result")
			}
		}
	})
}
